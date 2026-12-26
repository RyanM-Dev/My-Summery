// Command leakprofile compares two blocked goroutines in an isolated process.
package main

import (
	"bytes"
	"fmt"
	"log"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"
)

var releaseReachable = make(chan struct{})

func waitReachable(finished chan<- struct{}) {
	<-releaseReachable
	close(finished)
}

func waitAbandoned(input <-chan struct{}) {
	<-input
}

func blocked(entries string, name string) bool {
	for _, entry := range strings.Split(entries, "\n\n") {
		header, _, _ := strings.Cut(entry, "\n")
		if strings.Contains(header, "[chan receive]") && strings.Contains(entry, name) {
			return true
		}
	}
	return false
}

func profileText(name string) (string, error) {
	var out bytes.Buffer
	if err := pprof.Lookup(name).WriteTo(&out, 1); err != nil {
		return "", err
	}
	return out.String(), nil
}

func main() {
	finished := make(chan struct{})
	go waitReachable(finished)
	go waitAbandoned(make(chan struct{}))

	const reachable, abandoned = "main.waitReachable", "main.waitAbandoned"
	deadline := time.Now().Add(5 * time.Second)
	stacks := make([]byte, 64*1024)
	for {
		n := runtime.Stack(stacks, true)
		if snapshot := string(stacks[:n]); blocked(snapshot, reachable) && blocked(snapshot, abandoned) {
			break
		}
		if time.Now().After(deadline) {
			log.Fatal("workers did not reach their channel receives")
		}
		runtime.Gosched()
	}

	all, err := profileText("goroutine")
	if err != nil {
		log.Fatal(err)
	}
	leaks, err := profileText("goroutineleak")
	if err != nil {
		log.Fatal(err)
	}
	hasReachable := strings.Contains(all, reachable)
	hasAbandoned := strings.Contains(all, abandoned)
	flagsReachable := strings.Contains(leaks, reachable)
	flagsAbandoned := strings.Contains(leaks, abandoned)
	fmt.Printf("goroutine:     reachable=%t abandoned=%t\n", hasReachable, hasAbandoned)
	fmt.Printf("goroutineleak: reachable=%t abandoned=%t\n", flagsReachable, flagsAbandoned)

	close(releaseReachable)
	<-finished
	if !hasReachable || !hasAbandoned || flagsReachable || !flagsAbandoned {
		log.Fatal("profiles did not show the expected reachability distinction")
	}
}

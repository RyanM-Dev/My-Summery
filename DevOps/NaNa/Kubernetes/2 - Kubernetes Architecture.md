# Kubernetes Architecture

The **control plane** makes cluster-wide decisions. **Worker nodes** run the Pods. If you ask Kubernetes to run a Go API, the scheduler picks a node, the kubelet on that node takes responsibility for the Pod, and the container runtime starts its containers.

## 🧭 Control plane

| Component | Job |
|---|---|
| **API server** (`kube-apiserver`) | Exposes the Kubernetes API. Clients such as `kubectl`, dashboards, and automation use it to create, read, update, and delete resources. 🤖 For a typical resource write, the API server authenticates and authorizes the caller, runs admission checks, and persists the accepted change. |
| **etcd** | Stores Kubernetes API data, including workload specifications and recorded status. Application data such as PostgreSQL rows lives in the application’s storage. 🤖 The scheduler and controllers work through the API server, which reads and writes etcd. |
| **Scheduler** (`kube-scheduler`) | Finds Pods that need a node, checks which nodes can run them, and records the assignment through the API server. Available resources help determine which nodes qualify. |
| **Controller manager** (`kube-controller-manager`) | Runs controllers that compare desired and observed state. For a workload with a missing replica, a controller creates the replacement Pod and the scheduler selects its node. |

A highly available setup can run multiple control-plane instances behind a load-balanced API endpoint and use a multi-member etcd cluster. Adding a worker grows the capacity available to workloads. Adding control-plane capacity serves the cluster management layer. [Kubernetes Components](https://kubernetes.io/docs/concepts/overview/components/)

## 🖥️ Worker node

- **Kubelet** watches for Pods assigned to its node. It asks the runtime to start their containers and reports Pod status to the API server.
- **Container runtime** pulls images and runs containers. Examples include containerd and CRI-O. 🤖 Kubernetes talks to the runtime through the Container Runtime Interface (CRI). [Container Runtime Interface](https://kubernetes.io/docs/concepts/architecture/cri/)
- **kube-proxy**, in clusters that run it, programs network rules for Kubernetes Services. 🤖 By default, eligible Service backends can be on any node. A PostgreSQL Pod on the same node is one possible backend. The Service’s traffic policy can restrict which backends are used. [Kubernetes Services](https://kubernetes.io/docs/concepts/services-networking/service/)

## 📦 How a Go API Pod starts 🤖

Suppose you apply a Deployment for one replica of a Go API.

```mermaid
sequenceDiagram
    participant CLI as kubectl
    participant API as API server
    participant Controllers
    participant Scheduler
    participant Kubelet
    participant Runtime

    CLI->>API: Apply Deployment
    Controllers->>API: Create a ReplicaSet and its Pod
    Scheduler->>API: Record the Pod's node assignment
    API-->>Kubelet: Assigned Pod appears in its watch
    Kubelet->>Runtime: Start Pod containers
    Kubelet->>API: Report status
```

The Deployment controller creates the ReplicaSet. The ReplicaSet controller creates the Pod. If that Pod is deleted, the ReplicaSet controller creates another so the Deployment can get back to one replica. The scheduler and kubelet then handle placement and startup again. [Kubernetes Deployments](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)

### 🧪 Interview Q&A 🤖

**Q1** · A Pod has no node assigned yet. Which component decides where it goes?

**Q2** · Its container exits while the Pod remains on a healthy node. Who handles a restart under the Pod’s restart policy?

**Q3** · The Pod is deleted. Who restores the replica count?

> [!answer]- 📋 Answers
>
> **A1** · The scheduler selects a node and records the assignment through the API server.
>
> **A2** · The kubelet asks the runtime to restart the container according to the policy.
>
> **A3** · The ReplicaSet controller creates a replacement Pod. The scheduler assigns it to a node.

### 🔨 Hands-on Practice 🤖

When episode 128 gives you a local cluster, use `kubectl get pods -A -o wide` to see which node each Pod is assigned to. The `NODE` column shows the result of placement. Pick one Pod and name the components responsible for placement and container startup.

### 📋 Quick Reference

| When you want to know… | Look at… |
|---|---|
| Who accepts a cluster request | API server |
| Where Kubernetes stores API state | etcd |
| Who creates a missing replica | Workload controller |
| Who chooses and records a node | Scheduler |
| Who starts containers on that node | Kubelet and container runtime |

### 🧠 Things to Remember

- **Container restart** happens within a Pod on a node. **Pod replacement** creates another Pod through its workload controller.
- The API server connects the user, controllers, scheduler, and kubelets to cluster state.

### 💡 Pro Tips

- 🤖 When a Pod is Pending, check whether it has a node assigned. A missing assignment points you toward scheduling. An assigned Pod may still be waiting on an image or volume. [Pod lifecycle](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/)

### 🔗 Related Topics

- Nana DevOps, episode 127 · `0127_10_3_Kubernetes_Architecture.mp4`
- [[DevOps/NaNa/Kubernetes/2. Kubernetes Architecture|Rough notes]]
- [[DevOps/NaNa/Kubernetes/1 - Kubernetes Components|Kubernetes Components]]

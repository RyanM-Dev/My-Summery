# Study Sessions

[[AI Prompt - Study Log|Logging instructions]] · [[../README|Study tracker]]

Add the most recent sessions at the top. Record time in minutes or hours and minutes.

## Sessions

### 2026-12-29 — Kubernetes and Linux recall

- **Time spent:** Not reported
- **Source and section:** Nana 126–128 and Linux file permissions · [[DevOps/DevOps Flashcards|review cards]]
- **Independent recall:** Named kubectl and used `ls -l` to check ownership and permissions.
- **Review again:** Identified kubelet but omitted the runtime. Named StatefulSet for PostgreSQL storage and omitted the PV/PVC. Used separate symbolic clauses and additive permissions when asked to set exact permissions.
- **Retry:** Named the container runtime and recalled comma-separated symbolic assignments with `=`. Exact `rw`, `r` and empty values still need review. Named StatefulSet again for storage. Learner reports numeric modes are new material.
- **Next:** Read SDGL Ch. 6, printed pp. 79–80 (PDF 110–111), on editor selection before Nana 129.

### 2026-12-24 — Kubernetes recall

- **Time spent** — Not reported
- **Source** — Nana 126–128 · Finished episode 128, *Minikube and kubectl – Local Kubernetes Cluster*, from 4:00 to the end. Rough notes · [[DevOps/NaNa/Kubernetes/3. Minikube and Kubectl]]
- **Recall** — Described single-node Minikube and identified the scheduler. Omitted kubectl. Recognized kubelet monitoring and runtime container handling. Chose Service for the hostname and StatefulSet for files. Identified per-node coverage but described Deployments as stateless-only.
- **Retry** — Correctly matched Service, StatefulSet, Secret and ConfigMap. Recognized separate storage but did not name PV or PVC.
- **Practice** — Learner restarted the existing kvm-lab VM with minikube start. After a zsh command lookup failure, learner installed standalone kubectl from the Minikube cache into ~/.local/bin. `kubectl get nodes` showed kvm-lab Ready. `kubectl version --client` confirmed v1.37.0, matching the node. Assistant traced the startup warning to DNS and verified registry access recovered.
- **Next** — Read SDGL Ch. 6, printed pp. 79–80 (PDF 110–111), on editor selection before Nana 129.

### 2026-12-08 — Nana episode 128 through 4:00

- **Time spent:** Not reported
- **Source and section:** Nana DevOps, Module 10 (Kubernetes), episode 128, *Minikube and kubectl – Local Kubernetes Cluster*, through 4:00.
- **Completed:** Watched through 4:00.
- **Notes and reference:** [[DevOps/NaNa/Kubernetes/3. Minikube and Kubectl|Rough notes]]
- **Practice and result:** Reported installing Minikube. Cluster startup and kubectl setup were not reported.
- **Next:** Resume Nana episode 128 at 4:00 and follow the demo to start the local cluster.

### Date not reported — CompTIA Linking Files completed

- **Time spent:** Not reported
- **Source and section:** CompTIA Linux+ and LPIC-1, 6th ed., Ch.4, *Linking Files*, printed pp. 125–129 [PDF 141–145].
- **Completed:** Reached *File and Directory Permissions* on p. 129, completing the assigned section on inodes, hard links and symbolic links.
- **Reference:** [[Linux/Linux Handbook/2. Files and Directories|Files and Directories]]
- **Next:** Read SDGL Ch.6, pp. 79–80 [PDF 110–111], for `sudoedit` and `$EDITOR`.

### 2026-12-03 — Nana episode 127 completed

- **Time spent:** Not reported
- **Source and section:** Nana DevOps, Module 10 (Kubernetes), episode 127, *Kubernetes Architecture*.
- **Completed:** Watched the episode and took notes on control-plane and worker-node components.
- **Notes and reference:** [[DevOps/NaNa/Kubernetes/2. Kubernetes Architecture|Rough notes]] · [[DevOps/NaNa/Kubernetes/2 - Kubernetes Architecture|Kubernetes Architecture]]
- **Next:** Watch Nana episode 128, *Minikube and kubectl – Local Kubernetes Cluster*.

### 2026-12-03 — Nana episode 126 recall

- **Time spent:** Not reported
- **Source and section:** Nana DevOps, Module 10 (Kubernetes), episode 126, *Kubernetes Components*.
- **Completed:** Correctly chose a stable Service for PostgreSQL and a DaemonSet for one collector per Node. Explained that a fixed Deployment count can leave an extra replica on a remaining Node and gives no placement guarantee by itself. Reviewed the difference between a Service endpoint and its backends, and between a workload controller, configuration, and storage.
- **Open questions:** Re-check what changes when the database Pod is replaced, and which resources supply the hostname, password, and data files.
- **Reference:** [[DevOps/NaNa/Kubernetes/1 - Kubernetes Components|Kubernetes Components]]
- **Next:** Watch Nana episode 127, *Kubernetes Architecture*.

### 2026-12-03 — SDGL Chapter 5 explain-back

- **Time spent:** Not reported
- **Source and section:** SDGL Ch.5, *Introducing Files*, pp. 51–69 [PDF 82–100].
- **Completed:** Correctly identified kernel-generated `/proc/<PID>` data and predicted that the hard link survives removal of the original filename. Described using a stable symlink for config. Reviewed `/etc` for admin config, `/var/lib` for persistent state, and how the source slash affects `rsync`. Re-check the file locations and source slash later.
- **Reference:** [[../5. Introducing Files|Introducing Files]] · [[Linux/Linux Handbook/2. Files and Directories|Files and Directories]]
- **Next:** Read CompTIA Linux+ 6th ed., Ch.4 *Linking Files*, pp. 125–129 [PDF 141–145].

### 2026-12-01 — Nana course deferral clarified

- **Source and section:** Nana DevOps, after ep. 105 (*Jenkins Shared Library*).
- **Deferred:** Remaining Jenkins episodes (106–108) and Module 9, AWS (109–123). The date of the original deferral was not reported.

### 2026-12-01 — Nana episode 126 completed

- **Time spent:** Not reported
- **Source and section:** Nana DevOps, Module 10 (Kubernetes), episode 126, Kubernetes Components.
- **Completed:** Finished watching episode 126. The learner provided rough notes, and the Obsidian reference was prepared.
- **Notes and reference:** [[DevOps/NaNa/Kubernetes/1.|Rough notes]] · [[DevOps/NaNa/Kubernetes/1 - Kubernetes Components|Kubernetes Components]]
- **Review and practice:** Not reported.

### 2026-12-01 — SDGL Chapter 5 completion reported

- **Time spent:** Not reported
- **Source and section:** SDGL, Ch. 5, *Introducing Files*, through printed p. 69 (PDF p. 100).
- **Completed:** Finished reading Chapter 5.
- **Open questions:** Chapter 5 explain-back deferred.
- **Next:** Watch Nana episode 124 to start Kubernetes.

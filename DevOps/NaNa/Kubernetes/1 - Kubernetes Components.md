# Kubernetes Components

## 📦 Nodes and Pods

A **Node** is a physical or virtual machine that runs workloads. A **Pod** is the smallest unit Kubernetes schedules. It usually runs one application container. Add a helper container to the same Pod when the two need to run together.

🤖 Containers in one Pod share its network identity and can talk over `localhost`. Containers in different Pods communicate over the cluster network.

A replacement Pod can get a different IP address. 🤖 An API that stores the IP address of a database Pod may lose its connection when that Pod is replaced.

## 🌐 Services and Ingress

A **Service** provides a stable endpoint for a group of Pods. Applications can connect by Service name. When a Pod is replaced, the Service can route new connections to the replacement once it is ready. With multiple ready replicas, it can distribute connections across them.

> 💡 **Real-World Example 🤖**
>
> A Go API connects to the database through the Service name `postgres`. The API keeps using that name when the database Pod is replaced.

- **ClusterIP** exposes the Service inside the cluster. 🤖 It is the default type.
- 🤖 **LoadBalancer** requests external access through a load balancer when the cluster has an implementation that supports it.
- **Ingress** defines HTTP(S) routing from a host and path to a Service. 🤖 An Ingress controller implements the rules. [Ingress documentation](https://kubernetes.io/docs/concepts/services-networking/ingress/)

🤖 Example request flow for the Go API.

```mermaid
flowchart LR
    Client["Browser"] --> Ingress["Ingress controller"]
    Ingress --> API["Go API Service"]
    API --> A["Go API Pod A"]
    API --> B["Go API Pod B"]
    A --> DB["PostgreSQL Service"]
    B --> DB
    DB --> Postgres["PostgreSQL Pod"]
```

---

## 🧩 Configuration and storage

| Component | Purpose | Example |
|---|---|---|
| **ConfigMap** | Supply ordinary application settings | Database host `postgres` |
| **Secret** | Supply credentials and other sensitive values | Database password |
| **Volume** | Give containers access to storage | PostgreSQL data directory |

An application can receive ConfigMap or Secret values through **environment variables**. Base64 encodes Secret values and is reversible. 🤖 For sensitive data, restrict access and configure encryption at rest. [Secret documentation](https://kubernetes.io/docs/concepts/configuration/secret/)

A **Volume** can use local or remote storage. 🤖 Volume lifetime depends on the type. An `emptyDir` lasts as long as its Pod. A workload can use a **PersistentVolumeClaim (PVC)** to request persistent storage that outlives the Pod. Set up database backup and restore separately. [Volumes documentation](https://kubernetes.io/docs/concepts/storage/volumes/)

### 🧪 Interview Q&A 🤖

**Q1:** The database Pod got a new IP address. What should the API use to establish its next connection?

**Q2:** Where would you put the database hostname, password, and data files?

**Q3:** In the API example, which resource declares the HTTP route and which resource provides the endpoint for the API replicas?

> [!answer]- 📋 Answers
>
> **A1:** The database Service name. The Service directs new connections to the available backend.
>
> **A2:** Put the hostname in a ConfigMap, the password in a Secret, and the data files on persistent storage.
>
> **A3:** Ingress declares the route and the Ingress controller implements it. The Service provides the stable endpoint for the API Pods.

---

## ⚙️ Deployment, StatefulSet, and DaemonSet

### Deployment

A **Deployment** defines a Pod template and the desired number of replicas. Use it for interchangeable copies of a stateless application, such as a Go API. 🤖 To scale the API from two copies to three, change the replica count. The Service can send traffic to the new Pod once it is ready.

### StatefulSet

A **StatefulSet** gives each replica its own stable identity and can give it a persistent volume. 🤖 A replacement for a Pod such as `postgres-0` keeps that identity and can reuse the same storage. Database replication, writer selection, and failover require configuration at the database layer. Running a managed database outside the cluster is another way to handle that operational work. [StatefulSet documentation](https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/)

### DaemonSet

A **DaemonSet** is a workload controller that keeps one copy of a Pod on each eligible Node. Use it for software that needs to do a job on each machine, such as collecting logs or running a node-level network component like `kube-proxy` in clusters that deploy it this way.

> 💡 **Example · One log collector per Node**
>
> Start with Nodes A, B, and C. Each runs one collector. When D joins, the DaemonSet creates a collector Pod for D. When B is removed, Kubernetes cleans up B’s collector Pod. A, C, and D each still have one.
>
> 🤖 The placement matters because each collector reads logs from its own Node. Two collectors on A would still leave B’s logs uncollected if B had none.

```mermaid
flowchart LR
    Start["A, B, C<br/>One collector each"] -->|D joins| Grow["A, B, C, D<br/>One collector each"]
    Grow -->|B is removed| Shrink["A, C, D<br/>One collector each"]
```

A **Deployment** with four replicas asks Kubernetes to maintain four Pods in total. The replica count alone allows two collectors to land on one Node while another has none. If a Node is removed and a replica is lost, the Deployment still aims for four Pods and can replace the lost replica on a remaining Node.

🤖 The DaemonSet’s target count comes from the eligible Nodes. For example, a node selector can limit a collector to Nodes with a particular label. The controller creates a Pod for each matching Node and targets it to that Node. [Kubernetes DaemonSet documentation](https://kubernetes.io/docs/concepts/workloads/controllers/daemonset/)

### 🧪 Interview Q&A 🤖

**Q1:** Which resource would you choose for three interchangeable replicas of a Go API?

**Q2:** A database replica needs the same identity and storage after its Pod is replaced. What does StatefulSet provide, and what must the database still handle?

**Q3:** Why does setting a Deployment to four replicas fail to guarantee one log collector on each of four Nodes?

> [!answer]- 📋 Answers
>
> **A1:** A Deployment declares the desired replica count. A Service gives clients a stable endpoint.
>
> **A2:** StatefulSet keeps the replica's identity and can reconnect it to its persistent storage. The database handles replication and write coordination.
>
> **A3:** A Deployment targets the total replica count. A DaemonSet targets one copy per eligible Node and adjusts as Nodes join or leave.

## 🔨 Hands-On Practice 🤖

Use a test cluster with an existing application. These commands inspect resources in the active context.

1. 🔎 **Find the Pod and Node addresses.**

    ```bash
    kubectl get pods -o wide
    kubectl get services
    ```

    Compare the Pod `IP` and `NODE` columns with each Service's `CLUSTER-IP`. If a Pod has already been replaced, compare the current output with an earlier one and check whether the Service address stayed the same.

2. 🔎 **Identify the controllers.**

    ```bash
    kubectl get deployments,statefulsets,daemonsets -A
    ```

    `-A` lists resources across namespaces. For a DaemonSet, compare `DESIRED` with `READY` to see how many eligible Nodes need the agent and how many agents are ready.

## 📋 Quick Reference

| You need | Use |
|---|---|
| Run an application container and its helpers | Pod |
| Reach changing Pods through a stable endpoint | Service |
| Route inbound HTTP(S) by host or path | Ingress with a controller |
| Pass settings or credentials to a Pod | ConfigMap or Secret |
| Store data beyond a Pod's lifetime | PVC-backed Volume |
| Run a desired number of interchangeable replicas | Deployment |
| Keep a stable identity for each replica | StatefulSet |
| Run an agent on every eligible Node | DaemonSet |

## 🧠 Things to Remember

- A replacement Pod may get a new IP. Use the Service name when connecting to a workload.
- Choose a workload controller based on what must stay consistent: total replicas, identity per replica, or one copy per eligible Node.

## 💡 Pro Tips

- 🤖 If a Service has an address but receives no traffic, check whether its selector matches the workload's labels and whether the selected Pods are ready. [Service documentation](https://kubernetes.io/docs/concepts/services-networking/service/)
- 🤖 Before putting a database in the cluster, verify how you will restore its data. A persistent volume can survive a Pod replacement, while recovery from lost or corrupted data depends on backups.

## 🔗 Related Topics

- Course source · Nana DevOps, episode 126
- [[DevOps/NaNa/Kubernetes/1.|Raw Kubernetes notes]]
- [Workload controllers](https://kubernetes.io/docs/concepts/workloads/controllers/)

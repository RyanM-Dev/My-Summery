# DevOps Study Plan

[[DevOps/AI Prompt - DevOps Study Plan|Study instructions]] · [[DevOps/NaNa/0. Nana DevOps Table of Contents|Nana course notes]] · [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions|Study log]]

Learn to build, deploy, operate, and troubleshoot a service. Each phase has a practical outcome. Nana supplies lessons and demos. Use a lab, official documentation, or a focused reading when it helps reach the phase outcome.

## Weekly rhythm

- Keep consecutive lessons together. Add Linux or earlier material only where the next action needs it. A 5–15 minute repeat from memory can finish a lesson. An independent demo already counts.
- Reserve one flexible day for a real operations assignment and a second if useful. Allow up to two hours including review. Longer company work can span sessions. Count relevant work already done. In a short week protect continuity and carry no missed quota forward.

[[DevOps/Practice/Practice Backlog|Practice backlog]] · [[DevOps/Practice/AI Prompt - DevOps Practice|Practice selection]]

## Current phase · Kubernetes

### Ordered study sequence

Nana 128 and CompTIA *Linking Files* are complete. Minikube is Ready in the last recorded session. Resume at step 2. Read down the table from the first pending item using the [[Linux/The Software Developer’s Guide to Linux/README#📊 Progress|tracker]] and [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions|study log]].

| Order | Action and source | What it prepares you to do |
|---|---|---|
| 1 ✅ | Finished Nana 128, *Minikube and kubectl – Local Kubernetes Cluster* | Start a local cluster for the command exercises. |
| 2 | Read SDGL Ch. 6, *Editing a file you don’t have permissions for*, printed pp. 79–80 (PDF 110–111). Focus on editor selection. | Understand how a command launches an editor before practicing with `kubectl edit`. The book uses a local file as its example. |
| 3 | Watch Nana 129, *Main kubectl Commands* | Inspect and edit resources in the cluster. |
| 3a | 🤖 Repeat the inspection from 129 in Minikube. | Identify the context, node and a system Pod. Explain who starts the containers. |
| 4 | Watch Nana 130, *YAML Configuration File* | Read the manifests used in the deployment demo. |
| 5 | Watch Nana 131, *Complete Demo Project – Deploying an Application in a Kubernetes Cluster* | Deploy the example workload and inspect its resources. |
| 5a | 🤖 Repeat part of the demo from memory. | Match one manifest field to the running workload and verify readiness. |
| W | **Flexible operations day** · First suggested opening after 131. Review the concepts for the selected task, then verify private administration access or take a higher priority assignment. | Use the weekly slot once wherever it fits. Resume at the next unfinished lesson. |
| 6 | Watch Nana 132, *Namespaces – Organizing Components* | Identify the namespace containing the workload and Service. |
| 7 | Watch Nana 133, *Services – Connecting to Applications Inside the Cluster* | Trace an internal connection to the application before exposing it externally. |
| 7a | 🤖 Trace a Service to its Pods. | Match the selector to labels and verify a request from inside the cluster. |
| 8 | Read SDGL Ch. 17, *Basic terminology* through *Introduction to curl: checking HTTP response status*, printed pp. 236–239 (PDF 267–270). | Identify the gateway and upstream and interpret an HTTP response before tracing an Ingress request. |
| 9 | Watch Nana 134, *Ingress – Connecting to Applications Outside the Cluster* | Trace an external request through Ingress and the Service. |
| 10 | Watch Nana 135, *Volumes – Persisting Application Data* | Explain where workload data lives before studying mounted configuration. |
| 11 | Watch Nana 136 on ConfigMap and Secret volumes. | Relate mounted configuration to the completed links reading. |
| 12 | Watch Nana 137 on StatefulSets. | Explain workload identity and storage separately. |
| 12a | 🤖 Inspect a disposable persistent workload. | Trace the Pod to its PVC and PV. Verify a sample file survives Pod replacement. |
| 13 | Continue Nana 138–148 in course order. Expand into individual lessons as you approach them. | Repeat one operation per related group. Keep W available every week. |
| 14 | Complete the [[DevOps/Practice/Projects/Kubernetes|local Kubernetes project]]. | Demonstrate deployment, diagnosis and recovery. |
| 15 | Consolidate earlier skills through different company tasks from the [[DevOps/Practice/Practice Backlog|backlog]]. | Review verified outcomes and remaining gaps before choosing the next module. |

W moves with the week. It never blocks a lesson merely because the row appears above it.

### Phase outcomes

1. **Understand the architecture and work locally (eps. 127–129).** Identify the roles of the control plane and worker nodes. Set up a local cluster and use `kubectl` to inspect it.
2. **Deploy and connect a workload (eps. 130–137).** Deploy an application from manifests. Trace requests through a Service and Ingress, and explain how configuration and storage reach a Pod.
3. **Package and operate deployments (eps. 138–148).** Work through the course's deployment, Helm, and security topics. Practice deploying and inspecting a release in a lab.

### Supporting resources for this phase

Open a resource when the lesson or lab raises the matching question. Use the book's resume point when choosing a Linux study session.

| What you need to understand | Resource |
|---|---|
| Why a ConfigMap volume exposes files through symlinks | Review [[Linux/The Software Developer’s Guide to Linux/5. Introducing Files|SDGL Ch. 5, Introducing Files]]. For more inode and link detail, use CompTIA Linux+ 6th ed., Ch. 4, *Linking Files*, printed pp. 125–129 (PDF pp. 141–145). |
| How `kubectl edit` finds an editor, or how to edit a protected local file | SDGL Ch. 6, printed pp. 79–80 (PDF pp. 110–111), on `sudoedit` and `$EDITOR`. Consult `kubectl` documentation for the editor selection in the lab. |
| Where an HTTP request fails along the Service and Ingress path | Use the relevant sections of SDGL Ch. 17, printed pp. 235–251 (PDF pp. 266–282), and the documentation for the cluster setup in the lab. |
| How Kubernetes authorization differs from access granted by Linux file permissions | Use the Kubernetes RBAC material for cluster permissions. Consult the [[Linux/The Software Developer’s Guide to Linux/README#🅳 Stage D: Security|Linux security readings]] for an OS-level gap that comes up in practice. |

For additional Linux topics and the full book order, see [[Linux/The Software Developer’s Guide to Linux/README#📖 What to Learn|the Linux reading plan]].

## Between modules

Finish a dedicated local project, then use distinct company assignments to revisit older skills before starting new material. Count recent work that already demonstrates those skills. Review gaps and select the next Nana or Linux topic from the plan. If work is unavailable, flag that at the review and agree on the transition. Use isolated practice for future Terraform and Ansible skills until there is a real use. No extra Jenkins or Nexus project is due.

### Deferred reference

Hüseyin Babal’s *gRPC Microservices in Go* with the practice copy at `/home/ryan/Media/Code/Code/gRPC/gRPC-microservices-in-go-book/study-through-page-86` is deferred. Ryan reports implementing Order, Payment and their protobuf repository, using familiar Docker and Buf tooling, and reading through printed page 86. Resume reading at printed p. 87 (PDF p. 104), where listing 6.3 continues. The timeout and retry examples in the copy were reconstructed for practice. The original checkout contains later AI-created material.

## Later phases

| Phase | Outcome to check | Starting material |
|---|---|---|
| Managed Kubernetes and cloud delivery | Explain how a CI pipeline delivers an image to a registry and deploys a workload to a managed cluster. | Nana EKS, eps. 149–159. Revisit only the AWS concepts the phase needs unless you choose to resume the deferred AWS module. |
| Infrastructure as code | Read a Terraform plan and explain the resource changes and state involved. | Nana Terraform, eps. 160–186, with focused cloud or Linux references as needed. |
| Automation and configuration management | Automate a repeated operation and check what happens on a second run. | Nana Python, eps. 187–225, and Ansible, eps. 226–250. Use the Linux shell scripting track when a task calls for shell. |
| Observability | Inspect service metrics and use them with logs to investigate a symptom. | Nana Prometheus, eps. 251–267, with Linux performance and logging references as needed. |

Git, Docker, and CI/CD notes remain available for review when a phase uses them. Nana episodes 106–108 (Jenkins) and 109–123 (AWS) remain deferred as [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-01 — Nana course deferral clarified|recorded in the study log]].

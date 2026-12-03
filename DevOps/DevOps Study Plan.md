# DevOps Study Plan

[[DevOps/AI Prompt - DevOps Study Plan|Study instructions]] · [[DevOps/NaNa/0. Nana DevOps Table of Contents|Nana course notes]] · [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions|Study log]]

Learn to build, deploy, operate, and troubleshoot a service. Each phase has a practical outcome. Nana supplies lessons and demos. Use a lab, official documentation, or a focused reading when it helps reach the phase outcome.

## Current phase · Kubernetes

Resume from the [[Linux/The Software Developer’s Guide to Linux/README#📊 Progress|recorded Nana course position]]. Episode 126, *Main Kubernetes Components*, is complete. At this checkpoint, the next action is **Watch** Nana Module 10, episode 127, *Kubernetes Architecture* (`0127_10_3_Kubernetes_Architecture.mp4`). Use the latest confirmed episode to resume in order as study progresses.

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

## Later phases

| Phase | Outcome to check | Starting material |
|---|---|---|
| Managed Kubernetes and cloud delivery | Explain how a CI pipeline delivers an image to a registry and deploys a workload to a managed cluster. | Nana EKS, eps. 149–159. Revisit only the AWS concepts the phase needs unless you choose to resume the deferred AWS module. |
| Infrastructure as code | Read a Terraform plan and explain the resource changes and state involved. | Nana Terraform, eps. 160–186, with focused cloud or Linux references as needed. |
| Automation and configuration management | Automate a repeated operation and check what happens on a second run. | Nana Python, eps. 187–225, and Ansible, eps. 226–250. Use the Linux shell scripting track when a task calls for shell. |
| Observability | Inspect service metrics and use them with logs to investigate a symptom. | Nana Prometheus, eps. 251–267, with Linux performance and logging references as needed. |

Git, Docker, and CI/CD notes remain available for review when a phase uses them. Nana episodes 106–108 (Jenkins) and 109–123 (AWS) remain deferred as [[Linux/The Software Developer’s Guide to Linux/Study Log/Study Sessions#2026-12-01 — Nana course deferral clarified|recorded in the study log]].

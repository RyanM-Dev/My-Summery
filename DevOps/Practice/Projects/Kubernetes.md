# 🤖 Kubernetes consolidation

After Nana 148, use Minikube and the existing course workload with synthetic data. Combine sessions where already fluent. Allow up to two hours per sitting.

- [ ] **Deploy from scratch.** From saved manifests or a chart, create a disposable namespace and workload. Verify the selected context, rollout and running version.
- [ ] **Trace a request.** Follow Ingress through the Service to a ready Pod. Diagnose a deliberately mismatched selector, restore it and repeat the request.
- [ ] **Check configuration and storage.** Inspect harmless mounted values and service account permissions. Replace a Pod and verify a sample record survives. Explain what would happen if the volume were lost.
- [ ] **Recover a release.** Introduce an invalid image tag locally. Explain the events, roll back and verify the original version and client response. Clean up only project resources.

Record which checks were independent in the shared study log. Revisit unresolved failures, then return to [[DevOps/DevOps Study Plan|step 15]].

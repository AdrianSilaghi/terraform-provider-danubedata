# danubedata_kubernetes_clusters

Lists the Kubernetes clusters of the project the provider acts on. Each entry in `clusters` has `id`, `name`, `status`, `k8s_version`, `ip_family`, `endpoint` and `node_count`.

```hcl
data "danubedata_kubernetes_clusters" "all" {}

output "cluster_names" {
  value = [for item in data.danubedata_kubernetes_clusters.all.clusters : item.name]
}
```

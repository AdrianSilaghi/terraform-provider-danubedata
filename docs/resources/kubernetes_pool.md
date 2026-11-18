# danubedata_kubernetes_pool

Manage an additional worker pool. The API must return individual pool details in cluster responses. Use the cluster resource to manage the initial pool. Import a secondary pool with `cluster-uuid/pool-name`.

```hcl
resource "danubedata_kubernetes_pool" "compute" {
  cluster_id = danubedata_kubernetes_cluster.work.id
  name       = "compute"
  plan       = var.dedicated_plan
  node_count = 2
}
```

Changes to node_count scale the named pool. Changing its name, plan or cluster replaces it and drains its workers.

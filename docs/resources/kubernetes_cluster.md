# danubedata_kubernetes_cluster

Manage a cluster and its initial pool. This resource requires an API release that includes individual pool details in cluster responses. Verify that your endpoint advertises the `pools` field on `KubernetesClusterResource` before provisioning. Set the provider project explicitly.

```hcl
resource "danubedata_kubernetes_cluster" "work" {
  name               = "work"
  k8s_version        = "1.35"
  ip_family          = "ipv4"
  initial_pool_name  = "default"
  initial_pool_plan  = var.dedicated_plan
  initial_pool_count = 1
}
```

Scaling the initial pool updates the cluster in place. Changing its name or plan, or changing the cluster name, version or configured IP family, replaces the cluster and destroys its workers. Use separate `danubedata_kubernetes_pool` resources for additional pools. Import an existing cluster with `cluster-uuid/initial-pool-name` to select the pool that belongs to the cluster resource.

The initial pool may be removed in the console once the cluster has another. The resource then keeps the last known pool values and warns, so the cluster can still be planned and destroyed.

## Timeouts

A `timeouts` block sets how long create, update and delete may take (default `45m`):

```hcl
timeouts {
  create = "45m"
  update = "45m"
  delete = "45m"
}
```

# danubedata_registry_access_key

Creates a credential for the project's private container registry. Use a project owner's API token with the `registry:credentials` and `registry:read` abilities. Configure the provider's `team_id` (or `DANUBEDATA_TEAM_ID`) to match `project_id`.

```hcl
resource "danubedata_registry_access_key" "builder" {
  project_id = 17
  name       = "builder-1"
  scope      = "push_pull"
}
```

Set `scope` to `pull` or `push_pull`. Set optional `expires_at` to an RFC3339 timestamp. The provider records the returned `id`, `username`, sensitive `token`, and `revoked` flag. The registry reveals the token only on creation. Protect the state and any saved plans containing this credential.

Scope and expiration are fixed at creation. For rotation, create a second key with a new name, deploy the new credentials to consumers, then destroy the old key. Destruction revokes the key, and the service reserves its former name. An existing registry session may last another five minutes.

Import a key with `tofu import danubedata_registry_access_key.builder 17/KEY_UUID` or the equivalent `terraform import` command. Imported keys expose metadata only. If a create response was lost, inspect the project's keys and revoke the unusable credential before creating another under a new name.

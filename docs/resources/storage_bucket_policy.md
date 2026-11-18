# danubedata_storage_bucket_policy

Manage the complete ordered list of a bucket's custom statements, including folder grants. Use one resource per bucket. Changes replace that list, and deleting the resource clears it. Existing statements must be imported before editing them. The API reports the stored policy and applies changes to the gateway asynchronously. Check S3 GetBucketPolicy to verify enforcement.

```hcl
resource "danubedata_storage_bucket_policy" "folder" {
  bucket_id = var.bucket_id
  statements_json = jsonencode([
    {
      Effect    = "Allow"
      Principal = { AWS = [var.key_principal_arn] }
      Action    = ["s3:GetObject"]
      Resource  = ["${var.bucket_arn}/reports/*"]
    },
    {
      Effect    = "Allow"
      Principal = { AWS = [var.key_principal_arn] }
      Action    = ["s3:ListBucket", "s3:ListBucketVersions"]
      Resource  = [var.bucket_arn]
      Condition = { StringLike = { "s3:prefix" = ["reports/*"] } }
    }
  ])
}
```

Use the storage gateway's bucket ARN and the key's own principal ARN. Restricting a grant to a prefix does not narrow an access key that already has whole-bucket access. Import with `tofu import danubedata_storage_bucket_policy.folder BUCKET_UUID` or the equivalent Terraform command. Read the imported state and include every custom statement you intend to retain.

package resources

import (
	"regexp"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func serverlessSettingsSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"initial_volume_size_gb":      schema.Int64Attribute{Optional: true, Description: "Size in GB of a persistent volume provisioned at container creation.", Validators: []validator.Int64{int64validator.AtLeast(1), int64validator.AlsoRequires(path.MatchRoot("initial_volume_mount_path"))}},
		"initial_volume_mount_path":   schema.StringAttribute{Optional: true, Description: "Absolute path where the initial volume is mounted before the first rollout.", Validators: []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("initial_volume_size_gb")), stringvalidator.RegexMatches(regexp.MustCompile(`^(/[a-zA-Z0-9_.-]+)+$`), "must be an absolute mount path")}},
		"mounted_volume_id":           schema.StringAttribute{Computed: true, Description: "UUID of the currently mounted volume."},
		"network_tier":                schema.StringAttribute{Optional: true, Description: "Network tier requested on creation. Changing it requires replacement. The API omits the tier when reading an existing container.", Validators: []validator.String{stringvalidator.OneOf("standard", "10g")}, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"secret_environment_sources":  schema.MapAttribute{ElementType: types.StringType, Optional: true, Description: "Map of container secret keys to local environment variable names. Values are read at apply and never stored in state."},
		"secret_environment_revision": schema.Int64Attribute{Optional: true, Description: "Change this number to rotate all configured secret environment values."},
		"environment_snapshot":        schema.StringAttribute{Computed: true, Description: "Opaque environment revision used to protect concurrent updates."},
		"description":                 schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.LengthAtMost(1000)}, Description: "A description of the container."},
		"registry_credential_id":      schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.RegexMatches(serverlessChildUUID, "must be a registry credential UUID")}, Description: "UUID of the credential for a private image registry."},
		"concurrency_target":          schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.Between(1, 1000)}, Description: "Requests per instance before another instance starts."},
		"scaling_metric":              schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.OneOf("rps", "concurrency")}, Description: "Autoscaling metric, either rps or concurrency."},
		"scaling_target":              schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.Between(1, 1000)}, Description: "Target value of the scaling metric per instance."},
		"timeout_seconds":             schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.AtLeast(1)}, Description: "Maximum duration of a request in seconds."},
		"progress_deadline_seconds":   schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.Between(30, 1800)}, Description: "Maximum rollout duration in seconds."},
		"initial_scale":               schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.AtLeast(0)}, Description: "Number of instances to start for a new revision."},
		"scale_down_delay_seconds":    schema.Int64Attribute{Optional: true, Computed: true, Validators: []validator.Int64{int64validator.Between(0, 3600)}, Description: "Seconds to keep instances after traffic stops."},
		"cpu_request":                 schema.StringAttribute{Optional: true, Computed: true, Description: "CPU request as a Kubernetes quantity, such as 250m."},
		"cpu_limit":                   schema.StringAttribute{Optional: true, Computed: true, Description: "CPU limit as a Kubernetes quantity, such as 1."},
		"memory_request":              schema.StringAttribute{Optional: true, Computed: true, Description: "Memory request as a Kubernetes quantity, such as 256Mi."},
		"memory_limit":                schema.StringAttribute{Optional: true, Computed: true, Description: "Memory limit as a Kubernetes quantity, such as 1Gi."},
		"health_check_path":           schema.StringAttribute{Optional: true, Computed: true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^/\S*$`), "must be an absolute HTTP path")}, Description: "Absolute HTTP path to probe for readiness."},
		"build_context_path":          schema.StringAttribute{Optional: true, Computed: true, Description: "Path to the build context in the repository."},
		"dockerfile_path":             schema.StringAttribute{Optional: true, Computed: true, Description: "Path to the Dockerfile for a Dockerfile build."},
		"buildpack_builder":           schema.StringAttribute{Optional: true, Computed: true, Description: "Builder used for a buildpack deployment."},
		"auto_build_on_push":          schema.BoolAttribute{Optional: true, Computed: true, Description: "Build a Git deployment after a push."},
		"auto_deploy":                 schema.BoolAttribute{Optional: true, Computed: true, Description: "Deploy a new image after a registry push."},
		"build_cache_enabled":         schema.BoolAttribute{Optional: true, Computed: true, Description: "Use the build cache for Dockerfile builds."},
	}
}

func changedServerlessString(next, prior types.String) *string {
	if next.IsNull() || next.IsUnknown() || next.Equal(prior) {
		return nil
	}
	return next.ValueStringPointer()
}

func changedServerlessInt64(next, prior types.Int64) *int64 {
	if next.IsNull() || next.IsUnknown() || next.Equal(prior) {
		return nil
	}
	return next.ValueInt64Pointer()
}

func changedServerlessBool(next, prior types.Bool) *bool {
	if next.IsNull() || next.IsUnknown() || next.Equal(prior) {
		return nil
	}
	return next.ValueBoolPointer()
}

func (m ServerlessResourceModel) settingsChanges(prior ServerlessResourceModel) client.ServerlessSettings {
	return client.ServerlessSettings{
		Description:             changedServerlessString(m.Description, prior.Description),
		RegistryCredentialID:    changedServerlessString(m.RegistryCredentialID, prior.RegistryCredentialID),
		ConcurrencyTarget:       changedServerlessInt64(m.ConcurrencyTarget, prior.ConcurrencyTarget),
		ScalingMetric:           changedServerlessString(m.ScalingMetric, prior.ScalingMetric),
		ScalingTarget:           changedServerlessInt64(m.ScalingTarget, prior.ScalingTarget),
		TimeoutSeconds:          changedServerlessInt64(m.TimeoutSeconds, prior.TimeoutSeconds),
		ProgressDeadlineSeconds: changedServerlessInt64(m.ProgressDeadlineSeconds, prior.ProgressDeadlineSeconds),
		InitialScale:            changedServerlessInt64(m.InitialScale, prior.InitialScale),
		ScaleDownDelaySeconds:   changedServerlessInt64(m.ScaleDownDelaySeconds, prior.ScaleDownDelaySeconds),
		CPURequest:              changedServerlessString(m.CPURequest, prior.CPURequest),
		CPULimit:                changedServerlessString(m.CPULimit, prior.CPULimit),
		MemoryRequest:           changedServerlessString(m.MemoryRequest, prior.MemoryRequest),
		MemoryLimit:             changedServerlessString(m.MemoryLimit, prior.MemoryLimit),
		HealthCheckPath:         changedServerlessString(m.HealthCheckPath, prior.HealthCheckPath),
		BuildContextPath:        changedServerlessString(m.BuildContextPath, prior.BuildContextPath),
		DockerfilePath:          changedServerlessString(m.DockerfilePath, prior.DockerfilePath),
		BuildpackBuilder:        changedServerlessString(m.BuildpackBuilder, prior.BuildpackBuilder),
		AutoBuildOnPush:         changedServerlessBool(m.AutoBuildOnPush, prior.AutoBuildOnPush),
		AutoDeploy:              changedServerlessBool(m.AutoDeploy, prior.AutoDeploy),
		BuildCacheEnabled:       changedServerlessBool(m.BuildCacheEnabled, prior.BuildCacheEnabled),
	}
}

func (m *ServerlessResourceModel) readSettings(c *client.ServerlessContainer) {
	m.MountedVolumeID = types.StringNull()
	if c.Volume != nil {
		m.MountedVolumeID = types.StringValue(c.Volume.ID)
	}
	m.EnvironmentSnapshot = types.StringValue(c.EnvironmentSnapshot)
	m.Description = types.StringPointerValue(c.Description)
	m.RegistryCredentialID = types.StringPointerValue(c.RegistryCredentialID)
	m.ConcurrencyTarget = types.Int64PointerValue(c.ConcurrencyTarget)
	m.ScalingMetric = types.StringPointerValue(c.ScalingMetric)
	m.ScalingTarget = types.Int64PointerValue(c.ScalingTarget)
	m.TimeoutSeconds = types.Int64PointerValue(c.TimeoutSeconds)
	m.ProgressDeadlineSeconds = types.Int64PointerValue(c.ProgressDeadlineSeconds)
	m.InitialScale = types.Int64PointerValue(c.InitialScale)
	m.ScaleDownDelaySeconds = types.Int64PointerValue(c.ScaleDownDelaySeconds)
	m.CPURequest = types.StringPointerValue(c.CPURequest)
	m.CPULimit = types.StringPointerValue(c.CPULimit)
	m.MemoryRequest = types.StringPointerValue(c.MemoryRequest)
	m.MemoryLimit = types.StringPointerValue(c.MemoryLimit)
	m.HealthCheckPath = types.StringPointerValue(c.HealthCheckPath)
	m.BuildContextPath = types.StringPointerValue(c.BuildContextPath)
	m.DockerfilePath = types.StringPointerValue(c.DockerfilePath)
	m.BuildpackBuilder = types.StringPointerValue(c.BuildpackBuilder)
	m.AutoBuildOnPush = types.BoolPointerValue(c.AutoBuildOnPush)
	m.AutoDeploy = types.BoolPointerValue(c.AutoDeploy)
	m.BuildCacheEnabled = types.BoolPointerValue(c.BuildCacheEnabled)
}

func (m ServerlessResourceModel) initialVolume() *client.ServerlessVolumeSpec {
	if m.InitialVolumeSizeGB.IsNull() {
		return nil
	}
	return &client.ServerlessVolumeSpec{SizeGB: m.InitialVolumeSizeGB.ValueInt64(), MountPath: m.InitialVolumeMountPath.ValueString()}
}

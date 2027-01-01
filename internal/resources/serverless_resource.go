package resources

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                   = &ServerlessResource{}
	_ resource.ResourceWithConfigure      = &ServerlessResource{}
	_ resource.ResourceWithImportState    = &ServerlessResource{}
	_ resource.ResourceWithValidateConfig = &ServerlessResource{}
)

type ServerlessResource struct {
	client *client.Client
}

type ServerlessResourceModel struct {
	InitialVolumeSizeGB       types.Int64  `tfsdk:"initial_volume_size_gb"`
	InitialVolumeMountPath    types.String `tfsdk:"initial_volume_mount_path"`
	MountedVolumeID           types.String `tfsdk:"mounted_volume_id"`
	NetworkTier               types.String `tfsdk:"network_tier"`
	SecretEnvironmentSources  types.Map    `tfsdk:"secret_environment_sources"`
	SecretEnvironmentRevision types.Int64  `tfsdk:"secret_environment_revision"`
	EnvironmentSnapshot       types.String `tfsdk:"environment_snapshot"`
	Description               types.String `tfsdk:"description"`
	RegistryCredentialID      types.String `tfsdk:"registry_credential_id"`
	ConcurrencyTarget         types.Int64  `tfsdk:"concurrency_target"`
	ScalingMetric             types.String `tfsdk:"scaling_metric"`
	ScalingTarget             types.Int64  `tfsdk:"scaling_target"`
	TimeoutSeconds            types.Int64  `tfsdk:"timeout_seconds"`
	ProgressDeadlineSeconds   types.Int64  `tfsdk:"progress_deadline_seconds"`
	InitialScale              types.Int64  `tfsdk:"initial_scale"`
	ScaleDownDelaySeconds     types.Int64  `tfsdk:"scale_down_delay_seconds"`
	CPURequest                types.String `tfsdk:"cpu_request"`
	CPULimit                  types.String `tfsdk:"cpu_limit"`
	MemoryRequest             types.String `tfsdk:"memory_request"`
	MemoryLimit               types.String `tfsdk:"memory_limit"`
	HealthCheckPath           types.String `tfsdk:"health_check_path"`
	BuildContextPath          types.String `tfsdk:"build_context_path"`
	DockerfilePath            types.String `tfsdk:"dockerfile_path"`
	BuildpackBuilder          types.String `tfsdk:"buildpack_builder"`
	AutoBuildOnPush           types.Bool   `tfsdk:"auto_build_on_push"`
	AutoDeploy                types.Bool   `tfsdk:"auto_deploy"`
	BuildCacheEnabled         types.Bool   `tfsdk:"build_cache_enabled"`

	ID                   types.String   `tfsdk:"id"`
	Name                 types.String   `tfsdk:"name"`
	Slug                 types.String   `tfsdk:"slug"`
	Status               types.String   `tfsdk:"status"`
	ResourceProfile      types.String   `tfsdk:"resource_profile"`
	DeploymentType       types.String   `tfsdk:"deployment_type"`
	Image                types.String   `tfsdk:"image"`
	ImageTag             types.String   `tfsdk:"image_tag"`
	RepositoryURL        types.String   `tfsdk:"repository_url"`
	RepositoryBranch     types.String   `tfsdk:"repository_branch"`
	SourceType           types.String   `tfsdk:"source_type"`
	GitAuthType          types.String   `tfsdk:"git_auth_type"`
	GitCredentials       types.String   `tfsdk:"git_credentials"`
	Port                 types.Int64    `tfsdk:"port"`
	MinScale             types.Int64    `tfsdk:"min_scale"`
	MaxScale             types.Int64    `tfsdk:"max_scale"`
	EnvironmentVariables types.Map      `tfsdk:"environment_variables"`
	URL                  types.String   `tfsdk:"url"`
	MonthlyCost          types.Float64  `tfsdk:"monthly_cost"`
	CreatedAt            types.String   `tfsdk:"created_at"`
	UpdatedAt            types.String   `tfsdk:"updated_at"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
}

func NewServerlessResource() resource.Resource {
	return &ServerlessResource{}
}

func (r *ServerlessResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_serverless"
}

func (r *ServerlessResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DanubeData serverless container with scale-to-zero capability.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier for the serverless container.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the serverless container.",
				Required:    true,
				Validators:  []validator.String{stringvalidator.LengthAtMost(255)},
			},
			"slug": schema.StringAttribute{
				Description:   "DNS label for this container, unique within the project.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.LengthAtMost(63), stringvalidator.RegexMatches(regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`), "must be lowercase letters, digits, and interior hyphens, starting with a letter")},
			},
			"status": schema.StringAttribute{
				Description: "Current status of the serverless container.",
				Computed:    true,
			},
			"resource_profile": schema.StringAttribute{
				Description: "Resource profile for the container (free, micro, small, medium, or large).",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("small"),
				Validators:  []validator.String{stringvalidator.OneOf("free", "micro", "small", "medium", "large")},
			},
			"deployment_type": schema.StringAttribute{
				Description: "Deployment type: 'docker_image' for a pre-built image or 'git_repository' to build from a Git repository. Upload ZIP archives with the Danube CLI.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("docker_image", "git_repository"),
				},
			},
			"image": schema.StringAttribute{
				Description: "Container image reference without a tag, e.g. 'nginx' (required for docker_image deployments; use image_tag for the tag). Ignored for git_repository — the platform builds and sets it.",
				Optional:    true,
				Computed:    true,
			},
			"image_tag": schema.StringAttribute{
				Description: "Image tag to deploy. Defaults to 'latest'.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("latest"),
			},
			"repository_url": schema.StringAttribute{
				Description: "Git repository URL (required for git_repository deployments). Can be changed after creation without replacing the container.",
				Optional:    true,
			},
			"repository_branch": schema.StringAttribute{
				Description: "Git branch to build and deploy. Only applies to git_repository deployments.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("main"),
			},
			"source_type": schema.StringAttribute{
				Description: "How to build the container from Git source: 'dockerfile' or 'buildpack'. Required for git_repository deployments.",
				Optional:    true,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("dockerfile", "buildpack"),
				},
			},
			"git_auth_type": schema.StringAttribute{
				Description: "Git authentication method. Leave unset to preserve the method on an imported container; new private Git authentication is unavailable until the API persists credentials.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"git_credentials": schema.StringAttribute{
				Description:   "SSH private key or access token for private repository access. Currently refused because the API does not persist it. Never returned by the API.",
				Optional:      true,
				Sensitive:     true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"port": schema.Int64Attribute{
				Description: "Port the container listens on.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(8080),
				Validators: []validator.Int64{
					int64validator.Between(1, 65535),
				},
			},
			"min_scale": schema.Int64Attribute{
				Description: "Minimum number of instances (0 for scale-to-zero).",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(0),
				Validators: []validator.Int64{
					int64validator.Between(0, 100),
				},
			},
			"max_scale": schema.Int64Attribute{
				Description: "Maximum number of instances.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(10),
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"environment_variables": schema.MapAttribute{
				Description: "Environment variables for the container.",
				Optional:    true,
				Sensitive:   true,
				ElementType: types.StringType,
			},
			"url": schema.StringAttribute{
				Description: "Public URL of the deployed service.",
				Computed:    true,
			},
			"monthly_cost": schema.Float64Attribute{
				Description: "Current month's accrued cost so far, in the account's billing currency (pay-per-use; accumulates from actual usage).",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the container was created.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the container was last updated.",
				Computed:    true,
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
	maps.Copy(resp.Schema.Attributes, serverlessSettingsSchema())
}

func (r *ServerlessResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var auth, credentials types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("git_auth_type"), &auth)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("git_credentials"), &credentials)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if auth.IsUnknown() || (!auth.IsNull() && auth.ValueString() != "none") {
		resp.Diagnostics.AddAttributeError(path.Root("git_auth_type"), "Private Git repositories are not supported", "The API currently accepts Git credentials without saving them. Use a public Git repository until the API persists credentials.")
	}
	if !credentials.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("git_credentials"), "Git credentials are not supported", "The API currently accepts Git credentials without saving them. Leave git_credentials unset until the API persists credentials.")
	}
}

func (r *ServerlessResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)
		return
	}

	r.client = c
}

func (r *ServerlessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServerlessResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.GitAuthType.ValueString() == "ssh_key" || data.GitAuthType.ValueString() == "access_token" ||
		(!data.GitCredentials.IsNull() && !data.GitCredentials.IsUnknown() && data.GitCredentials.ValueString() != "") {
		resp.Diagnostics.AddError("Private Git repositories are not supported", "The DanubeData API currently accepts Git credentials without saving them. Use a public Git repository until the API persists credentials.")
		return
	}

	createTimeout, diags := data.Timeouts.Create(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	tflog.Debug(ctx, "Creating serverless container", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	createReq := client.CreateServerlessRequest{
		Volume:             data.initialVolume(),
		NetworkTier:        data.NetworkTier.ValueString(),
		ServerlessSettings: data.settingsChanges(ServerlessResourceModel{}),
		Name:               data.Name.ValueString(),
		Slug:               data.Slug.ValueString(),
		DeploymentType:     data.DeploymentType.ValueString(),
		ResourceProfile:    data.ResourceProfile.ValueString(),
		Port:               int(data.Port.ValueInt64()),
		MinScale:           int(data.MinScale.ValueInt64()),
		MaxScale:           int(data.MaxScale.ValueInt64()),
	}
	if createReq.DeploymentType == "git_repository" {
		createReq.GitAuthType = "none"
	}

	if !data.Image.IsNull() && !data.Image.IsUnknown() {
		createReq.Image = data.Image.ValueString()
	}

	if !data.ImageTag.IsNull() && !data.ImageTag.IsUnknown() {
		createReq.ImageTag = data.ImageTag.ValueString()
	}

	if !data.RepositoryURL.IsNull() && !data.RepositoryURL.IsUnknown() {
		createReq.RepositoryURL = data.RepositoryURL.ValueString()
	}

	if !data.RepositoryBranch.IsNull() && !data.RepositoryBranch.IsUnknown() {
		createReq.RepositoryBranch = data.RepositoryBranch.ValueString()
	}

	if !data.SourceType.IsNull() && !data.SourceType.IsUnknown() {
		createReq.SourceType = data.SourceType.ValueString()
	}

	if !data.GitAuthType.IsNull() && !data.GitAuthType.IsUnknown() {
		createReq.GitAuthType = data.GitAuthType.ValueString()
	}

	if !data.GitCredentials.IsNull() && !data.GitCredentials.IsUnknown() {
		createReq.GitCredentials = data.GitCredentials.ValueString()
	}

	if !data.EnvironmentVariables.IsNull() && !data.EnvironmentVariables.IsUnknown() {
		envVars := make(map[string]string)
		resp.Diagnostics.Append(data.EnvironmentVariables.ElementsAs(ctx, &envVars, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		createReq.EnvironmentVariables = envVars
	}

	secretPatch, secretDiags := data.secretPatch(ctx, ServerlessResourceModel{})
	resp.Diagnostics.Append(secretDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	createReq.SecretEnvironmentVariables = secretPatch
	container, err := r.client.CreateServerless(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create serverless container", err.Error())
		return
	}

	r.mapContainerToState(ctx, container, &data, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Serverless container created, waiting for ready state", map[string]interface{}{
		"id":   container.ID,
		"name": container.Name,
	})

	// Wait for container to be ready
	err = r.client.WaitForServerlessGeneration(ctx, container.ID, container.SpecGeneration)
	if err != nil {
		resp.Diagnostics.AddError("Serverless rollout did not become ready", err.Error())
		return
	}

	// Refresh state
	container, err = r.client.GetServerless(ctx, container.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read serverless container after creation", err.Error())
		return
	}

	r.mapContainerToState(ctx, container, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServerlessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServerlessResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	container, err := r.client.GetServerless(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read serverless container", err.Error())
		return
	}

	r.mapContainerToState(ctx, container, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServerlessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ServerlessResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ServerlessResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, diags := data.Timeouts.Update(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	tflog.Debug(ctx, "Updating serverless container", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	updateReq := client.UpdateServerlessRequest{ServerlessSettings: data.settingsChanges(state)}
	secretPatch, secretDiags := data.secretPatch(ctx, state)
	resp.Diagnostics.Append(secretDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	updateReq.SecretEnvironmentVariables = secretPatch
	hasChanges := updateReq.ServerlessSettings != (client.ServerlessSettings{}) || len(secretPatch) > 0
	if !data.Name.Equal(state.Name) {
		updateReq.Name = data.Name.ValueString()
		hasChanges = true
	}

	if !data.ResourceProfile.Equal(state.ResourceProfile) {
		updateReq.ResourceProfile = data.ResourceProfile.ValueString()
		// A profile change resets all resource limits. Resend only explicitly configured overrides.
		for field, destination := range map[string]**string{"cpu_request": &updateReq.CPURequest, "cpu_limit": &updateReq.CPULimit, "memory_request": &updateReq.MemoryRequest, "memory_limit": &updateReq.MemoryLimit} {
			var configured types.String
			resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(field), &configured)...)
			if !configured.IsNull() && !configured.IsUnknown() {
				*destination = configured.ValueStringPointer()
			}
		}
		if resp.Diagnostics.HasError() {
			return
		}
		hasChanges = true
	}

	if !data.Image.Equal(state.Image) && !data.Image.IsNull() && !data.Image.IsUnknown() {
		updateReq.Image = data.Image.ValueString()
		hasChanges = true
	}

	if !data.ImageTag.Equal(state.ImageTag) && !data.ImageTag.IsNull() && !data.ImageTag.IsUnknown() {
		updateReq.ImageTag = data.ImageTag.ValueString()
		hasChanges = true
	}

	if !data.RepositoryURL.Equal(state.RepositoryURL) && !data.RepositoryURL.IsNull() {
		updateReq.RepositoryURL = data.RepositoryURL.ValueString()
		hasChanges = true
	}

	if !data.RepositoryBranch.Equal(state.RepositoryBranch) {
		updateReq.RepositoryBranch = data.RepositoryBranch.ValueString()
		hasChanges = true
	}

	if !data.SourceType.Equal(state.SourceType) && !data.SourceType.IsNull() && !data.SourceType.IsUnknown() {
		updateReq.SourceType = data.SourceType.ValueString()
		hasChanges = true
	}

	if !data.GitAuthType.Equal(state.GitAuthType) {
		updateReq.GitAuthType = data.GitAuthType.ValueString()
		hasChanges = true
	}

	if !data.Port.Equal(state.Port) {
		updateReq.Port = int(data.Port.ValueInt64())
		hasChanges = true
	}

	if !data.MinScale.Equal(state.MinScale) {
		minScale := int(data.MinScale.ValueInt64())
		updateReq.MinScale = &minScale
		hasChanges = true
	}

	if !data.MaxScale.Equal(state.MaxScale) {
		maxScale := int(data.MaxScale.ValueInt64())
		updateReq.MaxScale = &maxScale
		hasChanges = true
	}

	if !data.EnvironmentVariables.Equal(state.EnvironmentVariables) {
		envVars := make(map[string]string)
		resp.Diagnostics.Append(data.EnvironmentVariables.ElementsAs(ctx, &envVars, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		updateReq.EnvironmentVariables = &envVars
		updateReq.EnvironmentSnapshot = state.EnvironmentSnapshot.ValueString()
		hasChanges = true
	}

	if hasChanges {
		updated, err := r.client.UpdateServerless(ctx, data.ID.ValueString(), updateReq)
		if err != nil {
			resp.Diagnostics.AddError("Failed to update serverless container", err.Error())
			return
		}

		// Wait for update to complete
		err = r.client.WaitForServerlessGeneration(ctx, data.ID.ValueString(), updated.SpecGeneration)
		if err != nil {
			resp.Diagnostics.AddError("Serverless rollout did not become ready", err.Error())
			return
		}
	}

	// Refresh state
	container, err := r.client.GetServerless(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read serverless container after update", err.Error())
		return
	}

	r.mapContainerToState(ctx, container, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServerlessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServerlessResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, diags := data.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	tflog.Debug(ctx, "Deleting serverless container", map[string]interface{}{
		"id": data.ID.ValueString(),
	})

	err := r.client.DeleteServerless(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete serverless container", err.Error())
		return
	}

	// Wait for deletion
	err = r.client.WaitForServerlessDeletion(ctx, data.ID.ValueString(), deleteTimeout)
	if err != nil {
		resp.Diagnostics.AddError("Failed waiting for serverless container deletion", err.Error())
		return
	}
}

func (r *ServerlessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *ServerlessResource) mapContainerToState(ctx context.Context, container *client.ServerlessContainer, data *ServerlessResourceModel, diags *diag.Diagnostics) {
	data.readSettings(container)
	data.refreshSecretSources(ctx, container.SecretEnvironmentKeys, diags)
	data.ID = types.StringValue(container.ID)
	data.Name = types.StringValue(container.Name)
	data.Slug = types.StringValue(container.Slug)
	data.Status = types.StringValue(container.Status)
	data.ResourceProfile = types.StringValue(container.ResourceProfile)
	data.DeploymentType = types.StringValue(container.DeploymentType)
	data.ImageTag = types.StringValue(container.ImageTag)
	data.RepositoryBranch = types.StringValue(container.RepositoryBranch)
	data.GitAuthType = types.StringValue(container.GitAuthType)
	data.Port = types.Int64Value(int64(container.Port))
	data.MinScale = types.Int64Value(int64(container.MinScale))
	data.MaxScale = types.Int64Value(int64(container.MaxScale))
	data.URL = types.StringValue(container.URL)
	data.MonthlyCost = types.Float64Value(container.MonthlyCost)
	data.CreatedAt = types.StringValue(container.CreatedAt)
	data.UpdatedAt = types.StringValue(container.UpdatedAt)

	if container.Image != nil {
		data.Image = types.StringValue(*container.Image)
	} else {
		data.Image = types.StringNull()
	}

	if container.SourceType != nil {
		data.SourceType = types.StringValue(*container.SourceType)
	} else {
		data.SourceType = types.StringNull()
	}

	if container.RepositoryURL != nil {
		data.RepositoryURL = types.StringValue(*container.RepositoryURL)
	} else {
		data.RepositoryURL = types.StringNull()
	}

	// git_credentials is a write-only secret: the API never echoes it back
	// ($hidden on the model), so state is left untouched here and simply
	// carries forward whatever the plan/prior state already had.

	if len(container.EnvironmentVariables) > 0 || !data.EnvironmentVariables.IsNull() {
		values := map[string]string(container.EnvironmentVariables)
		if values == nil {
			values = map[string]string{}
		}
		envVars, envDiags := types.MapValueFrom(ctx, types.StringType, values)
		diags.Append(envDiags...)
		data.EnvironmentVariables = envVars
	} else {
		data.EnvironmentVariables = types.MapNull(types.StringType)
	}
}

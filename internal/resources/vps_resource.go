package resources

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/AdrianSilaghi/terraform-provider-danubedata/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &VpsResource{}
	_ resource.ResourceWithConfigure   = &VpsResource{}
	_ resource.ResourceWithImportState = &VpsResource{}
)

type VpsResource struct {
	client *client.Client
}

type VpsResourceModel struct {
	AutoStart                 types.Bool     `tfsdk:"auto_start"`
	BackupEnabled             types.Bool     `tfsdk:"backup_enabled"`
	MonitoringEnabled         types.Bool     `tfsdk:"monitoring_enabled"`
	AutomatedSnapshotsEnabled types.Bool     `tfsdk:"automated_snapshots_enabled"`
	ID                        types.String   `tfsdk:"id"`
	Name                      types.String   `tfsdk:"name"`
	Status                    types.String   `tfsdk:"status"`
	StatusLabel               types.String   `tfsdk:"status_label"`
	VNCAccessURL              types.String   `tfsdk:"vnc_access_url"`
	TeamID                    types.Int64    `tfsdk:"team_id"`
	UserID                    types.Int64    `tfsdk:"user_id"`
	CanBeStarted              types.Bool     `tfsdk:"can_be_started"`
	CanBeStopped              types.Bool     `tfsdk:"can_be_stopped"`
	CanBeRebooted             types.Bool     `tfsdk:"can_be_rebooted"`
	CanBeDestroyed            types.Bool     `tfsdk:"can_be_destroyed"`
	ResourceProfile           types.String   `tfsdk:"resource_profile"`
	CPUAllocationType         types.String   `tfsdk:"cpu_allocation_type"`
	CPUPlatform               types.String   `tfsdk:"cpu_platform"`
	NetworkTier               types.String   `tfsdk:"network_tier"`
	PrimaryIPv4FloatingIPID   types.String   `tfsdk:"primary_ipv4_floating_ip_id"`
	PrimaryIPv6FloatingIPID   types.String   `tfsdk:"primary_ipv6_floating_ip_id"`
	Image                     types.String   `tfsdk:"image"`
	Datacenter                types.String   `tfsdk:"datacenter"`
	NetworkStack              types.String   `tfsdk:"network_stack"`
	AuthMethod                types.String   `tfsdk:"auth_method"`
	SSHKeyID                  types.String   `tfsdk:"ssh_key_id"`
	Password                  types.String   `tfsdk:"password"`
	MarketplaceAppID          types.Int64    `tfsdk:"marketplace_app_id"`
	CustomCloudInit           types.String   `tfsdk:"custom_cloud_init"`
	CPUCores                  types.Int64    `tfsdk:"cpu_cores"`
	MemorySizeGB              types.Int64    `tfsdk:"memory_size_gb"`
	StorageSizeGB             types.Int64    `tfsdk:"storage_size_gb"`
	PublicIP                  types.String   `tfsdk:"public_ip"`
	PrivateIP                 types.String   `tfsdk:"private_ip"`
	IPv6Address               types.String   `tfsdk:"ipv6_address"`
	MonthlyCostCents          types.Int64    `tfsdk:"monthly_cost_cents"`
	MonthlyCost               types.Float64  `tfsdk:"monthly_cost"`
	DeployedAt                types.String   `tfsdk:"deployed_at"`
	CreatedAt                 types.String   `tfsdk:"created_at"`
	UpdatedAt                 types.String   `tfsdk:"updated_at"`
	DeleteProtection          types.Bool     `tfsdk:"delete_protection"`
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
}

func NewVpsResource() resource.Resource {
	return &VpsResource{}
}

func (r *VpsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vps"
}

func (r *VpsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DanubeData VPS instance.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Unique identifier for the VPS instance.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the VPS instance (2-39 lowercase letters, digits or hyphens).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-z0-9][a-z0-9-]*[a-z0-9]$|^[a-z0-9]$`),
						"must be lowercase alphanumeric with hyphens, starting and ending with alphanumeric",
					),
					stringvalidator.LengthBetween(2, 39),
				},
			},
			"status": schema.StringAttribute{
				Description: "Current status of the VPS instance (pending, provisioning, running, stopped, error).",
				Computed:    true,
			},
			"status_label":     schema.StringAttribute{Description: "Human-readable VPS status.", Computed: true},
			"vnc_access_url":   schema.StringAttribute{Description: "VNC access URL when available.", Computed: true},
			"team_id":          schema.Int64Attribute{Description: "Owning project ID.", Computed: true},
			"user_id":          schema.Int64Attribute{Description: "Owning user ID.", Computed: true},
			"can_be_started":   schema.BoolAttribute{Description: "Whether the VPS can currently be started.", Computed: true},
			"can_be_stopped":   schema.BoolAttribute{Description: "Whether the VPS can currently be stopped.", Computed: true},
			"can_be_rebooted":  schema.BoolAttribute{Description: "Whether the VPS can currently be rebooted.", Computed: true},
			"can_be_destroyed": schema.BoolAttribute{Description: "Whether the VPS can currently be destroyed.", Computed: true},
			"resource_profile": schema.StringAttribute{
				Description: "Resource profile slug for the VPS (e.g. nano_shared, micro_shared). Determines cpu_cores, memory_size_gb, and storage_size_gb. Available slugs are dynamic and validated by the API. Resizes are queued and may still be applying after Terraform returns.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("nano_shared"),
			},
			"cpu_allocation_type": schema.StringAttribute{
				Description: "CPU allocation type: 'shared' or 'dedicated'.",
				Optional:    true,
				Computed:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("shared", "dedicated"),
				},
			},
			"cpu_platform": schema.StringAttribute{
				Description:   "Processor platform (amd or intel). Required by the API; Intel supports dedicated plans only. Changing it replaces the VPS.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf("amd", "intel")},
			},
			"network_tier": schema.StringAttribute{
				Description: "Network tier (standard or 10g). The API validates 10g eligibility. Changing it replaces the VPS.",
				Optional:    true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
				Validators:    []validator.String{stringvalidator.OneOf("standard", "10g")},
			},
			"primary_ipv4_floating_ip_id": schema.StringAttribute{
				Description: "Reserved Floating IPv4 to use as the primary IPv4. Changing it replaces the VPS.",
				Optional:    true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"primary_ipv6_floating_ip_id": schema.StringAttribute{
				Description: "Reserved Floating IPv6 to use as the primary IPv6. Changing it replaces the VPS.",
				Optional:    true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIfConfigured()},
			},
			"image": schema.StringAttribute{
				Description: "Operating system image (e.g., 'ubuntu-24.04', 'debian-12').",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"datacenter": schema.StringAttribute{
				Description: "Datacenter location (fsn1).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("fsn1"),
				},
			},
			"network_stack": schema.StringAttribute{
				Description: "Network stack: 'ipv4_only', 'ipv6_only', or 'dual_stack'. Create-only; changing it replaces the instance.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("dual_stack"),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("ipv4_only", "ipv6_only", "dual_stack"),
				},
			},
			"auth_method": schema.StringAttribute{
				Description: "Authentication method: 'ssh_key' or 'password'. Create-only; changing it replaces the instance.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("ssh_key", "password"),
				},
			},
			"ssh_key_id": schema.StringAttribute{
				Description: "SSH key ID for authentication (required if auth_method is 'ssh_key'). Create-only; changing it replaces the instance.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password": schema.StringAttribute{
				Description: "Root password. When auth_method is 'password' this must be supplied and be at least 12 characters; otherwise it is populated by the API after provisioning. Create-only; changing a configured value replaces the instance.",
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(12),
				},
			},
			"auto_start":                  schema.BoolAttribute{Optional: true, Computed: true, Description: "Restart automatically after a VPS configuration change. Updates require a stopped VPS."},
			"backup_enabled":              schema.BoolAttribute{Optional: true, Computed: true, Description: "Enable the VPS backup setting. Updates require a stopped VPS."},
			"monitoring_enabled":          schema.BoolAttribute{Optional: true, Computed: true, Description: "Enable the VPS monitoring setting. Updates require a stopped VPS."},
			"automated_snapshots_enabled": schema.BoolAttribute{Optional: true, Computed: true, Description: "Enable the automated VPS snapshot schedule. Updates require a stopped VPS."},
			"marketplace_app_id": schema.Int64Attribute{
				Description:   "Marketplace app ID to install at first boot. Changing or removing this setting replaces the VPS. The API does not return the ID on read or import.",
				Optional:      true,
				Validators:    []validator.Int64{int64validator.AtLeast(1)},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"custom_cloud_init": schema.StringAttribute{
				Description: "Custom cloud-init configuration script. Create-only; changing it replaces the instance.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtMost(10000),
				},
			},
			"delete_protection": deleteProtectionAttribute("to delete the VPS, to reinstall it and to restore a snapshot over it"),
			"cpu_cores": schema.Int64Attribute{
				Description: "Number of CPU cores. Derived from resource_profile; read-only.",
				Computed:    true,
			},
			"memory_size_gb": schema.Int64Attribute{
				Description: "Memory size in GB. Derived from resource_profile; read-only.",
				Computed:    true,
			},
			"storage_size_gb": schema.Int64Attribute{
				Description: "Storage size in GB. Derived from resource_profile; read-only.",
				Computed:    true,
			},
			"public_ip": schema.StringAttribute{
				Description: "Public IPv4 address.",
				Computed:    true,
			},
			"private_ip": schema.StringAttribute{
				Description: "Private IP address.",
				Computed:    true,
			},
			"ipv6_address": schema.StringAttribute{
				Description: "IPv6 address.",
				Computed:    true,
			},
			"monthly_cost_cents": schema.Int64Attribute{
				Description: "Monthly cost in cents.",
				Computed:    true,
			},
			"monthly_cost": schema.Float64Attribute{
				Description: "Estimated monthly cost in the API billing currency.",
				Computed:    true,
			},
			"deployed_at": schema.StringAttribute{
				Description: "Timestamp when the VPS was deployed.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the VPS was created.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the VPS was last updated.",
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
}

func (r *VpsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VpsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VpsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get timeout
	createTimeout, diags := data.Timeouts.Create(ctx, 30*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	// Build create request
	createReq := client.CreateVpsRequest{
		Configuration:             data.switches(),
		AutomatedSnapshotsEnabled: knownVpsSwitch(data.AutomatedSnapshotsEnabled),
		Name:                      data.Name.ValueString(),
		ResourceProfile:           data.ResourceProfile.ValueString(),
		Image:                     data.Image.ValueString(),
		MarketplaceAppID:          data.MarketplaceAppID.ValueInt64Pointer(),
		Datacenter:                data.Datacenter.ValueString(),
		AuthMethod:                data.AuthMethod.ValueString(),
		CPUPlatform:               data.CPUPlatform.ValueString(),
		DeleteProtection:          knownVpsSwitch(data.DeleteProtection),
	}
	if !data.NetworkTier.IsNull() && !data.NetworkTier.IsUnknown() {
		createReq.NetworkTier = data.NetworkTier.ValueString()
	}
	if !data.PrimaryIPv4FloatingIPID.IsNull() && !data.PrimaryIPv4FloatingIPID.IsUnknown() {
		id := data.PrimaryIPv4FloatingIPID.ValueString()
		createReq.PrimaryIPv4FloatingIPID = &id
	}
	if !data.PrimaryIPv6FloatingIPID.IsNull() && !data.PrimaryIPv6FloatingIPID.IsUnknown() {
		id := data.PrimaryIPv6FloatingIPID.ValueString()
		createReq.PrimaryIPv6FloatingIPID = &id
	}

	if !data.CPUAllocationType.IsNull() && !data.CPUAllocationType.IsUnknown() {
		createReq.CPUAllocationType = data.CPUAllocationType.ValueString()
	}

	if !data.NetworkStack.IsNull() && !data.NetworkStack.IsUnknown() {
		createReq.NetworkStack = data.NetworkStack.ValueString()
	}

	if !data.SSHKeyID.IsNull() && !data.SSHKeyID.IsUnknown() {
		sshKeyID, err := strconv.ParseInt(data.SSHKeyID.ValueString(), 10, 64)
		if err != nil {
			resp.Diagnostics.AddError("Invalid ssh_key_id", fmt.Sprintf("ssh_key_id must be numeric: %s", err))
			return
		}
		createReq.SSHKeyID = &sshKeyID
	}

	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		password := data.Password.ValueString()
		createReq.Password = &password
		createReq.PasswordConfirm = &password
	}

	if !data.CustomCloudInit.IsNull() && !data.CustomCloudInit.IsUnknown() {
		cloudInit := data.CustomCloudInit.ValueString()
		createReq.CustomCloudInit = &cloudInit
	}

	tflog.Debug(ctx, "Creating VPS instance", map[string]interface{}{
		"name": data.Name.ValueString(),
	})

	// Create VPS
	vps, err := r.client.CreateVps(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create VPS", err.Error())
		return
	}

	data.ID = types.StringValue(vps.ID)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), vps.ID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "VPS instance created, waiting for running state", map[string]interface{}{
		"id":   vps.ID,
		"name": vps.Name,
	})

	// Wait for VPS to be running
	err = r.client.WaitForVpsStatus(ctx, vps.ID, "running", createTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"VPS failed to reach running state",
			fmt.Sprintf("VPS %s did not reach running state: %s", vps.ID, err),
		)
		return
	}

	// Refresh state after VPS is running
	vps, err = r.client.GetVps(ctx, vps.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read VPS after creation", err.Error())
		return
	}

	if createReq.AutomatedSnapshotsEnabled != nil && vps.AutomatedSnapshotsEnabled == nil {
		resp.Diagnostics.AddError("Cannot verify VPS snapshot settings", fmt.Sprintf("VPS %s was created, but the target API does not expose automated_snapshots_enabled. Upgrade the API and refresh the existing VPS before retrying.", vps.ID))
		return
	}
	wantProtection := data.DeleteProtection.ValueBool()
	r.mapVpsToState(vps, &data)
	r.fetchVpsPassword(ctx, vps.ID, &data)
	if err := requireDeleteProtection(wantProtection, vps.DeleteProtection, &data.DeleteProtection, vps.ID); err != nil {
		resp.Diagnostics.AddError("Delete protection is not on", err.Error())
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VpsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vps, err := r.client.GetVps(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read VPS", err.Error())
		return
	}

	r.mapVpsToState(vps, &data)
	r.fetchVpsPassword(ctx, vps.ID, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VpsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state VpsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get timeout
	updateTimeout, diags := data.Timeouts.Update(ctx, 30*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	if err := changeDeleteProtection(ctx, data.DeleteProtection, state.DeleteProtection, data.ID.ValueString(), r.client.SetVpsDeleteProtection); err != nil {
		resp.Diagnostics.AddError("Failed to change VPS delete protection", err.Error())
		return
	}

	// Build update request
	updateReq := client.UpdateVpsRequest{}
	hasChanges := false

	if !data.ResourceProfile.Equal(state.ResourceProfile) {
		updateReq.ResourceProfile = data.ResourceProfile.ValueString()
		hasChanges = true
	}

	// An unconfigured value is unknown in any plan with a change; that is not a resize.
	if !data.CPUAllocationType.IsUnknown() && !data.CPUAllocationType.Equal(state.CPUAllocationType) {
		updateReq.CPUAllocationType = data.CPUAllocationType.ValueString()
		hasChanges = true
	}

	resize := hasChanges
	var switches client.VpsConfiguration
	if !data.AutoStart.Equal(state.AutoStart) {
		switches.AutoStart = knownVpsSwitch(data.AutoStart)
	}
	if !data.BackupEnabled.Equal(state.BackupEnabled) {
		switches.BackupEnabled = knownVpsSwitch(data.BackupEnabled)
	}
	if !data.MonitoringEnabled.Equal(state.MonitoringEnabled) {
		switches.MonitoringEnabled = knownVpsSwitch(data.MonitoringEnabled)
	}
	if switches != (client.VpsConfiguration{}) {
		updateReq.Configuration = &switches
		hasChanges = true
	}
	if !data.AutomatedSnapshotsEnabled.Equal(state.AutomatedSnapshotsEnabled) {
		updateReq.AutomatedSnapshotsEnabled = knownVpsSwitch(data.AutomatedSnapshotsEnabled)
		hasChanges = hasChanges || updateReq.AutomatedSnapshotsEnabled != nil
	}
	if hasChanges {
		tflog.Debug(ctx, "Updating VPS instance", map[string]interface{}{
			"id": data.ID.ValueString(),
		})

		// Older API versions replace the entire configuration map on PUT, including
		// provisioning metadata. Only send a partial edit after verifying support.
		if updateReq.Configuration != nil {
			existing, err := r.client.GetVps(ctx, data.ID.ValueString())
			if err != nil {
				resp.Diagnostics.AddError("Failed to read VPS before changing configuration", err.Error())
				return
			}
			if existing.Configuration == nil {
				resp.Diagnostics.AddError("VPS settings API upgrade required", "The target API must expose instance.configuration before individual VPS switches can be updated safely.")
				return
			}
		}
		_, err := r.client.UpdateVps(ctx, data.ID.ValueString(), updateReq)
		if err != nil {
			resp.Diagnostics.AddError("Failed to update VPS", err.Error())
			return
		}

		// The API updates requested specs before its resize job starts, so a stopped
		// status here cannot prove that the new sizing has reached the VM.
		vps, err := r.client.GetVps(ctx, data.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Failed to read VPS after update", err.Error())
			return
		}

		r.mapVpsToState(vps, &data)
		r.fetchVpsPassword(ctx, vps.ID, &data)
		if resize {
			resp.Diagnostics.AddWarning("VPS resize queued", "The API accepted the requested specs and queued a resize job. Terraform cannot verify that the new sizing is applied; check the VPS status before relying on the new capacity.")
		}
	}

	// Any path that did not go through UpdateVps still holds the plan's unknown
	// values for every computed attribute, because only `id` carries
	// UseStateForUnknown. Refresh from the API before writing state, or Terraform
	// rejects the apply. This covers a timeouts-only change and any other update
	// the hasChanges set does not recognise.
	if !hasChanges {
		vps, err := r.client.GetVps(ctx, data.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Failed to read VPS instance after update", err.Error())
			return
		}

		r.mapVpsToState(vps, &data)
		r.fetchVpsPassword(ctx, vps.ID, &data)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VpsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VpsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get timeout
	deleteTimeout, diags := data.Timeouts.Delete(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	vpsID := data.ID.ValueString()

	tflog.Debug(ctx, "Deleting VPS instance", map[string]interface{}{
		"id": vpsID,
	})

	err := deleteInstance(ctx, vpsID, "VPS", r.client.DeleteVps, r.client.GetVpsStatus, r.client.StopVps, r.client.WaitForVpsStatus, deleteTimeout)
	if err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete VPS", err.Error())
		return
	}

	// Wait for VPS to be deleted
	err = r.client.WaitForVpsDeletion(ctx, vpsID, deleteTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"VPS failed to be deleted",
			fmt.Sprintf("VPS %s was not deleted within the timeout: %s", vpsID, err),
		)
		return
	}
}

func (r *VpsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// extractImageID extracts the short image ID from a full registry path
// e.g., "registry.danubedata.ro/platform/kubevirt-ubuntu:ubuntu-24.04-2025.11.03" -> "ubuntu-24.04"
func extractImageID(fullPath string) string {
	// If it doesn't contain a registry path, return as-is
	if !strings.Contains(fullPath, "/") {
		return fullPath
	}

	// Extract the tag part after the colon
	// e.g., "kubevirt-ubuntu:ubuntu-24.04-2025.11.03" -> "ubuntu-24.04-2025.11.03"
	parts := strings.Split(fullPath, ":")
	if len(parts) < 2 {
		return fullPath
	}
	tag := parts[len(parts)-1]

	// Remove the date suffix (e.g., "-2025.11.03")
	// Pattern: distro-version-YYYY.MM.DD
	datePattern := regexp.MustCompile(`-\d{4}\.\d{2}\.\d{2}$`)
	imageID := datePattern.ReplaceAllString(tag, "")

	return imageID
}

func (r *VpsResource) mapVpsToState(vps *client.VpsInstance, data *VpsResourceModel) {
	data.ID = types.StringValue(vps.ID)
	data.Name = types.StringValue(vps.Name)
	mapDeleteProtection(vps.DeleteProtection, &data.DeleteProtection)
	if vps.Configuration != nil {
		data.AutoStart = types.BoolPointerValue(vps.Configuration.AutoStart)
		data.BackupEnabled = types.BoolPointerValue(vps.Configuration.BackupEnabled)
		data.MonitoringEnabled = types.BoolPointerValue(vps.Configuration.MonitoringEnabled)
	} else {
		if data.AutoStart.IsUnknown() {
			data.AutoStart = types.BoolNull()
		}
		if data.BackupEnabled.IsUnknown() {
			data.BackupEnabled = types.BoolNull()
		}
		if data.MonitoringEnabled.IsUnknown() {
			data.MonitoringEnabled = types.BoolNull()
		}
	}
	if vps.AutomatedSnapshotsEnabled != nil || data.AutomatedSnapshotsEnabled.IsUnknown() {
		data.AutomatedSnapshotsEnabled = types.BoolPointerValue(vps.AutomatedSnapshotsEnabled)
	}
	data.Status = types.StringValue(vps.Status)
	data.StatusLabel = types.StringValue(vps.StatusLabel)
	if vps.VNCAccessURL != nil {
		data.VNCAccessURL = types.StringValue(*vps.VNCAccessURL)
	} else {
		data.VNCAccessURL = types.StringNull()
	}
	data.TeamID = types.Int64Value(int64(vps.TeamID))
	data.UserID = types.Int64Value(int64(vps.UserID))
	data.CanBeStarted = types.BoolValue(vps.CanBeStarted)
	data.CanBeStopped = types.BoolValue(vps.CanBeStopped)
	data.CanBeRebooted = types.BoolValue(vps.CanBeRebooted)
	data.CanBeDestroyed = types.BoolValue(vps.CanBeDestroyed)
	data.ResourceProfile = types.StringValue(vps.ResourceProfile)
	if vps.CPUPlatform != "" {
		data.CPUPlatform = types.StringValue(vps.CPUPlatform)
	}
	if vps.NetworkTier != "" {
		data.NetworkTier = types.StringValue(vps.NetworkTier)
	}
	if vps.PrimaryIPv4FloatingIPID != nil {
		data.PrimaryIPv4FloatingIPID = types.StringValue(*vps.PrimaryIPv4FloatingIPID)
	} else {
		data.PrimaryIPv4FloatingIPID = types.StringNull()
	}
	if vps.PrimaryIPv6FloatingIPID != nil {
		data.PrimaryIPv6FloatingIPID = types.StringValue(*vps.PrimaryIPv6FloatingIPID)
	} else {
		data.PrimaryIPv6FloatingIPID = types.StringNull()
	}
	if vps.CPUAllocationType != "" {
		data.CPUAllocationType = types.StringValue(vps.CPUAllocationType)
	}
	// Preserve short IDs across image rebuilds, but expose a changed OS ID as drift.
	if data.Image.IsNull() || data.Image.IsUnknown() || (data.Image.ValueString() != vps.Image && data.Image.ValueString() != extractImageID(vps.Image)) {
		data.Image = types.StringValue(extractImageID(vps.Image))
	}
	data.Datacenter = types.StringValue(vps.Datacenter)
	data.CPUCores = types.Int64Value(int64(vps.CPUCores))
	data.MemorySizeGB = types.Int64Value(int64(vps.MemorySizeGB))
	data.StorageSizeGB = types.Int64Value(int64(vps.StorageSizeGB))
	data.MonthlyCostCents = types.Int64Value(int64(vps.MonthlyCostCents))
	data.MonthlyCost = types.Float64Value(vps.MonthlyCost)
	data.CreatedAt = types.StringValue(vps.CreatedAt)
	data.UpdatedAt = types.StringValue(vps.UpdatedAt)

	if vps.PublicIP != nil {
		data.PublicIP = types.StringValue(*vps.PublicIP)
	} else {
		data.PublicIP = types.StringNull()
	}

	if vps.PrivateIP != nil {
		data.PrivateIP = types.StringValue(*vps.PrivateIP)
	} else {
		data.PrivateIP = types.StringNull()
	}

	if vps.IPv6Address != nil {
		data.IPv6Address = types.StringValue(*vps.IPv6Address)
	} else {
		data.IPv6Address = types.StringNull()
	}

	if vps.DeployedAt != nil {
		data.DeployedAt = types.StringValue(*vps.DeployedAt)
	} else {
		data.DeployedAt = types.StringNull()
	}

	if vps.SSHKeyID != nil {
		data.SSHKeyID = types.StringValue(strconv.FormatInt(*vps.SSHKeyID, 10))
	} else {
		data.SSHKeyID = types.StringNull()
	}
}

// fetchVpsPassword populates the password field from the API only when it is not already
// user-supplied. The VPS password endpoint is only available once the instance is running;
// failures are logged and tolerated so that incomplete state doesn't block reconciliation.
func (r *VpsResource) fetchVpsPassword(ctx context.Context, id string, data *VpsResourceModel) {
	// Only fetch if the password was not user-supplied; otherwise Read would overwrite
	// the user's chosen password with whatever the API reports, causing perpetual drift.
	if !data.Password.IsNull() && !data.Password.IsUnknown() {
		return
	}
	creds, err := r.client.GetVpsPassword(ctx, id)
	if err != nil {
		tflog.Debug(ctx, "VPS password not yet available", map[string]interface{}{
			"id":    id,
			"error": err.Error(),
		})
		if data.Password.IsUnknown() {
			data.Password = types.StringNull()
		}
		return
	}
	if creds.Password == "" {
		data.Password = types.StringNull()
	} else {
		data.Password = types.StringValue(creds.Password)
	}
}

func knownVpsSwitch(v types.Bool) *bool {
	if v.IsUnknown() {
		return nil
	}
	return v.ValueBoolPointer()
}

func (m VpsResourceModel) switches() *client.VpsConfiguration {
	cfg := client.VpsConfiguration{
		AutoStart:         knownVpsSwitch(m.AutoStart),
		BackupEnabled:     knownVpsSwitch(m.BackupEnabled),
		MonitoringEnabled: knownVpsSwitch(m.MonitoringEnabled),
	}
	if cfg == (client.VpsConfiguration{}) {
		return nil
	}
	return &cfg
}

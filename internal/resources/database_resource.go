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
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &DatabaseResource{}
	_ resource.ResourceWithConfigure   = &DatabaseResource{}
	_ resource.ResourceWithImportState = &DatabaseResource{}
)

type DatabaseResource struct {
	client *client.Client
}

type DatabaseResourceModel struct {
	ID                               types.String   `tfsdk:"id"`
	Name                             types.String   `tfsdk:"name"`
	Status                           types.String   `tfsdk:"status"`
	Engine                           types.String   `tfsdk:"engine"`
	DatabaseName                     types.String   `tfsdk:"database_name"`
	ResourceProfile                  types.String   `tfsdk:"resource_profile"`
	StorageSizeGB                    types.Int64    `tfsdk:"storage_size_gb"`
	MemorySizeMB                     types.Int64    `tfsdk:"memory_size_mb"`
	CPUCores                         types.Int64    `tfsdk:"cpu_cores"`
	Version                          types.String   `tfsdk:"version"`
	Datacenter                       types.String   `tfsdk:"datacenter"`
	NetworkTier                      types.String   `tfsdk:"network_tier"`
	ParameterGroupID                 types.String   `tfsdk:"parameter_group_id"`
	Configuration                    types.Map      `tfsdk:"configuration"`
	AutomatedSnapshotsEnabled        types.Bool     `tfsdk:"automated_snapshots_enabled"`
	StorageAutoscalingEnabled        types.Bool     `tfsdk:"storage_autoscaling_enabled"`
	StorageAutoscaleThresholdPercent types.Int64    `tfsdk:"storage_autoscale_threshold_percent"`
	StorageAutoscaleIncrementGiB     types.Int64    `tfsdk:"storage_autoscale_increment_gib"`
	Endpoint                         types.String   `tfsdk:"endpoint"`
	Port                             types.Int64    `tfsdk:"port"`
	Username                         types.String   `tfsdk:"username"`
	Password                         types.String   `tfsdk:"password"`
	ConnectionInfo                   types.String   `tfsdk:"connection_info"`
	DnsEnabled                       types.Bool     `tfsdk:"dns_enabled"`
	MonthlyCostCents                 types.Int64    `tfsdk:"monthly_cost_cents"`
	MonthlyCost                      types.Float64  `tfsdk:"monthly_cost"`
	DeployedAt                       types.String   `tfsdk:"deployed_at"`
	CreatedAt                        types.String   `tfsdk:"created_at"`
	UpdatedAt                        types.String   `tfsdk:"updated_at"`
	DeleteProtection                 types.Bool     `tfsdk:"delete_protection"`
	Timeouts                         timeouts.Value `tfsdk:"timeouts"`
}

func NewDatabaseResource() resource.Resource {
	return &DatabaseResource{}
}

func (r *DatabaseResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database"
}

func (r *DatabaseResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a DanubeData database instance (MySQL, PostgreSQL, or MariaDB).",
		Attributes: map[string]schema.Attribute{
			"delete_protection": deleteProtectionAttribute("to delete the database and to restore a backup over it"),
			"id": schema.StringAttribute{
				Description: "Unique identifier for the database instance.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name of the database instance. Must start with a lowercase letter, followed by lowercase letters, digits, or hyphens.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`),
						"must start with a lowercase letter and contain only lowercase letters, digits, or hyphens",
					),
					stringvalidator.LengthBetween(2, 46),
				},
			},
			"status": schema.StringAttribute{
				Description: "Current status of the database instance (pending, provisioning, running, stopped, error).",
				Computed:    true,
			},
			"engine": schema.StringAttribute{
				Description: "Database engine (mysql, postgresql, mariadb).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("mysql", "postgresql", "mariadb"),
				},
			},
			"database_name": schema.StringAttribute{
				Description: "Name of the initial database to create. Must start with a letter and contain only letters, numbers, and underscores.",
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*$`),
						"must start with a letter and contain only letters, numbers, and underscores",
					),
					stringvalidator.LengthAtMost(64),
				},
			},
			"resource_profile": schema.StringAttribute{
				Description: "Plan slug selecting CPU, memory and included storage: " +
					"micro (DD Puiu), small (DD Uzlina), medium (DD Matita), large (DD Sinoe). " +
					"Use the slug, not the display name.",
				Required: true,
			},
			"storage_size_gb": schema.Int64Attribute{
				Description: "Storage size in GB. Defaults to the resource_profile's minimum; may only be increased afterwards (the API rejects shrinking).",
				Optional:    true,
				Computed:    true,
			},
			"memory_size_mb": schema.Int64Attribute{
				Description: "Memory size in MB. Derived from resource_profile.",
				Computed:    true,
			},
			"cpu_cores": schema.Int64Attribute{
				Description: "Number of CPU cores. Derived from resource_profile.",
				Computed:    true,
			},
			"version": schema.StringAttribute{
				Description:   "Version of the database software.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"datacenter": schema.StringAttribute{
				Description: "Datacenter location (fsn1, nbg1, hel1).",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("fsn1", "nbg1", "hel1"),
				},
			},
			"parameter_group_id": schema.StringAttribute{
				Description: "ID of the parameter group to use for custom configuration.",
				Optional:    true,
				Validators:  []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^[1-9][0-9]*$`), "must be a positive numeric ID")},
			},
			"network_tier": schema.StringAttribute{
				Description:   "Network tier (standard or 10g). The 10g tier requires account enrollment and location availability.",
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf("standard", "10g")},
			},
			"configuration": schema.MapAttribute{
				Description: "Engine settings that override unlocked parameter group settings. Refresh reads the public overrides listed by the API and retains other configured keys.",
				Optional:    true,
				ElementType: types.StringType,
			},
			"automated_snapshots_enabled": schema.BoolAttribute{
				Description: "Enable or disable automated backups. Defaults to the database engine’s current backup policy.",
				Computed:    true,
				Optional:    true,
			},
			"storage_autoscaling_enabled": schema.BoolAttribute{Optional: true, Computed: true, Description: "Grow storage automatically as it fills. Supported only for database types whose storage can grow."},
			"storage_autoscale_threshold_percent": schema.Int64Attribute{
				Optional: true, Computed: true, Description: "Storage usage percent that triggers an automatic growth step.",
				Validators: []validator.Int64{int64validator.Between(1, 100)},
			},
			"storage_autoscale_increment_gib": schema.Int64Attribute{
				Optional: true, Computed: true, Description: "GiB added at each automatic growth step.",
				Validators: []validator.Int64{int64validator.AtLeast(1)},
			},
			"endpoint": schema.StringAttribute{
				Description: "Connection endpoint for the database instance.",
				Computed:    true,
			},
			"port": schema.Int64Attribute{
				Description: "Port number for the database instance.",
				Computed:    true,
			},
			"username": schema.StringAttribute{
				Description: "Root username for the database instance.",
				Computed:    true,
			},
			"password": schema.StringAttribute{
				Description: "Root password for the database instance.",
				Computed:    true,
				Sensitive:   true,
			},
			"connection_info": schema.StringAttribute{
				Description: "Connection URI for the database instance (e.g. mysql://user:pass@host:3306/db).",
				Computed:    true,
				Sensitive:   true,
			},
			"dns_enabled": schema.BoolAttribute{
				Description: "Whether public DNS (and TCP LoadBalancer exposure) is enabled for the database. Defaults to false. Note: the API does not currently return the live DNS state, so out-of-band changes will not be detected until the next apply that explicitly re-sets this field.",
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
			},
			"monthly_cost_cents": schema.Int64Attribute{
				Description: "Monthly cost in cents.",
				Computed:    true,
			},
			"monthly_cost": schema.Float64Attribute{
				Description: "Monthly cost in euros.",
				Computed:    true,
			},
			"deployed_at": schema.StringAttribute{
				Description: "Timestamp when the database instance was deployed.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the database instance was created.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp when the database instance was last updated.",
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

func (r *DatabaseResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *DatabaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API always provisions at the resource_profile's minimum storage; a larger
	// configured value is applied via a follow-up resize once the instance is running.
	plannedStorageSizeGB := data.StorageSizeGB

	createTimeout, diags := data.Timeouts.Create(ctx, 30*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout)
	defer cancel()

	createReq := client.CreateDatabaseRequest{
		Name:            data.Name.ValueString(),
		Provider:        data.Engine.ValueString(),
		Datacenter:      data.Datacenter.ValueString(),
		ResourceProfile: data.ResourceProfile.ValueString(),
	}
	if !data.DeleteProtection.IsUnknown() {
		createReq.DeleteProtection = data.DeleteProtection.ValueBoolPointer()
	}
	if !data.NetworkTier.IsNull() && !data.NetworkTier.IsUnknown() {
		createReq.NetworkTier = data.NetworkTier.ValueString()
	}
	if !data.StorageAutoscalingEnabled.IsNull() && !data.StorageAutoscalingEnabled.IsUnknown() {
		enabled := data.StorageAutoscalingEnabled.ValueBool()
		createReq.StorageAutoscalingEnabled = &enabled
	}
	if !data.StorageAutoscaleThresholdPercent.IsNull() && !data.StorageAutoscaleThresholdPercent.IsUnknown() {
		threshold := int(data.StorageAutoscaleThresholdPercent.ValueInt64())
		createReq.StorageAutoscaleThresholdPercent = &threshold
	}
	if !data.StorageAutoscaleIncrementGiB.IsNull() && !data.StorageAutoscaleIncrementGiB.IsUnknown() {
		increment := int(data.StorageAutoscaleIncrementGiB.ValueInt64())
		createReq.StorageAutoscaleIncrementGiB = &increment
	}
	if !data.Configuration.IsNull() && !data.Configuration.IsUnknown() {
		config := make(map[string]string)
		resp.Diagnostics.Append(data.Configuration.ElementsAs(ctx, &config, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		createReq.Configuration = config
	}

	if !data.DatabaseName.IsNull() && !data.DatabaseName.IsUnknown() {
		createReq.DatabaseName = data.DatabaseName.ValueString()
	}

	if !data.Version.IsNull() && !data.Version.IsUnknown() {
		createReq.Version = data.Version.ValueString()
	}

	if !data.ParameterGroupID.IsNull() && !data.ParameterGroupID.IsUnknown() {
		paramGroupID, err := strconv.Atoi(data.ParameterGroupID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Invalid parameter group ID", err.Error())
			return
		}
		createReq.ParameterGroupID = &paramGroupID
	}

	tflog.Debug(ctx, "Creating database instance", map[string]interface{}{
		"name":   data.Name.ValueString(),
		"engine": data.Engine.ValueString(),
	})

	database, err := r.client.CreateDatabase(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create database instance", err.Error())
		return
	}

	data.ID = types.StringValue(database.ID)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), database.ID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "Database instance created, waiting for running state", map[string]interface{}{
		"id":   database.ID,
		"name": database.Name,
	})

	err = r.client.WaitForDatabaseStatus(ctx, database.ID, "running", createTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"Database instance failed to reach running state",
			fmt.Sprintf("Database %s did not reach running state: %s", database.ID, err),
		)
		return
	}

	database, err = r.client.GetDatabase(ctx, database.ID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read database instance after creation", err.Error())
		return
	}

	requestedSnapshots := data.AutomatedSnapshotsEnabled
	wantProtection := data.DeleteProtection.ValueBool()
	r.mapDatabaseToState(database, &data)
	r.fetchDatabaseCredentials(ctx, database.ID, &data)
	if err := requireDeleteProtection(wantProtection, database.DeleteProtection, &data.DeleteProtection, database.ID); err != nil {
		resp.Diagnostics.AddError("Delete protection is not on", err.Error())
	}

	// Save state *before* attempting the storage grow and DNS toggle so that a failing
	// follow-up call doesn't leave the user with a provisioned-but-untracked instance.
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if target, needed := databaseNeedsStorageGrow(plannedStorageSizeGB, database.StorageSizeGB); needed {
		tflog.Info(ctx, "Growing database storage to configured size", map[string]interface{}{
			"id":              database.ID,
			"storage_size_gb": target,
		})

		// Storage-only updates are persisted synchronously and never leave the
		// running status, so the response already carries the final value.
		updated, err := r.client.UpdateDatabase(ctx, database.ID, client.UpdateDatabaseRequest{StorageSizeGB: &target})
		if err != nil {
			resp.Diagnostics.AddError("Failed to grow database storage after creation", err.Error())
			return
		}

		r.mapDatabaseToState(updated, &data)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if data.DnsEnabled.ValueBool() {
		if err := r.client.EnableDatabaseDns(ctx, database.ID); err != nil {
			resp.Diagnostics.AddError("Failed to enable database DNS", err.Error())
			return
		}
	}

	if !requestedSnapshots.IsNull() && !requestedSnapshots.IsUnknown() && (database.AutomatedSnapshotsEnabled == nil || requestedSnapshots.ValueBool() != *database.AutomatedSnapshotsEnabled) {
		enabled := requestedSnapshots.ValueBool()
		updated, err := r.client.UpdateDatabase(ctx, database.ID, client.UpdateDatabaseRequest{AutomatedSnapshotsEnabled: &enabled})
		if err != nil {
			resp.Diagnostics.AddError("Failed to configure automated database backups", err.Error())
			return
		}
		data.AutomatedSnapshotsEnabled = requestedSnapshots
		if updated.AutomatedSnapshotsEnabled != nil {
			data.AutomatedSnapshotsEnabled = types.BoolPointerValue(updated.AutomatedSnapshotsEnabled)
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	}
}

func (r *DatabaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	database, err := r.client.GetDatabase(ctx, data.ID.ValueString())
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read database instance", err.Error())
		return
	}

	r.refreshDatabase(ctx, database, &data, data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatabaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DatabaseResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateTimeout, diags := data.Timeouts.Update(ctx, 30*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()

	if err := changeDeleteProtection(ctx, data.DeleteProtection, state.DeleteProtection, data.ID.ValueString(), r.client.SetDatabaseDeleteProtection); err != nil {
		resp.Diagnostics.AddError("Failed to change database delete protection", err.Error())
		return
	}

	updateReq := client.UpdateDatabaseRequest{}
	hasChanges := false

	if !data.ResourceProfile.Equal(state.ResourceProfile) {
		updateReq.ResourceProfile = data.ResourceProfile.ValueString()
		hasChanges = true
	}

	if !data.ParameterGroupID.Equal(state.ParameterGroupID) {
		if data.ParameterGroupID.IsNull() {
			updateReq.ParameterGroupID = new(*int)
		} else {
			paramGroupID, err := strconv.Atoi(data.ParameterGroupID.ValueString())
			if err != nil {
				resp.Diagnostics.AddError("Invalid parameter group ID", err.Error())
				return
			}
			paramGroupIDPtr := &paramGroupID
			updateReq.ParameterGroupID = &paramGroupIDPtr
		}
		hasChanges = true
	}
	if !data.Configuration.Equal(state.Configuration) {
		config := make(map[string]string)
		if !data.Configuration.IsNull() {
			resp.Diagnostics.Append(data.Configuration.ElementsAs(ctx, &config, false)...)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		updateReq.Configuration = &config
		hasChanges = true
	}
	// Unconfigured values are unknown in any plan with a change, and unknown reads as "off".
	changed := func(plan, prior attr.Value) bool { return !plan.IsUnknown() && !plan.Equal(prior) }
	if changed(data.StorageAutoscalingEnabled, state.StorageAutoscalingEnabled) || changed(data.StorageAutoscaleThresholdPercent, state.StorageAutoscaleThresholdPercent) || changed(data.StorageAutoscaleIncrementGiB, state.StorageAutoscaleIncrementGiB) {
		enabled := data.StorageAutoscalingEnabled.ValueBool()
		if data.StorageAutoscalingEnabled.IsUnknown() {
			enabled = state.StorageAutoscalingEnabled.ValueBool()
		}
		updateReq.StorageAutoscalingEnabled = &enabled
		if !data.StorageAutoscaleThresholdPercent.IsNull() && !data.StorageAutoscaleThresholdPercent.IsUnknown() {
			threshold := int(data.StorageAutoscaleThresholdPercent.ValueInt64())
			updateReq.StorageAutoscaleThresholdPercent = &threshold
		}
		if !data.StorageAutoscaleIncrementGiB.IsNull() && !data.StorageAutoscaleIncrementGiB.IsUnknown() {
			increment := int(data.StorageAutoscaleIncrementGiB.ValueInt64())
			updateReq.StorageAutoscaleIncrementGiB = &increment
		}
		hasChanges = true
	}
	if !data.AutomatedSnapshotsEnabled.Equal(state.AutomatedSnapshotsEnabled) && !data.AutomatedSnapshotsEnabled.IsNull() && !data.AutomatedSnapshotsEnabled.IsUnknown() {
		enabled := data.AutomatedSnapshotsEnabled.ValueBool()
		updateReq.AutomatedSnapshotsEnabled = &enabled
		hasChanges = true
	}

	if !data.StorageSizeGB.Equal(state.StorageSizeGB) && !data.StorageSizeGB.IsNull() && !data.StorageSizeGB.IsUnknown() {
		storageSizeGB := int(data.StorageSizeGB.ValueInt64())
		updateReq.StorageSizeGB = &storageSizeGB
		hasChanges = true
	}

	if hasChanges {
		tflog.Debug(ctx, "Updating database instance", map[string]interface{}{
			"id": data.ID.ValueString(),
		})

		database, err := r.client.UpdateDatabase(ctx, data.ID.ValueString(), updateReq)
		if err != nil {
			resp.Diagnostics.AddError("Failed to update database instance", err.Error())
			return
		}

		// Note: We don't wait for running status here because the backend
		// processes updates asynchronously via a job that sets status to "pending".
		// The status will return to "running" after ArgoCD deploys the changes.
		// Waiting here would cause a timeout since the API returns before the job runs.

		r.mapDatabaseToState(database, &data)
		r.fetchDatabaseCredentials(ctx, database.ID, &data)
	}

	dnsChanged := !data.DnsEnabled.Equal(state.DnsEnabled)

	if dnsChanged {
		if data.DnsEnabled.ValueBool() {
			if err := r.client.EnableDatabaseDns(ctx, data.ID.ValueString()); err != nil {
				resp.Diagnostics.AddError("Failed to enable database DNS", err.Error())
				return
			}
		} else {
			if err := r.client.DisableDatabaseDns(ctx, data.ID.ValueString()); err != nil {
				resp.Diagnostics.AddError("Failed to disable database DNS", err.Error())
				return
			}
		}
	}

	// Any path that did not go through UpdateDatabase still holds the plan's
	// unknown values for every computed attribute, because only `id` carries
	// UseStateForUnknown. Refresh from the API before writing state, or
	// Terraform rejects the apply. This covers a DNS-only change and any other
	// update the hasChanges set does not recognise.
	if !hasChanges {
		database, err := r.client.GetDatabase(ctx, data.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Failed to read database instance after update", err.Error())
			return
		}

		r.refreshDatabase(ctx, database, &data, state, &resp.Diagnostics)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DatabaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatabaseResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteTimeout, diags := data.Timeouts.Delete(ctx, 15*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()

	databaseID := data.ID.ValueString()

	tflog.Debug(ctx, "Deleting database instance", map[string]interface{}{
		"id": databaseID,
	})

	err := deleteInstance(ctx, databaseID, "Database instance", r.client.DeleteDatabase, r.client.GetDatabaseStatus, nil, r.client.WaitForDatabaseStatus, deleteTimeout)
	if err != nil {
		if client.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError("Failed to delete database instance", err.Error())
		return
	}

	err = r.client.WaitForDatabaseDeletion(ctx, databaseID, deleteTimeout)
	if err != nil {
		resp.Diagnostics.AddError(
			"Database instance failed to be deleted",
			fmt.Sprintf("Database %s was not deleted within the timeout: %s", databaseID, err),
		)
		return
	}
}

func (r *DatabaseResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	refuseProtectedRemoval(ctx, req, resp)
}

func (r *DatabaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *DatabaseResource) mapDatabaseToState(database *client.DatabaseInstance, data *DatabaseResourceModel) {
	data.ID = types.StringValue(database.ID)
	data.Name = types.StringValue(database.Name)
	mapDeleteProtection(database.DeleteProtection, &data.DeleteProtection)
	data.Status = types.StringValue(database.Status)
	engineType := database.Provider.Type
	if engineType == "" {
		engineType = strings.ToLower(database.Engine.Name)
	}
	data.Engine = types.StringValue(engineType)
	data.ResourceProfile = types.StringValue(database.ResourceProfile)
	data.StorageSizeGB = types.Int64Value(int64(database.StorageSizeGB))
	data.MemorySizeMB = types.Int64Value(int64(database.MemorySizeMB))
	data.CPUCores = types.Int64Value(int64(database.CPUCores))
	data.MonthlyCostCents = types.Int64Value(int64(database.MonthlyCostCents))
	data.MonthlyCost = types.Float64Value(database.MonthlyCostDollars)
	data.CreatedAt = types.StringValue(database.CreatedAt)
	data.UpdatedAt = types.StringValue(database.UpdatedAt)

	// Map datacenter - preserve from state if not returned by API
	if database.Datacenter != "" {
		data.Datacenter = types.StringValue(database.Datacenter)
	}
	if database.NetworkTier != "" {
		data.NetworkTier = types.StringValue(database.NetworkTier)
	}
	if database.StorageAutoscalePolicy != nil {
		data.StorageAutoscalingEnabled = types.BoolValue(database.StorageAutoscalePolicy.Enabled)
		data.StorageAutoscaleThresholdPercent = types.Int64Value(int64(database.StorageAutoscalePolicy.ThresholdPercent))
		data.StorageAutoscaleIncrementGiB = types.Int64Value(int64(database.StorageAutoscalePolicy.IncrementGiB))
	} else {
		data.StorageAutoscalingEnabled = types.BoolNull()
		data.StorageAutoscaleThresholdPercent = types.Int64Null()
		data.StorageAutoscaleIncrementGiB = types.Int64Null()
	}

	// Map database_name if returned by API
	if database.DatabaseName != nil {
		data.DatabaseName = types.StringValue(*database.DatabaseName)
	}

	if database.Version != "" {
		data.Version = types.StringValue(database.Version)
	} else {
		data.Version = types.StringNull()
	}

	if database.Endpoint != nil {
		data.Endpoint = types.StringValue(*database.Endpoint)
	} else {
		data.Endpoint = types.StringNull()
	}

	if database.Port != nil {
		data.Port = types.Int64Value(int64(*database.Port))
	} else {
		data.Port = types.Int64Null()
	}

	if database.Username != nil {
		data.Username = types.StringValue(*database.Username)
	} else {
		data.Username = types.StringNull()
	}

	if database.DeployedAt != nil {
		data.DeployedAt = types.StringValue(*database.DeployedAt)
	} else {
		data.DeployedAt = types.StringNull()
	}

	if database.ParameterGroupID != nil {
		data.ParameterGroupID = types.StringValue(database.ParameterGroupID.String())
	} else if database.ReadableConfigurationKeys != nil {
		data.ParameterGroupID = types.StringNull()
	}
	if database.AutomatedSnapshotsEnabled != nil || data.AutomatedSnapshotsEnabled.IsUnknown() {
		data.AutomatedSnapshotsEnabled = types.BoolPointerValue(database.AutomatedSnapshotsEnabled)
	}
	if database.ReadableConfigurationKeys != nil {
		overrides := make(map[string]attr.Value)
		for key, value := range data.Configuration.Elements() {
			overrides[key] = value
		}
		for _, key := range database.ReadableConfigurationKeys {
			delete(overrides, key)
			if value, ok := database.Configuration[key]; ok {
				overrides[key] = types.StringValue(value)
			}
		}
		if len(overrides) > 0 || !data.Configuration.IsNull() {
			data.Configuration = types.MapValueMust(types.StringType, overrides)
		}
	}
}

// databaseNeedsStorageGrow reports whether the configured storage size exceeds what the
// API provisioned, returning the target size to grow to. Values at or below the
// provisioned size are left to the normal state mapping (the API rejects shrinking).
func databaseNeedsStorageGrow(planned types.Int64, actualGB int) (int, bool) {
	if planned.IsNull() || planned.IsUnknown() {
		return 0, false
	}

	target := int(planned.ValueInt64())
	if target <= actualGB {
		return 0, false
	}

	return target, true
}

// refreshDatabase maps a GET answer into data. A held database keeps the credentials of prior: the API
// refuses them until it is restored, and the GET answer itself carries no username.
func (r *DatabaseResource) refreshDatabase(ctx context.Context, database *client.DatabaseInstance, data *DatabaseResourceModel, prior DatabaseResourceModel, diags *diag.Diagnostics) {
	r.mapDatabaseToState(database, data)
	if database.DeleteAfter == nil {
		r.fetchDatabaseCredentials(ctx, database.ID, data)
		return
	}
	data.Username, data.Password, data.ConnectionInfo = prior.Username, prior.Password, prior.ConnectionInfo
	warnDeletedAwaitingErasure(diags, "Database", "database", database.Name, database.ID, *database.DeleteAfter)
}

// fetchDatabaseCredentials populates username, password, and connection_info from the API.
// Credentials are only available once the instance is running; failures are logged and tolerated.
func (r *DatabaseResource) fetchDatabaseCredentials(ctx context.Context, id string, data *DatabaseResourceModel) {
	creds, err := r.client.GetDatabaseCredentials(ctx, id)
	if err != nil {
		tflog.Debug(ctx, "Database credentials not yet available", map[string]interface{}{
			"id":    id,
			"error": err.Error(),
		})
		data.Password = types.StringNull()
		data.ConnectionInfo = types.StringNull()
		return
	}
	data.Username = types.StringValue(creds.Username)
	data.Password = types.StringValue(creds.Password)
	data.ConnectionInfo = types.StringValue(creds.ConnectionInfo)
}

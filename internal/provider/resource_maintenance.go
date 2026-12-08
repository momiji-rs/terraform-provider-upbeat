package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var (
	_ resource.Resource                   = &MaintenanceResource{}
	_ resource.ResourceWithImportState    = &MaintenanceResource{}
	_ resource.ResourceWithValidateConfig = &MaintenanceResource{}
)

// MaintenanceResource manages an `upbeat_maintenance` scheduled window resource.
type MaintenanceResource struct {
	client *client.Client
}

// NewMaintenanceResource returns a new MaintenanceResource instance.
func NewMaintenanceResource() resource.Resource {
	return &MaintenanceResource{}
}

type maintenanceResourceModel struct {
	ID               types.String `tfsdk:"id"`
	Title            types.String `tfsdk:"title"`
	Description      types.String `tfsdk:"description"`
	Status           types.String `tfsdk:"status"`
	AffectedMonitors types.Set    `tfsdk:"affected_monitors"`
	ScheduledStart   types.String `tfsdk:"scheduled_start"`
	ScheduledEnd     types.String `tfsdk:"scheduled_end"`
	CreatedAt        types.String `tfsdk:"created_at"`
	UpdatedAt        types.String `tfsdk:"updated_at"`
}

func (r *MaintenanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_maintenance"
}

func (r *MaintenanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a public status page scheduled maintenance window in `upbeat` (v0.5.0+).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Stable unique identifier for the maintenance window (e.g. `MAINT-2026-18`).",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"title": schema.StringAttribute{
				MarkdownDescription: "Short headline displayed on the public status page.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Detailed maintenance notes and customer impact summary.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Lifecycle status: `scheduled`, `in_progress`, `completed`, or `cancelled`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("scheduled"),
				Validators:          []validator.String{stringvalidator.OneOf("scheduled", "in_progress", "completed", "cancelled")},
			},
			"affected_monitors": schema.SetAttribute{
				MarkdownDescription: "Set of monitor IDs affected by this maintenance window.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
			},
			"scheduled_start": schema.StringAttribute{
				MarkdownDescription: "UTC RFC3339 start timestamp (e.g. `2026-12-10T04:00:00Z`).",
				Required:            true,
			},
			"scheduled_end": schema.StringAttribute{
				MarkdownDescription: "UTC RFC3339 end timestamp (must be after `scheduled_start`).",
				Required:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 creation timestamp assigned by the server.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 last update timestamp assigned by the server.",
				Computed:            true,
			},
		},
	}
}

func (r *MaintenanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *MaintenanceResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data maintenanceResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.ScheduledStart.IsUnknown() || data.ScheduledEnd.IsUnknown() {
		return
	}
	start, errStart := time.Parse(time.RFC3339, data.ScheduledStart.ValueString())
	if errStart != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("scheduled_start"),
			"Invalid RFC3339 Timestamp",
			fmt.Sprintf("`scheduled_start` must be a valid RFC3339 timestamp: %s", errStart),
		)
		return
	}
	end, errEnd := time.Parse(time.RFC3339, data.ScheduledEnd.ValueString())
	if errEnd != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("scheduled_end"),
			"Invalid RFC3339 Timestamp",
			fmt.Sprintf("`scheduled_end` must be a valid RFC3339 timestamp: %s", errEnd),
		)
		return
	}
	if !end.After(start) {
		resp.Diagnostics.AddAttributeError(
			path.Root("scheduled_end"),
			"Invalid Maintenance Window",
			"`scheduled_end` must be strictly after `scheduled_start`.",
		)
	}
}

func (r *MaintenanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan maintenanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	window := maintenanceModelToClient(ctx, &plan)
	created, err := r.client.CreateMaintenance(ctx, window)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Maintenance Window", err.Error())
		return
	}

	maintenanceClientToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MaintenanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state maintenanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	got, err := r.client.GetMaintenance(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Maintenance Window", err.Error())
		return
	}

	maintenanceClientToModel(got, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *MaintenanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan maintenanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	window := maintenanceModelToClient(ctx, &plan)
	updated, err := r.client.UpdateMaintenance(ctx, window)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Maintenance Window", err.Error())
		return
	}

	maintenanceClientToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MaintenanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state maintenanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteMaintenance(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Maintenance Window", err.Error())
	}
}

func (r *MaintenanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func maintenanceModelToClient(ctx context.Context, m *maintenanceResourceModel) client.MaintenanceWindow {
	affected := []string{}
	if !m.AffectedMonitors.IsNull() && !m.AffectedMonitors.IsUnknown() {
		_ = m.AffectedMonitors.ElementsAs(ctx, &affected, false)
		sort.Strings(affected)
	}
	return client.MaintenanceWindow{
		ID:               m.ID.ValueString(),
		Title:            m.Title.ValueString(),
		Description:      m.Description.ValueString(),
		Status:           m.Status.ValueString(),
		AffectedMonitors: affected,
		ScheduledStart:   m.ScheduledStart.ValueString(),
		ScheduledEnd:     m.ScheduledEnd.ValueString(),
	}
}

func maintenanceClientToModel(w *client.MaintenanceWindow, m *maintenanceResourceModel) {
	m.ID = types.StringValue(w.ID)
	m.Title = types.StringValue(w.Title)
	m.Description = types.StringValue(w.Description)
	m.Status = types.StringValue(w.Status)

	affected := make([]string, len(w.AffectedMonitors))
	copy(affected, w.AffectedMonitors)
	sort.Strings(affected)
	vals := make([]attr.Value, 0, len(affected))
	for _, id := range affected {
		vals = append(vals, types.StringValue(id))
	}
	m.AffectedMonitors = types.SetValueMust(types.StringType, vals)

	m.ScheduledStart = types.StringValue(w.ScheduledStart)
	m.ScheduledEnd = types.StringValue(w.ScheduledEnd)
	m.CreatedAt = types.StringValue(w.CreatedAt)
	m.UpdatedAt = types.StringValue(w.UpdatedAt)
}

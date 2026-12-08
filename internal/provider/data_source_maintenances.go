package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var _ datasource.DataSource = &MaintenancesDataSource{}

// MaintenancesDataSource lists scheduled maintenance windows from `upbeat`.
type MaintenancesDataSource struct {
	client *client.Client
}

// NewMaintenancesDataSource returns a new MaintenancesDataSource instance.
func NewMaintenancesDataSource() datasource.DataSource {
	return &MaintenancesDataSource{}
}

type maintenancesDataSourceModel struct {
	Maintenances []maintenanceResourceModel `tfsdk:"maintenances"`
}

func (d *MaintenancesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_maintenances"
}

func (d *MaintenancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists scheduled maintenance windows from `upbeat` (v0.5.0+).",
		Attributes: map[string]schema.Attribute{
			"maintenances": schema.ListNestedAttribute{
				MarkdownDescription: "Scheduled and historical maintenance windows.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							MarkdownDescription: "Maintenance window ID.",
							Computed:            true,
						},
						"title": schema.StringAttribute{
							MarkdownDescription: "Maintenance title.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Maintenance description.",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "Maintenance lifecycle status.",
							Computed:            true,
						},
						"affected_monitors": schema.SetAttribute{
							MarkdownDescription: "Affected monitor IDs.",
							ElementType:         types.StringType,
							Computed:            true,
						},
						"scheduled_start": schema.StringAttribute{
							MarkdownDescription: "Scheduled start timestamp (RFC3339).",
							Computed:            true,
						},
						"scheduled_end": schema.StringAttribute{
							MarkdownDescription: "Scheduled end timestamp (RFC3339).",
							Computed:            true,
						},
						"created_at": schema.StringAttribute{
							MarkdownDescription: "Creation timestamp (RFC3339).",
							Computed:            true,
						},
						"updated_at": schema.StringAttribute{
							MarkdownDescription: "Last update timestamp (RFC3339).",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *MaintenancesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T", req.ProviderData),
		)
		return
	}
	d.client = c
}

func (d *MaintenancesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	list, err := d.client.ListMaintenances(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error Listing Maintenances", err.Error())
		return
	}

	var data maintenancesDataSourceModel
	data.Maintenances = make([]maintenanceResourceModel, 0, len(list))
	for _, w := range list {
		vals := make([]attr.Value, 0, len(w.AffectedMonitors))
		for _, id := range w.AffectedMonitors {
			vals = append(vals, types.StringValue(id))
		}
		data.Maintenances = append(data.Maintenances, maintenanceResourceModel{
			ID:               types.StringValue(w.ID),
			Title:            types.StringValue(w.Title),
			Description:      types.StringValue(w.Description),
			Status:           types.StringValue(w.Status),
			AffectedMonitors: types.SetValueMust(types.StringType, vals),
			ScheduledStart:   types.StringValue(w.ScheduledStart),
			ScheduledEnd:     types.StringValue(w.ScheduledEnd),
			CreatedAt:        types.StringValue(w.CreatedAt),
			UpdatedAt:        types.StringValue(w.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

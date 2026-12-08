package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var _ datasource.DataSource = &IncidentsDataSource{}

// IncidentsDataSource lists incidents from `upbeat`.
type IncidentsDataSource struct {
	client *client.Client
}

// NewIncidentsDataSource returns a new IncidentsDataSource instance.
func NewIncidentsDataSource() datasource.DataSource {
	return &IncidentsDataSource{}
}

type incidentsDataSourceModel struct {
	IncludeResolved types.Bool            `tfsdk:"include_resolved"`
	Incidents       []incidentItemModel   `tfsdk:"incidents"`
}

type incidentItemModel struct {
	ID           types.Int64  `tfsdk:"id"`
	MonitorID    types.String `tfsdk:"monitor_id"`
	State        types.String `tfsdk:"state"`
	OpenedAt     types.String `tfsdk:"opened_at"`
	ResolvedAt   types.String `tfsdk:"resolved_at"`
	FailureCount types.Int64  `tfsdk:"failure_count"`
	ErrorClass   types.String `tfsdk:"error_class"`
	LastError    types.String `tfsdk:"last_error"`
	Title        types.String `tfsdk:"title"`
	Severity     types.String `tfsdk:"severity"`
}

func (d *IncidentsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_incidents"
}

func (d *IncidentsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists active or historical incidents from `upbeat`.",
		Attributes: map[string]schema.Attribute{
			"include_resolved": schema.BoolAttribute{
				MarkdownDescription: "Include resolved incidents in addition to open/acknowledged ones. Defaults to `false`.",
				Optional:            true,
			},
			"incidents": schema.ListNestedAttribute{
				MarkdownDescription: "Matching incidents ordered newest-first.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							MarkdownDescription: "Incident ID.",
							Computed:            true,
						},
						"monitor_id": schema.StringAttribute{
							MarkdownDescription: "Associated monitor ID.",
							Computed:            true,
						},
						"state": schema.StringAttribute{
							MarkdownDescription: "Lifecycle state (`open`, `acknowledged`, or `resolved`).",
							Computed:            true,
						},
						"opened_at": schema.StringAttribute{
							MarkdownDescription: "RFC3339 timestamp when the incident opened.",
							Computed:            true,
						},
						"resolved_at": schema.StringAttribute{
							MarkdownDescription: "RFC3339 timestamp when the incident resolved, if closed.",
							Computed:            true,
						},
						"failure_count": schema.Int64Attribute{
							MarkdownDescription: "Number of consecutive failures recorded.",
							Computed:            true,
						},
						"error_class": schema.StringAttribute{
							MarkdownDescription: "Failure classification, if recorded.",
							Computed:            true,
						},
						"last_error": schema.StringAttribute{
							MarkdownDescription: "Most recent error message.",
							Computed:            true,
						},
						"title": schema.StringAttribute{
							MarkdownDescription: "Optional public incident title.",
							Computed:            true,
						},
						"severity": schema.StringAttribute{
							MarkdownDescription: "Optional incident severity (`minor`, `major`, `critical`).",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *IncidentsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *IncidentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data incidentsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	includeResolved := false
	if !data.IncludeResolved.IsNull() && !data.IncludeResolved.IsUnknown() {
		includeResolved = data.IncludeResolved.ValueBool()
	}

	incidents, err := d.client.ListIncidents(ctx, includeResolved)
	if err != nil {
		resp.Diagnostics.AddError("Error Listing Incidents", err.Error())
		return
	}

	data.Incidents = make([]incidentItemModel, 0, len(incidents))
	for _, inc := range incidents {
		data.Incidents = append(data.Incidents, incidentItemModel{
			ID:           types.Int64Value(inc.ID),
			MonitorID:    types.StringValue(inc.MonitorID),
			State:        types.StringValue(inc.State),
			OpenedAt:     types.StringValue(inc.OpenedAt),
			ResolvedAt:   types.StringPointerValue(inc.ResolvedAt),
			FailureCount: types.Int64Value(inc.FailureCount),
			ErrorClass:   types.StringPointerValue(inc.ErrorClass),
			LastError:    types.StringPointerValue(inc.LastError),
			Title:        types.StringPointerValue(inc.Title),
			Severity:     types.StringPointerValue(inc.Severity),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

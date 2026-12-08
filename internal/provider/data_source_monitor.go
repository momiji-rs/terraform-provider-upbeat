package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var _ datasource.DataSource = &MonitorDataSource{}

// MonitorDataSource reads an existing `upbeat_monitor` by ID.
type MonitorDataSource struct {
	client *client.Client
}

// NewMonitorDataSource returns a new MonitorDataSource instance.
func NewMonitorDataSource() datasource.DataSource {
	return &MonitorDataSource{}
}

func (d *MonitorDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (d *MonitorDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches an existing monitor configuration from `upbeat` by ID.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Monitor identifier to fetch.",
				Required:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Human-readable monitor name.",
				Computed:            true,
			},
			"group": schema.StringAttribute{
				MarkdownDescription: "Optional logical group name.",
				Computed:            true,
			},
			"tags": schema.SetAttribute{
				MarkdownDescription: "Tags attached to the monitor.",
				ElementType:         types.StringType,
				Computed:            true,
			},
			"target_type": schema.StringAttribute{
				MarkdownDescription: "Probe type (`http`, `tcp`, or `push`).",
				Computed:            true,
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Target HTTP(S) URL.",
				Computed:            true,
			},
			"method": schema.StringAttribute{
				MarkdownDescription: "HTTP method.",
				Computed:            true,
			},
			"headers": schema.MapAttribute{
				MarkdownDescription: "Custom HTTP request headers.",
				ElementType:         types.StringType,
				Computed:            true,
			},
			"body": schema.StringAttribute{
				MarkdownDescription: "HTTP request body.",
				Computed:            true,
			},
			"expected_status_min": schema.Int64Attribute{
				MarkdownDescription: "Minimum expected HTTP status code.",
				Computed:            true,
			},
			"expected_status_max": schema.Int64Attribute{
				MarkdownDescription: "Maximum expected HTTP status code.",
				Computed:            true,
			},
			"follow_redirects": schema.BoolAttribute{
				MarkdownDescription: "Whether HTTP redirects are followed.",
				Computed:            true,
			},
			"body_contains": schema.StringAttribute{
				MarkdownDescription: "Required response body substring.",
				Computed:            true,
			},
			"body_not_contains": schema.StringAttribute{
				MarkdownDescription: "Forbidden response body substring.",
				Computed:            true,
			},
			"tls_warn_days": schema.Int64Attribute{
				MarkdownDescription: "TLS certificate expiry warning threshold in days.",
				Computed:            true,
			},
			"host": schema.StringAttribute{
				MarkdownDescription: "TCP target hostname or IP.",
				Computed:            true,
			},
			"port": schema.Int64Attribute{
				MarkdownDescription: "TCP target port.",
				Computed:            true,
			},
			"push_token": schema.StringAttribute{
				MarkdownDescription: "Push heartbeat token.",
				Computed:            true,
				Sensitive:           true,
			},
			"grace_secs": schema.Int64Attribute{
				MarkdownDescription: "Push heartbeat overdue grace period in seconds.",
				Computed:            true,
			},
			"interval_secs": schema.Int64Attribute{
				MarkdownDescription: "Normal probe interval in seconds.",
				Computed:            true,
			},
			"retry_interval_secs": schema.Int64Attribute{
				MarkdownDescription: "Retry probe interval in seconds.",
				Computed:            true,
			},
			"timeout_ms": schema.Int64Attribute{
				MarkdownDescription: "Probe timeout in milliseconds.",
				Computed:            true,
			},
			"degraded_latency_ms": schema.Int64Attribute{
				MarkdownDescription: "Latency threshold for `degraded` status in ms.",
				Computed:            true,
			},
			"confirm_failures": schema.Int64Attribute{
				MarkdownDescription: "Consecutive failures required before opening an incident.",
				Computed:            true,
			},
			"confirm_recoveries": schema.Int64Attribute{
				MarkdownDescription: "Consecutive healthy probes required to resolve an incident.",
				Computed:            true,
			},
			"paused": schema.BoolAttribute{
				MarkdownDescription: "Whether scheduling is paused.",
				Computed:            true,
			},
		},
	}
}

func (d *MonitorDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *MonitorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data monitorResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	got, err := d.client.GetMonitor(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitor Data Source", err.Error())
		return
	}

	monitorSpecToModel(got, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

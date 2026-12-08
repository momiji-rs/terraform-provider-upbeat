package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var _ provider.Provider = &UpbeatProvider{}

// UpbeatProvider defines the Terraform / OpenTofu provider implementation.
type UpbeatProvider struct {
	version string
}

type upbeatProviderModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	APIToken types.String `tfsdk:"api_token"`
}

// New returns a provider factory function for providerserver.Serve and tests.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &UpbeatProvider{
			version: version,
		}
	}
}

func (p *UpbeatProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "upbeat"
	resp.Version = p.version
}

func (p *UpbeatProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Interact with an `upbeat` uptime monitoring daemon via its REST API v1.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Base URL of the upbeat HTTP API (e.g. `http://127.0.0.1:8080`). Can also be set via `UPBEAT_ENDPOINT`.",
				Optional:            true,
			},
			"api_token": schema.StringAttribute{
				MarkdownDescription: "Bearer API token with `admin` (for writes) or `read_only` (for data sources) scope. Can also be set via `UPBEAT_API_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *UpbeatProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config upbeatProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Unknown upbeat API Endpoint",
			"The provider cannot create the upbeat API client because `endpoint` is unknown. Set it explicitly or via UPBEAT_ENDPOINT.",
		)
	}
	if config.APIToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_token"),
			"Unknown upbeat API Token",
			"The provider cannot create the upbeat API client because `api_token` is unknown. Set it explicitly or via UPBEAT_API_TOKEN.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	endpoint := os.Getenv("UPBEAT_ENDPOINT")
	if !config.Endpoint.IsNull() && config.Endpoint.ValueString() != "" {
		endpoint = config.Endpoint.ValueString()
	}
	apiToken := os.Getenv("UPBEAT_API_TOKEN")
	if !config.APIToken.IsNull() {
		apiToken = config.APIToken.ValueString()
	}

	if endpoint == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Missing upbeat API Endpoint",
			"The provider requires an `endpoint` URL. Set `endpoint` in the provider block or `UPBEAT_ENDPOINT` in the environment.",
		)
		return
	}

	c, err := client.New(endpoint, apiToken)
	if err != nil {
		resp.Diagnostics.AddError("Unable to Create upbeat API Client", err.Error())
		return
	}

	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *UpbeatProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewMonitorResource,
		NewNotificationChannelResource,
		NewMaintenanceResource,
	}
}

func (p *UpbeatProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewMonitorDataSource,
		NewIncidentsDataSource,
		NewMaintenancesDataSource,
	}
}

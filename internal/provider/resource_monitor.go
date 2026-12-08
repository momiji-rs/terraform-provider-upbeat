package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var (
	_ resource.Resource                   = &MonitorResource{}
	_ resource.ResourceWithImportState    = &MonitorResource{}
	_ resource.ResourceWithValidateConfig = &MonitorResource{}
)

// MonitorResource manages an `upbeat_monitor` resource.
type MonitorResource struct {
	client *client.Client
}

// NewMonitorResource returns a new MonitorResource instance.
func NewMonitorResource() resource.Resource {
	return &MonitorResource{}
}

type monitorResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Group             types.String `tfsdk:"group"`
	Tags              types.Set    `tfsdk:"tags"`
	TargetType        types.String `tfsdk:"target_type"`
	URL               types.String `tfsdk:"url"`
	Method            types.String `tfsdk:"method"`
	Headers           types.Map    `tfsdk:"headers"`
	Body              types.String `tfsdk:"body"`
	ExpectedStatusMin types.Int64  `tfsdk:"expected_status_min"`
	ExpectedStatusMax types.Int64  `tfsdk:"expected_status_max"`
	FollowRedirects   types.Bool   `tfsdk:"follow_redirects"`
	BodyContains      types.String `tfsdk:"body_contains"`
	BodyNotContains   types.String `tfsdk:"body_not_contains"`
	TLSWarnDays       types.Int64  `tfsdk:"tls_warn_days"`
	Host              types.String `tfsdk:"host"`
	Port              types.Int64  `tfsdk:"port"`
	PushToken         types.String `tfsdk:"push_token"`
	GraceSecs         types.Int64  `tfsdk:"grace_secs"`
	IntervalSecs      types.Int64  `tfsdk:"interval_secs"`
	RetryIntervalSecs types.Int64  `tfsdk:"retry_interval_secs"`
	TimeoutMs         types.Int64  `tfsdk:"timeout_ms"`
	DegradedLatencyMs types.Int64  `tfsdk:"degraded_latency_ms"`
	ConfirmFailures   types.Int64  `tfsdk:"confirm_failures"`
	ConfirmRecoveries types.Int64  `tfsdk:"confirm_recoveries"`
	Paused            types.Bool   `tfsdk:"paused"`
}

func (r *MonitorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (r *MonitorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an HTTP(S) or TCP uptime monitor in `upbeat`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Stable unique identifier for the monitor.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Human-readable monitor display name. Defaults to `id` if omitted.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"group": schema.StringAttribute{
				MarkdownDescription: "Optional logical group name.",
				Optional:            true,
			},
			"tags": schema.SetAttribute{
				MarkdownDescription: "Set of tags attached to the monitor.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{})),
			},
			"target_type": schema.StringAttribute{
				MarkdownDescription: "Probe type: `http`, `tcp`, or `push`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("http", "tcp", "push")},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Target HTTP(S) URL (required when `target_type = \"http\"`).",
				Optional:            true,
			},
			"method": schema.StringAttribute{
				MarkdownDescription: "HTTP method (`GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `PATCH`).",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("GET"),
				Validators:          []validator.String{stringvalidator.OneOf("GET", "HEAD", "POST", "PUT", "DELETE", "PATCH")},
			},
			"headers": schema.MapAttribute{
				MarkdownDescription: "Custom HTTP request headers.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})),
			},
			"body": schema.StringAttribute{
				MarkdownDescription: "Optional HTTP request body.",
				Optional:            true,
			},
			"expected_status_min": schema.Int64Attribute{
				MarkdownDescription: "Minimum acceptable HTTP status code (inclusive).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(200),
				Validators:          []validator.Int64{int64validator.Between(100, 599)},
			},
			"expected_status_max": schema.Int64Attribute{
				MarkdownDescription: "Maximum acceptable HTTP status code (inclusive).",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(299),
				Validators:          []validator.Int64{int64validator.Between(100, 599)},
			},
			"follow_redirects": schema.BoolAttribute{
				MarkdownDescription: "Whether HTTP probes follow 3xx redirects.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"body_contains": schema.StringAttribute{
				MarkdownDescription: "Substring that must appear in the HTTP response body.",
				Optional:            true,
			},
			"body_not_contains": schema.StringAttribute{
				MarkdownDescription: "Substring that must NOT appear in the HTTP response body.",
				Optional:            true,
			},
			"tls_warn_days": schema.Int64Attribute{
				MarkdownDescription: "Emit `cert_expiring` events when remaining TLS certificate days <= this threshold.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"host": schema.StringAttribute{
				MarkdownDescription: "TCP target hostname or IP (required when `target_type = \"tcp\"`).",
				Optional:            true,
			},
			"port": schema.Int64Attribute{
				MarkdownDescription: "TCP target port (required when `target_type = \"tcp\"`).",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.Between(1, 65535)},
			},
			"push_token": schema.StringAttribute{
				MarkdownDescription: "Secret push token identifying a passive heartbeat monitor (required when `target_type = \"push\"`).",
				Optional:            true,
				Sensitive:           true,
			},
			"grace_secs": schema.Int64Attribute{
				MarkdownDescription: "Extra grace seconds beyond `interval_secs` before marking a `push` monitor overdue.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(60),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"interval_secs": schema.Int64Attribute{
				MarkdownDescription: "Normal probe interval in seconds.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(30),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"retry_interval_secs": schema.Int64Attribute{
				MarkdownDescription: "Optional shorter probe interval in seconds while confirming consecutive failures.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"timeout_ms": schema.Int64Attribute{
				MarkdownDescription: "Probe timeout in milliseconds.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(5000),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"degraded_latency_ms": schema.Int64Attribute{
				MarkdownDescription: "Latency threshold in ms above which passing probes are marked `degraded`.",
				Optional:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"confirm_failures": schema.Int64Attribute{
				MarkdownDescription: "Consecutive failures required before opening an incident.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(2),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"confirm_recoveries": schema.Int64Attribute{
				MarkdownDescription: "Consecutive healthy checks required to resolve an active incident.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(1),
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"paused": schema.BoolAttribute{
				MarkdownDescription: "Pause scheduling for this monitor.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

func (r *MonitorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *MonitorResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data monitorResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.TargetType.IsUnknown() {
		return
	}

	switch data.TargetType.ValueString() {
	case "http":
		if data.URL.IsNull() || (!data.URL.IsUnknown() && data.URL.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("url"),
				"Missing HTTP URL",
				"`url` is required when `target_type = \"http\"`.",
			)
		}
		if !data.Host.IsNull() && !data.Host.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("host"),
				"Conflicting TCP Attribute",
				"`host` cannot be set when `target_type = \"http\"`.",
			)
		}
		if !data.Port.IsNull() && !data.Port.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("port"),
				"Conflicting TCP Attribute",
				"`port` cannot be set when `target_type = \"http\"`.",
			)
		}
		if !data.PushToken.IsNull() && !data.PushToken.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("push_token"),
				"Conflicting Push Attribute",
				"`push_token` cannot be set when `target_type = \"http\"`.",
			)
		}
		if !data.ExpectedStatusMin.IsNull() && !data.ExpectedStatusMin.IsUnknown() &&
			!data.ExpectedStatusMax.IsNull() && !data.ExpectedStatusMax.IsUnknown() &&
			data.ExpectedStatusMin.ValueInt64() > data.ExpectedStatusMax.ValueInt64() {
			resp.Diagnostics.AddAttributeError(
				path.Root("expected_status_min"),
				"Invalid Status Range",
				"`expected_status_min` cannot exceed `expected_status_max`.",
			)
		}
	case "tcp":
		if data.Host.IsNull() || (!data.Host.IsUnknown() && data.Host.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("host"),
				"Missing TCP Host",
				"`host` is required when `target_type = \"tcp\"`.",
			)
		}
		if data.Port.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("port"),
				"Missing TCP Port",
				"`port` is required when `target_type = \"tcp\"`.",
			)
		}
		if !data.URL.IsNull() && !data.URL.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("url"),
				"Conflicting HTTP Attribute",
				"`url` cannot be set when `target_type = \"tcp\"`.",
			)
		}
		if !data.PushToken.IsNull() && !data.PushToken.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("push_token"),
				"Conflicting Push Attribute",
				"`push_token` cannot be set when `target_type = \"tcp\"`.",
			)
		}
	case "push":
		if data.PushToken.IsNull() || (!data.PushToken.IsUnknown() && data.PushToken.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("push_token"),
				"Missing Push Token",
				"`push_token` is required when `target_type = \"push\"`.",
			)
		}
		if !data.URL.IsNull() && !data.URL.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("url"),
				"Conflicting HTTP Attribute",
				"`url` cannot be set when `target_type = \"push\"`.",
			)
		}
		if !data.Host.IsNull() && !data.Host.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("host"),
				"Conflicting TCP Attribute",
				"`host` cannot be set when `target_type = \"push\"`.",
			)
		}
		if !data.Port.IsNull() && !data.Port.IsUnknown() {
			resp.Diagnostics.AddAttributeError(
				path.Root("port"),
				"Conflicting TCP Attribute",
				"`port` cannot be set when `target_type = \"push\"`.",
			)
		}
	}
}

func (r *MonitorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan monitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	spec := monitorModelToSpec(ctx, &plan)
	created, err := r.client.CreateMonitor(ctx, spec)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Monitor", err.Error())
		return
	}

	monitorSpecToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MonitorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	got, err := r.client.GetMonitor(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitor", err.Error())
		return
	}

	monitorSpecToModel(got, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *MonitorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan monitorResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	spec := monitorModelToSpec(ctx, &plan)
	updated, err := r.client.UpdateMonitor(ctx, spec)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Monitor", err.Error())
		return
	}

	monitorSpecToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *MonitorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state monitorResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteMonitor(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Monitor", err.Error())
	}
}

func (r *MonitorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func monitorModelToSpec(ctx context.Context, m *monitorResourceModel) client.MonitorSpec {
	tags := []string{}
	if !m.Tags.IsNull() && !m.Tags.IsUnknown() {
		_ = m.Tags.ElementsAs(ctx, &tags, false)
		sort.Strings(tags)
	}

	name := m.ID.ValueString()
	if !m.Name.IsNull() && !m.Name.IsUnknown() && m.Name.ValueString() != "" {
		name = m.Name.ValueString()
	}

	var target client.MonitorTarget
	switch m.TargetType.ValueString() {
	case "http":
		headers := map[string]string{}
		if !m.Headers.IsNull() && !m.Headers.IsUnknown() {
			_ = m.Headers.ElementsAs(ctx, &headers, false)
		}
		target = client.MonitorTarget{
			Type:              "http",
			URL:               m.URL.ValueString(),
			Method:            m.Method.ValueString(),
			Headers:           headers,
			Body:              stringPtrOrNil(m.Body),
			ExpectedStatusMin: int64PtrOrNil(m.ExpectedStatusMin),
			ExpectedStatusMax: int64PtrOrNil(m.ExpectedStatusMax),
			FollowRedirects:   boolPtrOrNil(m.FollowRedirects),
			BodyContains:      stringPtrOrNil(m.BodyContains),
			BodyNotContains:   stringPtrOrNil(m.BodyNotContains),
			TLSWarnDays:       int64PtrOrNil(m.TLSWarnDays),
		}
	case "tcp":
		target = client.MonitorTarget{
			Type: "tcp",
			Host: m.Host.ValueString(),
			Port: int64PtrOrNil(m.Port),
		}
	case "push":
		target = client.MonitorTarget{
			Type:      "push",
			Token:     m.PushToken.ValueString(),
			GraceSecs: int64PtrOrNil(m.GraceSecs),
		}
	}

	return client.MonitorSpec{
		ID:                m.ID.ValueString(),
		Name:              name,
		Group:             stringPtrOrNil(m.Group),
		Tags:              tags,
		Target:            target,
		IntervalSecs:      m.IntervalSecs.ValueInt64(),
		RetryIntervalSecs: int64PtrOrNil(m.RetryIntervalSecs),
		TimeoutMs:         m.TimeoutMs.ValueInt64(),
		DegradedLatencyMs: int64PtrOrNil(m.DegradedLatencyMs),
		ConfirmFailures:   m.ConfirmFailures.ValueInt64(),
		ConfirmRecoveries: m.ConfirmRecoveries.ValueInt64(),
		Paused:            m.Paused.ValueBool(),
	}
}

func monitorSpecToModel(spec *client.MonitorSpec, m *monitorResourceModel) {
	m.ID = types.StringValue(spec.ID)
	m.Name = types.StringValue(spec.Name)
	m.Group = types.StringPointerValue(spec.Group)

	tagVals := make([]attr.Value, 0, len(spec.Tags))
	for _, t := range spec.Tags {
		tagVals = append(tagVals, types.StringValue(t))
	}
	m.Tags = types.SetValueMust(types.StringType, tagVals)

	m.TargetType = types.StringValue(spec.Target.Type)
	switch spec.Target.Type {
	case "http":
		m.URL = types.StringValue(spec.Target.URL)
		method := spec.Target.Method
		if method == "" {
			method = "GET"
		}
		m.Method = types.StringValue(method)

		hdrVals := make(map[string]attr.Value, len(spec.Target.Headers))
		for k, v := range spec.Target.Headers {
			hdrVals[k] = types.StringValue(v)
		}
		m.Headers = types.MapValueMust(types.StringType, hdrVals)
		m.Body = types.StringPointerValue(spec.Target.Body)
		if spec.Target.ExpectedStatusMin != nil {
			m.ExpectedStatusMin = types.Int64Value(*spec.Target.ExpectedStatusMin)
		} else {
			m.ExpectedStatusMin = types.Int64Value(200)
		}
		if spec.Target.ExpectedStatusMax != nil {
			m.ExpectedStatusMax = types.Int64Value(*spec.Target.ExpectedStatusMax)
		} else {
			m.ExpectedStatusMax = types.Int64Value(299)
		}
		if spec.Target.FollowRedirects != nil {
			m.FollowRedirects = types.BoolValue(*spec.Target.FollowRedirects)
		} else {
			m.FollowRedirects = types.BoolValue(true)
		}
		m.BodyContains = types.StringPointerValue(spec.Target.BodyContains)
		m.BodyNotContains = types.StringPointerValue(spec.Target.BodyNotContains)
		m.TLSWarnDays = types.Int64PointerValue(spec.Target.TLSWarnDays)
		m.Host = types.StringNull()
		m.Port = types.Int64Null()
		m.PushToken = types.StringNull()
		m.GraceSecs = types.Int64Value(60)
	case "tcp":
		m.Host = types.StringValue(spec.Target.Host)
		m.Port = types.Int64PointerValue(spec.Target.Port)
		m.URL = types.StringNull()
		m.PushToken = types.StringNull()
		m.GraceSecs = types.Int64Value(60)
		// Preserve schema defaults so TCP configs never trigger spurious plan diffs.
		m.Method = types.StringValue("GET")
		m.Headers = types.MapValueMust(types.StringType, map[string]attr.Value{})
		m.Body = types.StringNull()
		m.ExpectedStatusMin = types.Int64Value(200)
		m.ExpectedStatusMax = types.Int64Value(299)
		m.FollowRedirects = types.BoolValue(true)
		m.BodyContains = types.StringNull()
		m.BodyNotContains = types.StringNull()
		m.TLSWarnDays = types.Int64Null()
	case "push":
		m.PushToken = types.StringValue(spec.Target.Token)
		if spec.Target.GraceSecs != nil {
			m.GraceSecs = types.Int64Value(*spec.Target.GraceSecs)
		} else {
			m.GraceSecs = types.Int64Value(60)
		}
		m.URL = types.StringNull()
		m.Host = types.StringNull()
		m.Port = types.Int64Null()
		m.Method = types.StringValue("GET")
		m.Headers = types.MapValueMust(types.StringType, map[string]attr.Value{})
		m.Body = types.StringNull()
		m.ExpectedStatusMin = types.Int64Value(200)
		m.ExpectedStatusMax = types.Int64Value(299)
		m.FollowRedirects = types.BoolValue(true)
		m.BodyContains = types.StringNull()
		m.BodyNotContains = types.StringNull()
		m.TLSWarnDays = types.Int64Null()
	}

	m.IntervalSecs = types.Int64Value(spec.IntervalSecs)
	m.RetryIntervalSecs = types.Int64PointerValue(spec.RetryIntervalSecs)
	m.TimeoutMs = types.Int64Value(spec.TimeoutMs)
	m.DegradedLatencyMs = types.Int64PointerValue(spec.DegradedLatencyMs)
	m.ConfirmFailures = types.Int64Value(spec.ConfirmFailures)
	m.ConfirmRecoveries = types.Int64Value(spec.ConfirmRecoveries)
	m.Paused = types.BoolValue(spec.Paused)
}

func stringPtrOrNil(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

func int64PtrOrNil(v types.Int64) *int64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	n := v.ValueInt64()
	return &n
}

func boolPtrOrNil(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

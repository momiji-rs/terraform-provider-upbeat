package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

var (
	_ resource.Resource                   = &NotificationChannelResource{}
	_ resource.ResourceWithImportState    = &NotificationChannelResource{}
	_ resource.ResourceWithValidateConfig = &NotificationChannelResource{}
)

// NotificationChannelResource manages an `upbeat_notification_channel` resource.
type NotificationChannelResource struct {
	client *client.Client
}

// NewNotificationChannelResource returns a new NotificationChannelResource instance.
func NewNotificationChannelResource() resource.Resource {
	return &NotificationChannelResource{}
}

type notificationChannelResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Enabled     types.Bool   `tfsdk:"enabled"`
	Events      types.Set    `tfsdk:"events"`
	ChannelType types.String `tfsdk:"channel_type"`
	URL         types.String `tfsdk:"url"`
	Secret      types.String `tfsdk:"secret"`
	Headers     types.Map    `tfsdk:"headers"`
	BotToken    types.String `tfsdk:"bot_token"`
	ChatID      types.String `tfsdk:"chat_id"`
	WebhookURL  types.String `tfsdk:"webhook_url"`
}

var defaultChannelEvents = []attr.Value{
	types.StringValue("cert_expiring"),
	types.StringValue("connectivity_guard_tripped"),
	types.StringValue("incident_opened"),
	types.StringValue("incident_resolved"),
}

func (r *NotificationChannelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_channel"
}

func (r *NotificationChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an outbound notification channel (`webhook`, `telegram`, `discord`, or `slack`) in `upbeat`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Stable unique identifier for the notification channel.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Human-readable channel name. Defaults to `id` if omitted.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether notifications are actively dispatched to this channel.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"events": schema.SetAttribute{
				MarkdownDescription: "Event kinds subscribed by this channel.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             setdefault.StaticValue(types.SetValueMust(types.StringType, defaultChannelEvents)),
			},
			"channel_type": schema.StringAttribute{
				MarkdownDescription: "Channel transport type: `webhook`, `telegram`, `discord`, or `slack`.",
				Required:            true,
				Validators:          []validator.String{stringvalidator.OneOf("webhook", "telegram", "discord", "slack")},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "Destination HTTP(S) URL (required when `channel_type = \"webhook\"`).",
				Optional:            true,
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "Optional HMAC-SHA256 signing secret for `webhook` channels.",
				Optional:            true,
				Sensitive:           true,
			},
			"headers": schema.MapAttribute{
				MarkdownDescription: "Custom HTTP headers for `webhook` channels.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             mapdefault.StaticValue(types.MapValueMust(types.StringType, map[string]attr.Value{})),
			},
			"bot_token": schema.StringAttribute{
				MarkdownDescription: "Telegram bot token (required when `channel_type = \"telegram\"`).",
				Optional:            true,
				Sensitive:           true,
			},
			"chat_id": schema.StringAttribute{
				MarkdownDescription: "Telegram chat or channel ID (required when `channel_type = \"telegram\"`).",
				Optional:            true,
			},
			"webhook_url": schema.StringAttribute{
				MarkdownDescription: "Incoming webhook URL (required when `channel_type` is `discord` or `slack`).",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (r *NotificationChannelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *NotificationChannelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data notificationChannelResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.ChannelType.IsUnknown() {
		return
	}

	switch data.ChannelType.ValueString() {
	case "webhook":
		if data.URL.IsNull() || (!data.URL.IsUnknown() && data.URL.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("url"),
				"Missing Webhook URL",
				"`url` is required when `channel_type = \"webhook\"`.",
			)
		}
	case "telegram":
		if data.BotToken.IsNull() || (!data.BotToken.IsUnknown() && data.BotToken.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("bot_token"),
				"Missing Telegram Bot Token",
				"`bot_token` is required when `channel_type = \"telegram\"`.",
			)
		}
		if data.ChatID.IsNull() || (!data.ChatID.IsUnknown() && data.ChatID.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("chat_id"),
				"Missing Telegram Chat ID",
				"`chat_id` is required when `channel_type = \"telegram\"`.",
			)
		}
	case "discord", "slack":
		if data.WebhookURL.IsNull() || (!data.WebhookURL.IsUnknown() && data.WebhookURL.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("webhook_url"),
				"Missing Incoming Webhook URL",
				"`webhook_url` is required when `channel_type` is `discord` or `slack`.",
			)
		}
	}
}

func (r *NotificationChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ch := channelModelToAPI(ctx, &plan)
	created, err := r.client.CreateNotificationChannel(ctx, ch)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Notification Channel", err.Error())
		return
	}

	channelAPIToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NotificationChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	got, err := r.client.GetNotificationChannel(ctx, state.ID.ValueString())
	if errors.Is(err, client.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Notification Channel", err.Error())
		return
	}

	channelAPIToModel(got, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *NotificationChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan notificationChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ch := channelModelToAPI(ctx, &plan)
	updated, err := r.client.UpdateNotificationChannel(ctx, ch)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Notification Channel", err.Error())
		return
	}

	channelAPIToModel(updated, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NotificationChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteNotificationChannel(ctx, state.ID.ValueString())
	if err != nil && !errors.Is(err, client.ErrNotFound) {
		resp.Diagnostics.AddError("Error Deleting Notification Channel", err.Error())
	}
}

func (r *NotificationChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func channelModelToAPI(ctx context.Context, m *notificationChannelResourceModel) client.NotificationChannel {
	events := []string{}
	if !m.Events.IsNull() && !m.Events.IsUnknown() {
		_ = m.Events.ElementsAs(ctx, &events, false)
		sort.Strings(events)
	}

	name := m.ID.ValueString()
	if !m.Name.IsNull() && !m.Name.IsUnknown() && m.Name.ValueString() != "" {
		name = m.Name.ValueString()
	}

	var cfg client.NotificationChannelConfig
	switch m.ChannelType.ValueString() {
	case "webhook":
		headers := map[string]string{}
		if !m.Headers.IsNull() && !m.Headers.IsUnknown() {
			_ = m.Headers.ElementsAs(ctx, &headers, false)
		}
		cfg = client.NotificationChannelConfig{
			Type:    "webhook",
			URL:     m.URL.ValueString(),
			Secret:  stringPtrOrNil(m.Secret),
			Headers: headers,
		}
	case "telegram":
		cfg = client.NotificationChannelConfig{
			Type:     "telegram",
			BotToken: m.BotToken.ValueString(),
			ChatID:   m.ChatID.ValueString(),
		}
	case "discord", "slack":
		cfg = client.NotificationChannelConfig{
			Type:       m.ChannelType.ValueString(),
			WebhookURL: m.WebhookURL.ValueString(),
		}
	}

	return client.NotificationChannel{
		ID:      m.ID.ValueString(),
		Name:    name,
		Enabled: m.Enabled.ValueBool(),
		Events:  events,
		Config:  cfg,
	}
}

func channelAPIToModel(ch *client.NotificationChannel, m *notificationChannelResourceModel) {
	m.ID = types.StringValue(ch.ID)
	m.Name = types.StringValue(ch.Name)
	m.Enabled = types.BoolValue(ch.Enabled)

	evVals := make([]attr.Value, 0, len(ch.Events))
	for _, e := range ch.Events {
		evVals = append(evVals, types.StringValue(e))
	}
	m.Events = types.SetValueMust(types.StringType, evVals)
	m.ChannelType = types.StringValue(ch.Config.Type)

	// Reset transport attributes cleanly before populating active type.
	m.URL = types.StringNull()
	m.Secret = types.StringNull()
	m.Headers = types.MapValueMust(types.StringType, map[string]attr.Value{})
	m.BotToken = types.StringNull()
	m.ChatID = types.StringNull()
	m.WebhookURL = types.StringNull()

	switch ch.Config.Type {
	case "webhook":
		m.URL = types.StringValue(ch.Config.URL)
		m.Secret = types.StringPointerValue(ch.Config.Secret)
		hdrVals := make(map[string]attr.Value, len(ch.Config.Headers))
		for k, v := range ch.Config.Headers {
			hdrVals[k] = types.StringValue(v)
		}
		m.Headers = types.MapValueMust(types.StringType, hdrVals)
	case "telegram":
		m.BotToken = types.StringValue(ch.Config.BotToken)
		m.ChatID = types.StringValue(ch.Config.ChatID)
	case "discord", "slack":
		m.WebhookURL = types.StringValue(ch.Config.WebhookURL)
	}
}

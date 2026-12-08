package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotFound is returned when the upbeat API responds with HTTP 404.
var ErrNotFound = errors.New("resource not found")

// APIError represents a non-2xx HTTP response returned by upbeat.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("upbeat API returned HTTP %d: %s", e.StatusCode, e.Message)
}

// MonitorTarget mirrors upbeat's tagged MonitorTarget enum.
type MonitorTarget struct {
	Type              string            `json:"type"`
	URL               string            `json:"url,omitempty"`
	Method            string            `json:"method,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	Body              *string           `json:"body,omitempty"`
	ExpectedStatusMin *int64            `json:"expected_status_min,omitempty"`
	ExpectedStatusMax *int64            `json:"expected_status_max,omitempty"`
	FollowRedirects   *bool             `json:"follow_redirects,omitempty"`
	BodyContains      *string           `json:"body_contains,omitempty"`
	BodyNotContains   *string           `json:"body_not_contains,omitempty"`
	TLSWarnDays       *int64            `json:"tls_warn_days,omitempty"`
	Host              string            `json:"host,omitempty"`
	Port              *int64            `json:"port,omitempty"`
	Token             string            `json:"token,omitempty"`
	GraceSecs         *int64            `json:"grace_secs,omitempty"`
}

// MonitorSpec mirrors upbeat's MonitorSpec payload.
type MonitorSpec struct {
	ID                 string        `json:"id"`
	Name               string        `json:"name"`
	Group              *string       `json:"group,omitempty"`
	Tags               []string      `json:"tags"`
	Target             MonitorTarget `json:"target"`
	IntervalSecs       int64         `json:"interval_secs"`
	RetryIntervalSecs  *int64        `json:"retry_interval_secs,omitempty"`
	TimeoutMs          int64         `json:"timeout_ms"`
	DegradedLatencyMs  *int64        `json:"degraded_latency_ms,omitempty"`
	ConfirmFailures    int64         `json:"confirm_failures"`
	ConfirmRecoveries  int64         `json:"confirm_recoveries"`
	Paused             bool          `json:"paused"`
}

// NotificationChannelConfig mirrors upbeat's tagged NotificationChannelKind enum.
type NotificationChannelConfig struct {
	Type       string            `json:"type"`
	URL        string            `json:"url,omitempty"`
	Secret     *string           `json:"secret,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	BotToken   string            `json:"bot_token,omitempty"`
	ChatID     string            `json:"chat_id,omitempty"`
	WebhookURL string            `json:"webhook_url,omitempty"`
}

// NotificationChannel mirrors upbeat's NotificationChannel payload.
type NotificationChannel struct {
	ID      string                    `json:"id"`
	Name    string                    `json:"name"`
	Enabled bool                      `json:"enabled"`
	Events  []string                  `json:"events"`
	Config  NotificationChannelConfig `json:"config"`
}

// Incident mirrors upbeat's Incident payload.
type Incident struct {
	ID           int64   `json:"id"`
	MonitorID    string  `json:"monitor_id"`
	State        string  `json:"state"`
	OpenedAt     string  `json:"opened_at"`
	ResolvedAt   *string `json:"resolved_at,omitempty"`
	FailureCount int64   `json:"failure_count"`
	ErrorClass   *string `json:"error_class,omitempty"`
	LastError    *string `json:"last_error,omitempty"`
	Title        *string `json:"title,omitempty"`
	Severity     *string `json:"severity,omitempty"`
}

// MaintenanceWindow mirrors upbeat's MaintenanceWindow payload.
type MaintenanceWindow struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Status           string   `json:"status"`
	AffectedMonitors []string `json:"affected_monitors"`
	ScheduledStart   string   `json:"scheduled_start"`
	ScheduledEnd     string   `json:"scheduled_end"`
	CreatedAt        string   `json:"created_at,omitempty"`
	UpdatedAt        string   `json:"updated_at,omitempty"`
}

// Client communicates with an upbeat v0.5.0 REST API server.
type Client struct {
	baseURL    string
	apiToken   string
	httpClient *http.Client
}

// New constructs a Client targeting endpoint with an optional bearer apiToken.
func New(endpoint, apiToken string) (*Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if trimmed == "" {
		return nil, errors.New("endpoint cannot be empty")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid endpoint URL %q", endpoint)
	}
	return &Client{
		baseURL:  trimmed,
		apiToken: strings.TrimSpace(apiToken),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}, nil
}

// CreateMonitor creates a monitor via POST /api/v1/monitors.
func (c *Client) CreateMonitor(ctx context.Context, spec MonitorSpec) (*MonitorSpec, error) {
	if spec.Tags == nil {
		spec.Tags = []string{}
	}
	var out MonitorSpec
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/monitors", spec, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMonitor fetches a monitor via GET /api/v1/monitors/{id}.
func (c *Client) GetMonitor(ctx context.Context, id string) (*MonitorSpec, error) {
	var out MonitorSpec
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/monitors/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateMonitor updates a monitor via PUT /api/v1/monitors/{id}.
func (c *Client) UpdateMonitor(ctx context.Context, spec MonitorSpec) (*MonitorSpec, error) {
	if spec.Tags == nil {
		spec.Tags = []string{}
	}
	var out MonitorSpec
	if err := c.doJSON(ctx, http.MethodPut, "/api/v1/monitors/"+url.PathEscape(spec.ID), spec, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMonitor deletes a monitor via DELETE /api/v1/monitors/{id}.
func (c *Client) DeleteMonitor(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/monitors/"+url.PathEscape(id), nil, nil)
}

// CreateNotificationChannel creates a channel via POST /api/v1/notification-channels.
func (c *Client) CreateNotificationChannel(ctx context.Context, ch NotificationChannel) (*NotificationChannel, error) {
	if ch.Events == nil {
		ch.Events = []string{}
	}
	var out NotificationChannel
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/notification-channels", ch, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetNotificationChannel fetches a channel via GET /api/v1/notification-channels/{id}.
func (c *Client) GetNotificationChannel(ctx context.Context, id string) (*NotificationChannel, error) {
	var out NotificationChannel
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/notification-channels/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateNotificationChannel updates a channel via PUT /api/v1/notification-channels/{id}.
func (c *Client) UpdateNotificationChannel(ctx context.Context, ch NotificationChannel) (*NotificationChannel, error) {
	if ch.Events == nil {
		ch.Events = []string{}
	}
	var out NotificationChannel
	if err := c.doJSON(ctx, http.MethodPut, "/api/v1/notification-channels/"+url.PathEscape(ch.ID), ch, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteNotificationChannel deletes a channel via DELETE /api/v1/notification-channels/{id}.
func (c *Client) DeleteNotificationChannel(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/notification-channels/"+url.PathEscape(id), nil, nil)
}

// ListIncidents lists incidents via GET /api/v1/incidents.
func (c *Client) ListIncidents(ctx context.Context, includeResolved bool) ([]Incident, error) {
	path := fmt.Sprintf("/api/v1/incidents?all=%t", includeResolved)
	var out []Incident
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateMaintenance creates a maintenance window via POST /api/v1/maintenances.
func (c *Client) CreateMaintenance(ctx context.Context, m MaintenanceWindow) (*MaintenanceWindow, error) {
	if m.AffectedMonitors == nil {
		m.AffectedMonitors = []string{}
	}
	var out MaintenanceWindow
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/maintenances", m, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListMaintenances lists all maintenance windows via GET /api/v1/maintenances.
func (c *Client) ListMaintenances(ctx context.Context) ([]MaintenanceWindow, error) {
	var out []MaintenanceWindow
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/maintenances", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMaintenance fetches a maintenance window by ID via ListMaintenances.
func (c *Client) GetMaintenance(ctx context.Context, id string) (*MaintenanceWindow, error) {
	list, err := c.ListMaintenances(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, ErrNotFound
}

// UpdateMaintenance updates a maintenance window via PUT /api/v1/maintenances/{id}.
func (c *Client) UpdateMaintenance(ctx context.Context, m MaintenanceWindow) (*MaintenanceWindow, error) {
	if m.AffectedMonitors == nil {
		m.AffectedMonitors = []string{}
	}
	var out MaintenanceWindow
	if err := c.doJSON(ctx, http.MethodPut, "/api/v1/maintenances/"+url.PathEscape(m.ID), m, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteMaintenance deletes a maintenance window via DELETE /api/v1/maintenances/{id}.
func (c *Client) DeleteMaintenance(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, "/api/v1/maintenances/"+url.PathEscape(id), nil, nil)
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, respBody any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		raw, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errPayload struct {
			Error string `json:"error"`
		}
		msg := strings.TrimSpace(string(respBytes))
		if json.Unmarshal(respBytes, &errPayload) == nil && errPayload.Error != "" {
			msg = errPayload.Error
		}
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    msg,
		}
	}

	if respBody != nil && len(respBytes) > 0 {
		if err := json.Unmarshal(respBytes, respBody); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func int64Ptr(v int64) *int64   { return &v }
func boolPtr(v bool) *bool      { return &v }
func strPtr(v string) *string   { return &v }

func TestNewClientValidation(t *testing.T) {
	if _, err := New("", "tok"); err == nil {
		t.Fatal("expected error for empty endpoint")
	}
	if _, err := New("not-a-url", "tok"); err == nil {
		t.Fatal("expected error for invalid endpoint URL")
	}
	c, err := New("http://127.0.0.1:8080/", "secret-token")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != "http://127.0.0.1:8080" {
		t.Fatalf("expected trimmed baseURL, got %q", c.baseURL)
	}
}

func TestClientMonitorChannelAndIncidentOperations(t *testing.T) {
	var seenAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/monitors":
			var spec MonitorSpec
			if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
				t.Fatalf("decode monitor: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(spec)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/monitors/web":
			_ = json.NewEncoder(w).Encode(MonitorSpec{
				ID:   "web",
				Name: "Web",
				Tags: []string{"prod"},
				Target: MonitorTarget{
					Type:              "http",
					URL:               "https://example.com",
					Method:            "GET",
					ExpectedStatusMin: int64Ptr(200),
					ExpectedStatusMax: int64Ptr(299),
					FollowRedirects:   boolPtr(true),
				},
				IntervalSecs:      30,
				TimeoutMs:         5000,
				ConfirmFailures:   2,
				ConfirmRecoveries: 1,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/monitors/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"monitor missing not found"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/monitors/web":
			var spec MonitorSpec
			_ = json.NewDecoder(r.Body).Decode(&spec)
			_ = json.NewEncoder(w).Encode(spec)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/monitors/web":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/notification-channels":
			var ch NotificationChannel
			_ = json.NewDecoder(r.Body).Decode(&ch)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(ch)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/notification-channels/wh":
			_ = json.NewEncoder(w).Encode(NotificationChannel{
				ID:      "wh",
				Name:    "Webhook",
				Enabled: true,
				Events:  []string{"incident_opened"},
				Config: NotificationChannelConfig{
					Type:   "webhook",
					URL:    "https://hooks.example.com",
					Secret: strPtr("sec"),
				},
			})
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/notification-channels/wh":
			var ch NotificationChannel
			_ = json.NewDecoder(r.Body).Decode(&ch)
			_ = json.NewEncoder(w).Encode(ch)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/notification-channels/wh":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/incidents":
			if r.URL.Query().Get("all") != "true" {
				t.Fatalf("expected all=true query, got %q", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode([]Incident{{
				ID:           1,
				MonitorID:    "web",
				State:        "open",
				OpenedAt:     "2026-12-07T00:00:00Z",
				FailureCount: 2,
			}})
		default:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad request"}`))
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL, "tok-admin")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	ctx := context.Background()

	// Monitor CRUD
	tcpSpec := MonitorSpec{
		ID:   "db",
		Name: "DB",
		Target: MonitorTarget{
			Type: "tcp",
			Host: "127.0.0.1",
			Port: int64Ptr(5432),
		},
		IntervalSecs:      15,
		TimeoutMs:         2000,
		ConfirmFailures:   2,
		ConfirmRecoveries: 1,
	}
	created, err := c.CreateMonitor(ctx, tcpSpec)
	if err != nil {
		t.Fatalf("CreateMonitor: %v", err)
	}
	if seenAuth != "Bearer tok-admin" {
		t.Fatalf("expected Bearer auth header, got %q", seenAuth)
	}
	if created.Target.Type != "tcp" || created.Target.URL != "" {
		t.Fatalf("unexpected TCP monitor target: %+v", created.Target)
	}

	got, err := c.GetMonitor(ctx, "web")
	if err != nil || got.ID != "web" {
		t.Fatalf("GetMonitor: %v, %+v", err, got)
	}
	if _, err := c.GetMonitor(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	got.Name = "Web Updated"
	updated, err := c.UpdateMonitor(ctx, *got)
	if err != nil || updated.Name != "Web Updated" {
		t.Fatalf("UpdateMonitor: %v, %+v", err, updated)
	}
	if err := c.DeleteMonitor(ctx, "web"); err != nil {
		t.Fatalf("DeleteMonitor: %v", err)
	}

	// Channel CRUD
	ch, err := c.CreateNotificationChannel(ctx, NotificationChannel{
		ID:      "wh",
		Name:    "Webhook",
		Enabled: true,
		Config: NotificationChannelConfig{
			Type:   "webhook",
			URL:    "https://hooks.example.com",
			Secret: strPtr("sec"),
		},
	})
	if err != nil || ch.ID != "wh" {
		t.Fatalf("CreateNotificationChannel: %v, %+v", err, ch)
	}
	gotCh, err := c.GetNotificationChannel(ctx, "wh")
	if err != nil || gotCh.ID != "wh" {
		t.Fatalf("GetNotificationChannel: %v, %+v", err, gotCh)
	}
	gotCh.Name = "Updated"
	upCh, err := c.UpdateNotificationChannel(ctx, *gotCh)
	if err != nil || upCh.Name != "Updated" {
		t.Fatalf("UpdateNotificationChannel: %v, %+v", err, upCh)
	}
	if err := c.DeleteNotificationChannel(ctx, "wh"); err != nil {
		t.Fatalf("DeleteNotificationChannel: %v", err)
	}

	// Incidents & APIError handling
	incs, err := c.ListIncidents(ctx, true)
	if err != nil || len(incs) != 1 || incs[0].ID != 1 {
		t.Fatalf("ListIncidents: %v, %+v", err, incs)
	}
	_, err = c.GetMonitor(ctx, "unknown-triggers-400")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 || !strings.Contains(apiErr.Error(), "bad request") {
		t.Fatalf("expected 400 APIError, got %v", err)
	}
}

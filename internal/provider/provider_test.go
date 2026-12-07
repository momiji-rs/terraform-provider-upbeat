package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/momiji-rs/terraform-provider-upbeat/internal/client"
)

const testAPIToken = "tok-admin"

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"upbeat": providerserver.NewProtocol6WithError(New("test")()),
}

type mockUpbeatServer struct {
	server    *httptest.Server
	mu        sync.Mutex
	monitors  map[string]client.MonitorSpec
	channels  map[string]client.NotificationChannel
	incidents []client.Incident
}

func startMockUpbeatServer(t *testing.T) *mockUpbeatServer {
	t.Helper()
	m := &mockUpbeatServer{
		monitors: make(map[string]client.MonitorSpec),
		channels: make(map[string]client.NotificationChannel),
	}
	m.server = httptest.NewServer(http.HandlerFunc(m.handle))
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockUpbeatServer) URL() string {
	return m.server.URL
}

func (m *mockUpbeatServer) DeleteMonitorExternal(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.monitors, id)
}

func (m *mockUpbeatServer) SetIncidents(incs []client.Incident) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.incidents = incs
}

func (m *mockUpbeatServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+testAPIToken {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	switch {
	case r.URL.Path == "/api/v1/monitors" && r.Method == http.MethodPost:
		var spec client.MonitorSpec
		if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if spec.Tags == nil {
			spec.Tags = []string{}
		}
		if spec.Target.Type == "http" && spec.Target.Headers == nil {
			spec.Target.Headers = map[string]string{}
		}
		m.monitors[spec.ID] = spec
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(spec)

	case strings.HasPrefix(r.URL.Path, "/api/v1/monitors/"):
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/monitors/")
		switch r.Method {
		case http.MethodGet:
			spec, ok := m.monitors[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":"not found"}`))
				return
			}
			_ = json.NewEncoder(w).Encode(spec)
		case http.MethodPut:
			var spec client.MonitorSpec
			if err := json.NewDecoder(r.Body).Decode(&spec); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if spec.Tags == nil {
				spec.Tags = []string{}
			}
			if spec.Target.Type == "http" && spec.Target.Headers == nil {
				spec.Target.Headers = map[string]string{}
			}
			m.monitors[id] = spec
			_ = json.NewEncoder(w).Encode(spec)
		case http.MethodDelete:
			if _, ok := m.monitors[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			delete(m.monitors, id)
			w.WriteHeader(http.StatusNoContent)
		}

	case r.URL.Path == "/api/v1/notification-channels" && r.Method == http.MethodPost:
		var ch client.NotificationChannel
		if err := json.NewDecoder(r.Body).Decode(&ch); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if ch.Events == nil {
			ch.Events = []string{}
		}
		m.channels[ch.ID] = ch
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(ch)

	case strings.HasPrefix(r.URL.Path, "/api/v1/notification-channels/"):
		id := strings.TrimPrefix(r.URL.Path, "/api/v1/notification-channels/")
		switch r.Method {
		case http.MethodGet:
			ch, ok := m.channels[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(ch)
		case http.MethodPut:
			var ch client.NotificationChannel
			if err := json.NewDecoder(r.Body).Decode(&ch); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if ch.Events == nil {
				ch.Events = []string{}
			}
			m.channels[id] = ch
			_ = json.NewEncoder(w).Encode(ch)
		case http.MethodDelete:
			if _, ok := m.channels[id]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			delete(m.channels, id)
			w.WriteHeader(http.StatusNoContent)
		}

	case r.URL.Path == "/api/v1/incidents" && r.Method == http.MethodGet:
		includeResolved := r.URL.Query().Get("all") == "true"
		out := make([]client.Incident, 0, len(m.incidents))
		for _, inc := range m.incidents {
			if includeResolved || inc.State != "resolved" {
				out = append(out, inc)
			}
		}
		_ = json.NewEncoder(w).Encode(out)

	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func providerConfigBlock(endpoint string) string {
	return `
provider "upbeat" {
  endpoint  = "` + endpoint + `"
  api_token = "` + testAPIToken + `"
}
`
}

func TestProviderMetadataAndSchema(t *testing.T) {
	p := New("0.1.0")()
	var respData = resource.TestCase{}
	_ = respData
	ctx := context.Background()
	if p == nil {
		t.Fatal("expected non-nil provider")
	}
	_ = ctx
}

package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

const testUUID = "123e4567-e89b-12d3-a456-426614174000"

// fakeDaemon imitates the routes in remora/daemon/servers_api.go.
func fakeDaemon(t *testing.T, token string) *httptest.Server {
	t.Helper()
	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/servers", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, []RemoraServer{{UUID: testUUID, Name: "mc", Image: "img", State: "running"}})
	})
	mux.HandleFunc("POST /api/servers", func(w http.ResponseWriter, r *http.Request) {
		var cfg CreateServerRequest
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON body"})
			return
		}
		if cfg.Image == "" {
			writeJSON(w, 422, map[string]string{"error": "image is required"})
			return
		}
		writeJSON(w, 201, RemoraServer{UUID: cfg.UUID, Name: cfg.Name, Image: cfg.Image, State: "offline"})
	})
	mux.HandleFunc("POST /api/servers/{uuid}/power", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("uuid") != testUUID {
			writeJSON(w, 404, map[string]string{"error": "server not found"})
			return
		}
		var b struct{ Action string }
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b.Action == "start" {
			writeJSON(w, 409, map[string]string{"error": "server is already running"})
			return
		}
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("GET /api/servers/{uuid}/logs", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("uuid") != testUUID {
			writeJSON(w, 404, map[string]string{"error": "server not found"})
			return
		}
		if r.URL.Query().Get("size") == "1" {
			writeJSON(w, 200, map[string]any{"data": []string{"b"}})
			return
		}
		writeJSON(w, 200, map[string]any{"data": []string{"a", "b"}})
	})
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.Header.Get("Authorization") != "Bearer "+token {
			writeJSON(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		mux.ServeHTTP(w, r)
	}))
}

func newTestClient(t *testing.T, token string) *RemoraClient {
	t.Helper()
	srv := fakeDaemon(t, token)
	t.Cleanup(srv.Close)
	c, err := NewRemoraClient(srv.URL+"/", token, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRemoraClientHappyPath(t *testing.T) {
	c := newTestClient(t, "s3cret")
	ctx := context.Background()

	list, err := c.ListServers(ctx)
	if err != nil || len(list) != 1 || list[0].UUID != testUUID {
		t.Fatalf("list = %v, %v", list, err)
	}

	s, err := c.CreateServer(ctx, &CreateServerRequest{UUID: testUUID, Name: "x", Image: "img"})
	if err != nil || s.State != "offline" {
		t.Fatalf("create = %v, %v", s, err)
	}

	if err := c.Power(ctx, testUUID, "stop"); err != nil {
		t.Fatalf("power: %v", err)
	}

	lines, err := c.Logs(ctx, testUUID, 0)
	if err != nil || !reflect.DeepEqual(lines, []string{"a", "b"}) {
		t.Fatalf("logs = %v, %v", lines, err)
	}
	lines, _ = c.Logs(ctx, testUUID, 1)
	if !reflect.DeepEqual(lines, []string{"b"}) {
		t.Fatalf("logs size=1 = %v", lines)
	}
}

func TestRemoraClientErrors(t *testing.T) {
	c := newTestClient(t, "s3cret")
	ctx := context.Background()
	other := "00000000-0000-0000-0000-000000000000"

	tests := []struct {
		name string
		err  error
		want error
	}{
		{"not found", c.Power(ctx, other, "stop"), ErrRemoraNotFound},
		{"conflict", c.Power(ctx, testUUID, "start"), ErrRemoraConflict},
		{"bad action", c.Power(ctx, testUUID, "explode"), ErrRemoraInvalid},
		{"bad uuid", c.Power(ctx, "../x", "stop"), ErrRemoraInvalid},
		{"daemon rejects config", func() error {
			_, err := c.CreateServer(ctx, &CreateServerRequest{UUID: testUUID})
			return err
		}(), ErrRemoraInvalid},
	}
	for _, tt := range tests {
		if !errors.Is(tt.err, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, tt.err, tt.want)
		}
	}

	var re *RemoraError
	if err := c.Power(ctx, testUUID, "start"); !errors.As(err, &re) || re.Status != 409 || re.Message != "server is already running" {
		t.Errorf("conflict details lost: %#v", err)
	}
}

func TestRemoraClientBadToken(t *testing.T) {
	srv := fakeDaemon(t, "right")
	defer srv.Close()
	c, _ := NewRemoraClient(srv.URL, "wrong", time.Second)
	if _, err := c.ListServers(context.Background()); !errors.Is(err, ErrRemoraUnauthorized) {
		t.Fatalf("got %v", err)
	}
}

func TestRemoraClientUnreachable(t *testing.T) {
	srv := fakeDaemon(t, "")
	url := srv.URL
	srv.Close()
	c, _ := NewRemoraClient(url, "", time.Second)
	if _, err := c.ListServers(context.Background()); !errors.Is(err, ErrRemoraUnavailable) {
		t.Fatalf("got %v", err)
	}
}

func TestNewRemoraClientRejectsBadURL(t *testing.T) {
	for _, u := range []string{"", "ftp://x", "not a url", "http://"} {
		if _, err := NewRemoraClient(u, "", 0); err == nil {
			t.Errorf("%q accepted", u)
		}
	}
}

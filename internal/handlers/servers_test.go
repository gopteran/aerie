package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

type stubServers struct{ err error }

func (s stubServers) ListServers(context.Context) ([]services.RemoraServer, error) {
	return []services.RemoraServer{{UUID: "u", Name: "n"}}, s.err
}
func (s stubServers) CreateServer(context.Context, *services.CreateServerRequest) (*services.RemoraServer, error) {
	return &services.RemoraServer{UUID: "u"}, s.err
}
func (s stubServers) Power(context.Context, string, string) error { return s.err }
func (s stubServers) Logs(context.Context, string, int) ([]string, error) {
	return []string{"x"}, s.err
}

func serve(h *ServerHandler, method, path, body string) *httptest.ResponseRecorder {
	return serveAs(h, true, method, path, body)
}

func serveAs(h *ServerHandler, authed bool, method, path, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if authed {
		r.Use(func(c *gin.Context) { c.Set("user", "test") })
	}
	r.GET("/servers", h.List)
	r.POST("/servers", h.Create)
	r.POST("/servers/:uuid/power", h.Power)
	r.GET("/servers/:uuid/logs", h.Logs)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestServerHandlerOK(t *testing.T) {
	h := NewServerHandler(stubServers{})
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/servers", "", 200},
		{"POST", "/servers", `{"uuid":"u"}`, 201},
		{"POST", "/servers/u/power", `{"action":"stop"}`, 202},
		{"GET", "/servers/u/logs?size=5", "", 200},
	}
	for _, c := range cases {
		if w := serve(h, c.method, c.path, c.body); w.Code != c.want {
			t.Errorf("%s %s = %d, want %d (%s)", c.method, c.path, w.Code, c.want, w.Body)
		}
	}
}

func TestServerHandlerBadInput(t *testing.T) {
	h := NewServerHandler(stubServers{})
	for _, c := range []struct{ method, path, body string }{
		{"POST", "/servers", "nope"},
		{"POST", "/servers/u/power", "nope"},
		{"GET", "/servers/u/logs?size=0", ""},
		{"GET", "/servers/u/logs?size=abc", ""},
	} {
		if w := serve(h, c.method, c.path, c.body); w.Code != 400 {
			t.Errorf("%s %s = %d, want 400", c.method, c.path, w.Code)
		}
	}
}

func TestServerHandlerNoDaemon(t *testing.T) {
	if w := serve(NewServerHandler(nil), "GET", "/servers", ""); w.Code != 503 {
		t.Fatalf("got %d", w.Code)
	}
}

// Through the real client against a fake daemon, daemon errors map cleanly.
func TestServerHandlerTranslatesDaemonErrors(t *testing.T) {
	status := 0
	daemon := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"error":"from daemon"}`))
	}))
	defer daemon.Close()
	client, err := services.NewRemoraClient(daemon.URL, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	h := NewServerHandler(client)
	const uuid = "123e4567-e89b-12d3-a456-426614174000"

	for daemonStatus, want := range map[int]int{404: 404, 409: 409, 401: 502, 500: 502, 422: 400} {
		status = daemonStatus
		w := serve(h, "POST", "/servers/"+uuid+"/power", `{"action":"stop"}`)
		if w.Code != want {
			t.Errorf("daemon %d -> %d, want %d", daemonStatus, w.Code, want)
		}
		if daemonStatus == 500 && strings.Contains(w.Body.String(), "from daemon") {
			t.Errorf("daemon 500 text leaked: %s", w.Body)
		}
	}
}

func TestServerHandlerFailsClosedWithoutUser(t *testing.T) {
	h := NewServerHandler(stubServers{})
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/servers", ""},
		{"POST", "/servers", `{"uuid":"u"}`},
		{"POST", "/servers/u/power", `{"action":"kill"}`},
		{"GET", "/servers/u/logs", ""},
	} {
		if w := serveAs(h, false, c.method, c.path, c.body); w.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s = %d, want 503", c.method, c.path, w.Code)
		}
	}
}

package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Errors returned by RemoraClient. Daemon failures are wrapped in a
// *RemoraError, which matches one of these with errors.Is.
var (
	ErrRemoraInvalid      = errors.New("remora: invalid request")
	ErrRemoraNotFound     = errors.New("remora: server not found")
	ErrRemoraConflict     = errors.New("remora: conflict")
	ErrRemoraUnauthorized = errors.New("remora: daemon rejected credentials")
	ErrRemoraUnavailable  = errors.New("remora: daemon unavailable")
)

// RemoraError is a failure reported by (or while talking to) the daemon.
type RemoraError struct {
	Status  int    // HTTP status from the daemon, 0 if it was unreachable
	Message string // the daemon's {"error": "..."} text, if any
	kind    error
	cause   error
}

func (e *RemoraError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("%v: %s", e.kind, e.Message)
	}
	return e.kind.Error()
}

func (e *RemoraError) Is(target error) bool { return target == e.kind }

func (e *RemoraError) Unwrap() error { return e.cause }

// ServerService manages servers on a remora daemon.
type ServerService interface {
	ListServers(ctx context.Context) ([]RemoraServer, error)
	CreateServer(ctx context.Context, req *CreateServerRequest) (*RemoraServer, error)
	Power(ctx context.Context, uuid, action string) error
	Logs(ctx context.Context, uuid string, size int) ([]string, error)
}

// RemoraServer mirrors the daemon's server summary.
type RemoraServer struct {
	UUID  string `json:"uuid"`
	Name  string `json:"name"`
	Image string `json:"image"`
	State string `json:"state"`
}

// PortMapping maps a container port to a host port.
type PortMapping struct {
	Internal int    `json:"internal"`
	External int    `json:"external"`
	Protocol string `json:"protocol"`
}

// CreateServerRequest is the subset of the daemon's server config that aerie
// sets. The daemon chooses the data directory itself.
type CreateServerRequest struct {
	UUID        string            `json:"uuid"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Image       string            `json:"image"`
	Startup     string            `json:"startup,omitempty"`
	Command     string            `json:"command,omitempty"`
	StopCommand string            `json:"stop_command,omitempty"`
	Memory      int64             `json:"memory,omitempty"`
	Disk        int64             `json:"disk,omitempty"`
	CPULimit    int64             `json:"cpu_limit,omitempty"`
	Ports       []PortMapping     `json:"ports"`
	Environment map[string]string `json:"environment"`
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidUUID reports whether s looks like a server UUID.
func ValidUUID(s string) bool { return uuidRe.MatchString(s) }

var powerActions = map[string]bool{"start": true, "stop": true, "restart": true, "kill": true}

// RemoraClient talks to the daemon's /api/servers routes.
type RemoraClient struct {
	base   *url.URL
	token  string
	client *http.Client
}

// NewRemoraClient returns a client for the daemon at baseURL. The token, if
// set, is sent as a bearer token. A zero timeout means 15 seconds.
func NewRemoraClient(baseURL, token string, timeout time.Duration) (*RemoraClient, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid remora base_url %q", baseURL)
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &RemoraClient{base: u, token: token, client: &http.Client{Timeout: timeout}}, nil
}

func (c *RemoraClient) ListServers(ctx context.Context) ([]RemoraServer, error) {
	var out []RemoraServer
	if err := c.do(ctx, http.MethodGet, "/api/servers", nil, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []RemoraServer{}
	}
	return out, nil
}

func (c *RemoraClient) CreateServer(ctx context.Context, req *CreateServerRequest) (*RemoraServer, error) {
	if req == nil || !ValidUUID(req.UUID) {
		return nil, &RemoraError{kind: ErrRemoraInvalid, Message: "invalid uuid"}
	}
	var out RemoraServer
	if err := c.do(ctx, http.MethodPost, "/api/servers", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *RemoraClient) Power(ctx context.Context, uuid, action string) error {
	if !ValidUUID(uuid) {
		return &RemoraError{kind: ErrRemoraInvalid, Message: "invalid uuid"}
	}
	if !powerActions[action] {
		return &RemoraError{kind: ErrRemoraInvalid, Message: "action must be start, stop, restart or kill"}
	}
	return c.do(ctx, http.MethodPost, "/api/servers/"+uuid+"/power", map[string]string{"action": action}, nil)
}

// Logs returns the most recent console lines; size 0 uses the daemon default.
func (c *RemoraClient) Logs(ctx context.Context, uuid string, size int) ([]string, error) {
	if !ValidUUID(uuid) {
		return nil, &RemoraError{kind: ErrRemoraInvalid, Message: "invalid uuid"}
	}
	path := "/api/servers/" + uuid + "/logs"
	if size > 0 {
		path += "?size=" + strconv.Itoa(size)
	}
	var out struct {
		Data []string `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	if out.Data == nil {
		out.Data = []string{}
	}
	return out.Data, nil
}

func (c *RemoraClient) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base.String()+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.client.Do(req) // #nosec G704 -- base URL is operator config; paths are built from validated UUIDs
	if err != nil {
		return &RemoraError{kind: ErrRemoraUnavailable, cause: err}
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &RemoraError{Status: resp.StatusCode, kind: ErrRemoraUnavailable, cause: err}
	}
	if resp.StatusCode >= 300 {
		return newRemoraError(resp.StatusCode, data)
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return &RemoraError{Status: resp.StatusCode, kind: ErrRemoraUnavailable, Message: "unreadable response from daemon", cause: err}
		}
	}
	return nil
}

func newRemoraError(status int, data []byte) *RemoraError {
	var body struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(data, &body)
	e := &RemoraError{Status: status, Message: body.Error}
	switch {
	case status == http.StatusNotFound:
		e.kind = ErrRemoraNotFound
	case status == http.StatusConflict:
		e.kind = ErrRemoraConflict
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		e.kind = ErrRemoraUnauthorized
	case status >= 400 && status < 500:
		e.kind = ErrRemoraInvalid
	default:
		e.kind = ErrRemoraUnavailable
	}
	return e
}

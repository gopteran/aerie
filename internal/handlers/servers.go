package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// ServerHandler passes server management through to the remora daemon.
type ServerHandler struct {
	servers services.ServerService
}

// NewServerHandler creates a server handler. servers may be nil when no
// daemon is configured; every route then answers 503.
func NewServerHandler(servers services.ServerService) *ServerHandler {
	return &ServerHandler{servers: servers}
}

// ready fails closed: middleware.Auth does not validate tokens yet and never
// sets "user", so these routes refuse until real authentication puts one in
// the context.
func (h *ServerHandler) ready(c *gin.Context) bool {
	if _, ok := c.Get("user"); !ok {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "server management disabled: authentication not implemented"})
		return false
	}
	if h.servers == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no remora daemon configured"})
		return false
	}
	return true
}

// List returns all servers on the daemon.
func (h *ServerHandler) List(c *gin.Context) {
	if !h.ready(c) {
		return
	}
	list, err := h.servers.ListServers(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// Create creates a server on the daemon.
func (h *ServerHandler) Create(c *gin.Context) {
	if !h.ready(c) {
		return
	}
	var req services.CreateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	s, err := h.servers.CreateServer(c.Request.Context(), &req)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, s)
}

// Power starts, stops, restarts or kills a server.
func (h *ServerHandler) Power(c *gin.Context) {
	if !h.ready(c) {
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if err := h.servers.Power(c.Request.Context(), c.Param("uuid"), body.Action); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusAccepted)
}

// Logs returns recent console lines. Optional query: size (1-1000).
func (h *ServerHandler) Logs(c *gin.Context) {
	if !h.ready(c) {
		return
	}
	size := 0
	if v := c.Query("size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "size must be 1-1000"})
			return
		}
		size = n
	}
	lines, err := h.servers.Logs(c.Request.Context(), c.Param("uuid"), size)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": lines})
}

// fail maps daemon errors to our own status codes. Daemon auth failures are
// our misconfiguration, not the caller's, so they become 502 rather than 401.
func (h *ServerHandler) fail(c *gin.Context, err error) {
	var re *services.RemoraError
	msg := "remora daemon error"
	if errors.As(err, &re) && re.Message != "" {
		msg = re.Message
	}
	switch {
	case errors.Is(err, services.ErrRemoraInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
	case errors.Is(err, services.ErrRemoraNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
	case errors.Is(err, services.ErrRemoraConflict):
		c.JSON(http.StatusConflict, gin.H{"error": msg})
	case errors.Is(err, services.ErrRemoraUnauthorized):
		c.JSON(http.StatusBadGateway, gin.H{"error": "remora daemon rejected aerie's credentials"})
	case errors.Is(err, services.ErrRemoraUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"error": "remora daemon unavailable"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

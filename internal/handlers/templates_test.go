package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTemplatePagesRender(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewTemplateHandler()

	tests := []struct {
		name    string
		handler gin.HandlerFunc
		want    string
	}{
		{"dashboard", h.Dashboard, "<title>Dashboard - Aerie Control Panel</title>"},
		{"login", h.Login, "Sign in to Aerie"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

			tt.handler(c)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
			}
			if !strings.Contains(w.Body.String(), tt.want) {
				t.Errorf("body does not contain %q", tt.want)
			}
		})
	}
}

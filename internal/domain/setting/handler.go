package setting

import (
	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP endpoints for runtime settings.
type Handler struct {
	svc Service
}

// NewHandler creates a settings HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts setting endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/settings")
	g.GET("/douban-cookie", h.getDoubanCookie)
	g.PUT("/douban-cookie", h.setDoubanCookie)
}

func (h *Handler) getDoubanCookie(c *gin.Context) {
	httpx.OK(c, h.svc.GetDoubanCookieStatus(c.Request.Context()))
}

func (h *Handler) setDoubanCookie(c *gin.Context) {
	var req UpdateDoubanCookieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, err)
		return
	}
	status, err := h.svc.SetDoubanCookie(c.Request.Context(), req.Cookie)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, status)
}

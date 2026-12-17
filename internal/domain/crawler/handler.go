package crawler

import (
	"net/http"

	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP endpoints for crawl tasks.
type Handler struct {
	svc Service
}

// NewHandler creates a crawler HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts task endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/tasks")
	g.POST("/golden-globe", h.triggerGoldenGlobe)
	g.GET("/:id", h.getTask)
}

func (h *Handler) triggerGoldenGlobe(c *gin.Context) {
	var req TriggerRequest
	_ = c.ShouldBindJSON(&req)
	info := h.svc.TriggerGoldenGlobe(req.URL)
	c.JSON(http.StatusAccepted, httpx.Envelope{Data: info})
}

func (h *Handler) getTask(c *gin.Context) {
	info, ok := h.svc.GetTask(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, httpx.Envelope{Error: "task not found"})
		return
	}
	httpx.OK(c, info)
}

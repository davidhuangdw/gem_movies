package crawler

import (
	"net/http"

	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP endpoints that trigger Douban crawl jobs.
type Handler struct {
	svc Service
}

// NewHandler creates a crawler HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts crawler trigger endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/tasks")
	g.POST("/crawl", h.triggerCrawl)
	g.POST("/sync", h.triggerSync)
	g.POST("/enrich", h.triggerEnrich)
	g.POST("/enrich/:movie_id", h.enrichMovie)
}

func (h *Handler) triggerCrawl(c *gin.Context) {
	var req CrawlAwardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, err)
		return
	}
	t, err := h.svc.TriggerAwardCrawl(c.Request.Context(), req)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, httpx.Envelope{Data: t})
}

func (h *Handler) triggerSync(c *gin.Context) {
	tasks, err := h.svc.TriggerSyncMissing(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, httpx.Envelope{Data: tasks})
}

func (h *Handler) triggerEnrich(c *gin.Context) {
	t, err := h.svc.TriggerEnrich(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, httpx.Envelope{Data: t})
}

func (h *Handler) enrichMovie(c *gin.Context) {
	id, ok := httpx.ParseUintParam(c, "movie_id")
	if !ok {
		return
	}
	m, err := h.svc.EnrichMovie(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, m)
}

package task

import (
	"net/http"
	"strconv"

	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles generic task query and retry HTTP endpoints.
type Handler struct {
	svc Service
}

// NewHandler creates a task HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts task query and retry endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/tasks")
	g.GET("", h.list)
	g.GET("/:id", h.getByID)
	g.POST("/:id/retry", h.retry)
}

func (h *Handler) list(c *gin.Context) {
	var parentID *uint
	if raw := c.Query("parent_id"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			httpx.BadRequest(c, err)
			return
		}
		id := uint(v)
		parentID = &id
	}
	items, err := h.svc.List(c.Request.Context(), ListFilter{
		ParentID:  parentID,
		TopLevel:  c.Query("top_level") == "true",
		TaskType:  c.Query("task_type"),
		State:     c.Query("state"),
		AwardName: c.Query("award_name"),
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) getByID(c *gin.Context) {
	id, ok := httpx.ParseUintParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, t)
}

func (h *Handler) retry(c *gin.Context) {
	id, ok := httpx.ParseUintParam(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.Retry(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, httpx.Envelope{Data: t})
}

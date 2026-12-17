package movie

import (
	"strconv"

	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for movies.
type Handler struct {
	svc Service
}

// NewHandler creates a movie HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts movie endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/movies")
	g.POST("", h.create)
	g.GET("", h.list)
	g.GET("/:id", h.getByID)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateMovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, err)
		return
	}
	item, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Created(c, item)
}

func (h *Handler) list(c *gin.Context) {
	mediaType := c.Query("media_type")
	items, err := h.svc.List(c.Request.Context(), mediaType)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, items)
}

func (h *Handler) getByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpx.BadRequest(c, err)
		return
	}
	item, err := h.svc.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, item)
}

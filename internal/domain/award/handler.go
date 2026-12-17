package award

import (
	"strconv"

	"gem_movies/internal/infra/httpx"
	"github.com/gin-gonic/gin"
)

// Handler handles HTTP requests for awards.
type Handler struct {
	svc Service
}

// NewHandler creates an award HTTP handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts award endpoints onto the given router group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/awards")
	g.POST("", h.create)
	g.GET("", h.list)
	g.GET("/:id", h.getByID)
}

func (h *Handler) create(c *gin.Context) {
	var req CreateAwardRequest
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
	items, err := h.svc.List(c.Request.Context())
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

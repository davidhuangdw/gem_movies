package httpx

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ParseUintParam parses a positive uint path parameter or writes a 400 response.
func ParseUintParam(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		BadRequest(c, err)
		return 0, false
	}
	return uint(id), true
}

// Envelope is the standard JSON response wrapper.
type Envelope struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// OK writes a 200 JSON response with the given payload.
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Data: data})
}

// Created writes a 201 JSON response with the given payload.
func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Envelope{Data: data})
}

// BadRequest writes a 400 JSON error response.
func BadRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, Envelope{Error: err.Error()})
}

// Fail maps common domain/storage errors to HTTP status codes.
func Fail(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, Envelope{Error: "resource not found"})
		return
	}
	c.JSON(http.StatusInternalServerError, Envelope{Error: err.Error()})
}

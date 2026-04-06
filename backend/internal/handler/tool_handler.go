package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"tun-linux/internal/repository"
)

type ToolHandler struct {
	toolRepo *repository.ToolRepository
}

func NewToolHandler(toolRepo *repository.ToolRepository) *ToolHandler {
	return &ToolHandler{toolRepo: toolRepo}
}

// GetAll - GET /api/v1/tools
func (h *ToolHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	
	if limit > 100 {
		limit = 100
	}
	if page < 1 {
		page = 1
	}

	category := c.Query("category")
	search := c.Query("search")

	tools, total, err := h.toolRepo.GetAll(c.Request.Context(), category, search, limit, (page-1)*limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tools"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  tools,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetBySlug - GET /api/v1/tools/:slug
func (h *ToolHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	tool, err := h.toolRepo.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "tool not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": tool})
}

// GetCategories - GET /api/v1/tools/categories
func (h *ToolHandler) GetCategories(c *gin.Context) {
	categories, err := h.toolRepo.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": categories})
}

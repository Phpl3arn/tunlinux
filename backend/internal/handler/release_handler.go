package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"tun-linux/internal/model"
	"tun-linux/internal/repository"
)

type ReleaseHandler struct {
	releaseRepo *repository.ReleaseRepository
}

func NewReleaseHandler(releaseRepo *repository.ReleaseRepository) *ReleaseHandler {
	return &ReleaseHandler{releaseRepo: releaseRepo}
}

// GetLatest - GET /api/v1/releases/latest
func (h *ReleaseHandler) GetLatest(c *gin.Context) {
	release, err := h.releaseRepo.GetLatest(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch latest release"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": release})
}

// GetAll - GET /api/v1/releases
func (h *ReleaseHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if limit > 100 {
		limit = 100
	}
	if page < 1 {
		page = 1
	}

	releases, total, err := h.releaseRepo.GetAll(c.Request.Context(), limit, (page-1)*limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch releases"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  releases,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetMirrors - GET /api/v1/mirrors
func (h *ReleaseHandler) GetMirrors(c *gin.Context) {
	mirrors, err := h.releaseRepo.GetMirrors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch mirrors"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": mirrors})
}

// CreateRelease - POST /api/v1/admin/releases (Admin)
func (h *ReleaseHandler) CreateRelease(c *gin.Context) {
	var release model.Release

	if err := c.BindJSON(&release); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if err := h.releaseRepo.Create(c.Request.Context(), &release); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create release"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": release})
}

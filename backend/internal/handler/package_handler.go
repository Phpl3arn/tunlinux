package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"tun-linux/internal/model"
	"tun-linux/internal/repository"
)

type PackageHandler struct {
	pkgRepo *repository.PackageRepository
}

func NewPackageHandler(pkgRepo *repository.PackageRepository) *PackageHandler {
	return &PackageHandler{pkgRepo: pkgRepo}
}

// GetAll - GET /api/v1/packages
func (h *PackageHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	if limit > 100 {
		limit = 100
	}
	if page < 1 {
		page = 1
	}

	packages, total, err := h.pkgRepo.GetAll(c.Request.Context(), limit, (page-1)*limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch packages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  packages,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetByName - GET /api/v1/packages/:name
func (h *PackageHandler) GetByName(c *gin.Context) {
	name := c.Param("name")

	pkg, err := h.pkgRepo.GetByName(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "package not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": pkg})
}

// Submit - POST /api/v1/packages (JWT gerekli)
func (h *PackageHandler) Submit(c *gin.Context) {
	var pkg model.Package

	if err := c.BindJSON(&pkg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// User ID'yi context'ten al
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userIDStr := userID.(string)
	pkg.MaintainerID = &userIDStr

	if err := h.pkgRepo.Create(c.Request.Context(), &pkg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create package"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": pkg})
}

// Vote - PUT /api/v1/packages/:name/vote (JWT gerekli)
func (h *PackageHandler) Vote(c *gin.Context) {
	name := c.Param("name")

	pkg, err := h.pkgRepo.GetByName(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "package not found"})
		return
	}

	if err := h.pkgRepo.UpdateVotes(c.Request.Context(), pkg.ID, 1); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to vote"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "vote recorded"})
}

// Delete - DELETE /api/v1/admin/packages/:name (Admin)
func (h *PackageHandler) Delete(c *gin.Context) {
	name := c.Param("name")

	pkg, err := h.pkgRepo.GetByName(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "package not found"})
		return
	}

	if err := h.pkgRepo.UpdateStatus(c.Request.Context(), pkg.ID, "deleted"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "package deleted"})
}

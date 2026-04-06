package router

import (
	"github.com/gin-gonic/gin"
	"tun-linux/internal/handler"
	"tun-linux/internal/middleware"
	"tun-linux/internal/repository"
	"github.com/jmoiron/sqlx"
)

func Setup(db *sqlx.DB, jwtSecret string, allowedOrigins []string) *gin.Engine {
	r := gin.Default()

	// Global middleware
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.CORS(allowedOrigins))
	r.Use(middleware.RateLimit())

	// Repository'leri oluştur
	toolRepo := repository.NewToolRepository(db)
	pkgRepo := repository.NewPackageRepository(db)
	releaseRepo := repository.NewReleaseRepository(db)

	// Handler'ları oluştur
	toolHandler := handler.NewToolHandler(toolRepo)
	pkgHandler := handler.NewPackageHandler(pkgRepo)
	releaseHandler := handler.NewReleaseHandler(releaseRepo)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "version": "1.0.0"})
	})

	// Static files
	r.Static("/static", "./web/static")
	r.Static("/pages", "./pages")
	r.StaticFile("/", "./index.html")
	r.StaticFile("/tur.html", "./tur.html")
	r.StaticFile("/app.html", "./app.html")
	r.StaticFile("/app.js", "./app.js")
	r.StaticFile("/i18n.js", "./i18n.js")
	r.StaticFile("/data.js", "./data.js")
	r.StaticFile("/style.css", "./style.css")

	// API v1
	v1 := r.Group("/api/v1")
	{
		// Public endpoints
		v1.GET("/tools", toolHandler.GetAll)
		v1.GET("/tools/:slug", toolHandler.GetBySlug)
		v1.GET("/tools/categories", toolHandler.GetCategories)

		v1.GET("/packages", pkgHandler.GetAll)
		v1.GET("/packages/:name", pkgHandler.GetByName)

		v1.GET("/releases/latest", releaseHandler.GetLatest)
		v1.GET("/releases", releaseHandler.GetAll)
		v1.GET("/mirrors", releaseHandler.GetMirrors)

		// Protected endpoints (JWT required)
		protected := v1.Group("/")
		protected.Use(middleware.JWTAuth(jwtSecret))
		{
			protected.POST("/packages", pkgHandler.Submit)
			protected.PUT("/packages/:name/vote", pkgHandler.Vote)
		}

		// Admin endpoints
		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth(jwtSecret))
		admin.Use(middleware.RequireRole("admin"))
		{
			admin.DELETE("/packages/:name", pkgHandler.Delete)
			admin.POST("/releases", releaseHandler.CreateRelease)
		}
	}

	return r
}

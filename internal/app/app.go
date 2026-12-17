package app

import (
	"net/http"

	"gem_movies/internal/domain/award"
	"gem_movies/internal/domain/crawler"
	"gem_movies/internal/domain/movie"
	"gem_movies/internal/infra/config"
	"gem_movies/internal/infra/db"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// App holds the wired HTTP engine and database connection.
type App struct {
	Engine *gin.Engine
	DB     *gorm.DB
}

// New constructs the application by wiring infra and domain modules.
func New(cfg config.Config) (*App, error) {
	gin.SetMode(cfg.GinMode)

	gdb, err := db.NewSQLite(cfg.DBPath, &award.Award{}, &movie.Movie{})
	if err != nil {
		return nil, err
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	engine.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api/v1")

	// Wire domains: Repo -> Service -> Handler -> Routes
	awardHandler := award.NewHandler(award.NewService(award.NewRepository(gdb)))
	awardHandler.RegisterRoutes(api)

	movieRepo := movie.NewRepository(gdb)
	movieHandler := movie.NewHandler(movie.NewService(movieRepo))
	movieHandler.RegisterRoutes(api)

	crawlerHandler := crawler.NewHandler(crawler.NewService(crawler.NewHTTPFetcher(), movieRepo))
	crawlerHandler.RegisterRoutes(api)

	return &App{
		Engine: engine,
		DB:     gdb,
	}, nil
}

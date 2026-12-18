package app

import (
	"context"
	"net/http"
	"time"

	"gem_movies/internal/domain/award"
	"gem_movies/internal/domain/crawler"
	"gem_movies/internal/domain/movie"
	"gem_movies/internal/domain/setting"
	"gem_movies/internal/domain/task"
	"gem_movies/internal/infra/config"
	"gem_movies/internal/infra/db"
	"gem_movies/internal/infra/httpx"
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

	gdb, err := db.NewSQLite(cfg.DBPath, &award.Award{}, &award.AwardEdition{}, &award.Nomination{}, &movie.Movie{}, &task.Task{}, &setting.Setting{})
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
	awardRepo := award.NewRepository(gdb)
	for _, p := range config.AwardPresetsList {
		aw, err := awardRepo.EnsureByName(context.Background(), p.Name, p.Country, p.URLTemplate)
		if err != nil {
			return nil, err
		}
		if p.LatestEdition != "" && p.LatestYear > 0 {
			_ = awardRepo.UpsertEdition(context.Background(), &award.AwardEdition{
				AwardID: aw.ID,
				Edition: p.LatestEdition,
				Year:    p.LatestYear,
				URL:     p.BuildURL(p.LatestEdition),
			})
		}
	}
	awardHandler := award.NewHandler(award.NewService(awardRepo))
	awardHandler.RegisterRoutes(api)

	movieRepo := movie.NewRepository(gdb)
	movieHandler := movie.NewHandler(movie.NewService(movieRepo))
	movieHandler.RegisterRoutes(api)

	settingRepo := setting.NewRepository(gdb)
	settingSvc := setting.NewService(settingRepo)
	settingHandler := setting.NewHandler(settingSvc)
	settingHandler.RegisterRoutes(api)

	taskRepo := task.NewRepository(gdb)
	taskSvc := task.NewService(taskRepo)
	taskHandler := task.NewHandler(taskSvc)
	taskHandler.RegisterRoutes(api)

	fetcher := crawler.NewHTTPFetcher(func() string {
		return settingSvc.GetDoubanCookie(context.Background())
	})
	crawlerSvc := crawler.NewService(fetcher, taskSvc, movieRepo, awardRepo)
	crawlerSvc.RegisterHandlers(taskSvc)
	crawlerHandler := crawler.NewHandler(crawlerSvc)
	crawlerHandler.RegisterRoutes(api)

	// Start worker pool after all task handlers are registered.
	taskSvc.Start()

	api.GET("/proxy/image", httpx.NewImageProxyHandler(10*time.Second))

	return &App{
		Engine: engine,
		DB:     gdb,
	}, nil
}

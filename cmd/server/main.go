package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pmdroid/clickjitsu/internal/api"
	"github.com/pmdroid/clickjitsu/internal/config"
	"github.com/pmdroid/clickjitsu/internal/k8s"
	"github.com/pmdroid/clickjitsu/internal/session"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"net/http"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	k8sClient, err := k8s.NewClient(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create K8s client")
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisHost,
		Password: "",
		DB:       0,
	})

	sessionManager := session.NewManager(k8sClient, redisClient, cfg)

	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	apiGroup := e.Group("/api/v1")
	api.RegisterRoutes(apiGroup, sessionManager)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})
	e.GET("/", func(c echo.Context) error {
		return c.File("index.html")
	})

	err = e.Start(":" + cfg.Port)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
		return
	}
}

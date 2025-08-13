package api

import (
	"github.com/labstack/echo/v4"
	"github.com/pmdroid/clickjitsu/internal/session"
)

func RegisterRoutes(e *echo.Group, sessionManager *session.Manager) {
	handlers := NewHandlers(sessionManager)

	e.POST("/sessions", handlers.CreateSession)
	e.GET("/sessions/:id", handlers.GetSession)
	e.PATCH("/sessions/:id", handlers.UpdateSession)
	e.DELETE("/sessions/:id", handlers.DeleteSession)
}

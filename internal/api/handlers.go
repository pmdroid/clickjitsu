package api

import (
	"github.com/rs/zerolog/log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/pmdroid/clickjitsu/internal/session"
	"github.com/pmdroid/clickjitsu/pkg/models"
)

type Handlers struct {
	sessionManager *session.Manager
}

func NewHandlers(sessionManager *session.Manager) *Handlers {
	return &Handlers{
		sessionManager: sessionManager,
	}
}

func (h *Handlers) CreateSession(c echo.Context) error {
	var req models.CreateSessionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	if req.Prompt == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Prompt is required")
	}
	if len(req.Prompt) > 1000 {
		return echo.NewHTTPError(http.StatusBadRequest, "Prompt too long (max 1000 characters)")
	}

	s, err := h.sessionManager.CreateSession(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, models.SessionResponse{Session: s})
}

func (h *Handlers) GetSession(c echo.Context) error {
	sessionID := c.Param("id")
	if sessionID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Session ID is required")
	}

	s, err := h.sessionManager.GetSession(c.Request().Context(), sessionID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Session not found")
	}

	return c.JSON(http.StatusOK, models.SessionResponse{Session: s})
}

func (h *Handlers) DeleteSession(c echo.Context) error {
	sessionID := c.Param("id")
	if sessionID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Session ID is required")
	}

	err := h.sessionManager.DeleteSession(c.Request().Context(), sessionID)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Session deleted successfully"})
}

func (h *Handlers) UpdateSession(c echo.Context) error {
	sessionID := c.Param("id")
	if sessionID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Session ID is required")
	}

	var req models.UpdateSessionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	err := h.sessionManager.UpdateSessionResult(c.Request().Context(), sessionID, req.Result)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	}

	err = h.sessionManager.DeleteSession(c.Request().Context(), sessionID)
	if err != nil {
		log.
			Error().
			Err(err).
			Str("sessionId", sessionID).
			Msg("Failed to delete session")
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Session updated successfully"})
}

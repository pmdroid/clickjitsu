package session

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pmdroid/clickjitsu/internal/config"
	"github.com/pmdroid/clickjitsu/internal/k8s"
	"github.com/pmdroid/clickjitsu/pkg/models"
)

type Manager struct {
	k8sClient   *k8s.Client
	redisClient *redis.Client
	config      *config.Config
}

func NewManager(k8sClient *k8s.Client, redisClient *redis.Client, cfg *config.Config) *Manager {
	manager := &Manager{
		k8sClient:   k8sClient,
		redisClient: redisClient,
		config:      cfg,
	}

	go manager.cleanupWorker()
	go manager.kubernetesWorker()

	return manager
}

func (m *Manager) CreateSession(ctx context.Context, req *models.CreateSessionRequest) (*models.Session, error) {
	sessionID := uuid.New().String()
	namespace := fmt.Sprintf("browser-session-%s", sessionID)

	session := &models.Session{
		ID:          sessionID,
		ExternalURL: fmt.Sprintf("https://%s.%s?usr=neko&pwd=neko&embed=1&volume=1", sessionID, m.config.BrowserDomain),
		BrowserUrl:  fmt.Sprintf("http://browser-%s.%s.svc.cluster.local:9222", sessionID, namespace),
		Namespace:   namespace,
		Status:      models.StatusCreating,
		CreatedAt:   time.Now(),
		Prompt:      req.Prompt,
		ExpiresAt:   time.Now().Add(m.config.BrowserSessionTTL),
	}

	cmd := m.redisClient.SetEx(
		ctx,
		fmt.Sprintf("sessions:%s", sessionID),
		session,
		1*time.Hour+m.config.BrowserSessionTTL,
	)
	if cmd.Err() != nil {
		log.
			Error().
			Err(cmd.Err()).
			Msg("Failed to set session in Redis")
		return nil, fmt.Errorf("failed to create session")
	}

	go m.createSessionResources(context.Background(), session)
	return session, nil
}

func (m *Manager) GetSession(ctx context.Context, sessionID string) (*models.Session, error) {
	var session models.Session
	err := m.redisClient.Get(ctx, fmt.Sprintf("sessions:%s", sessionID)).Scan(&session)
	if err != nil {
		return nil, fmt.Errorf("session not found")
	}

	return &session, nil
}

func (m *Manager) DeleteSession(ctx context.Context, sessionID string) error {
	session, err := m.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	session.Status = models.StatusTerminated
	_ = m.updateSession(ctx, session)

	return m.deleteSessionResources(ctx, session)
}

func (m *Manager) UpdateSessionResult(ctx context.Context, sessionID, result string) error {
	session, err := m.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	session.Result = result
	return m.updateSession(ctx, session)
}

func (m *Manager) createSessionResources(ctx context.Context, session *models.Session) {
	if err := m.k8sClient.CreateNamespace(ctx, session.Namespace); err != nil {
		session.ErrorMessage = fmt.Sprintf("Failed to create namespace: %v", err)
		session.Status = models.StatusFailed
		_ = m.updateSession(ctx, session)
		return
	}

	deployment, err := m.k8sClient.CreateDeployment(ctx, session, m.config)
	if err != nil {
		session.ErrorMessage = fmt.Sprintf("Failed to create deployment: %v", err)
		session.Status = models.StatusFailed
		_ = m.updateSession(ctx, session)
		return
	}

	if err := m.k8sClient.CreateService(ctx, deployment); err != nil {
		session.ErrorMessage = fmt.Sprintf("Failed to create service: %v", err)
		session.Status = models.StatusFailed
		_ = m.updateSession(ctx, session)
		return
	}

	session.ExternalURL, err = m.k8sClient.CreateIngressRoute(ctx, deployment, session.ID, m.config.BrowserDomain)
	if err != nil {
		session.ErrorMessage = fmt.Sprintf("Failed to create ingress route: %v", err)
		session.Status = models.StatusFailed
		_ = m.updateSession(ctx, session)
		return
	}

	session.Status = models.StatusReady
	_ = m.updateSession(ctx, session)
}

func (m *Manager) deleteSessionResources(ctx context.Context, session *models.Session) error {
	err := m.k8sClient.DeleteNamespace(ctx, session.Namespace)
	if err != nil && !strings.Contains(err.Error(), "not found") {
		return fmt.Errorf("failed to delete namespace: %w", err)
	}

	return nil
}

func (m *Manager) updateSession(ctx context.Context, session *models.Session) error {
	cmd := m.redisClient.Set(
		ctx,
		fmt.Sprintf("sessions:%s", session.ID),
		session,
		1*time.Hour+m.config.BrowserSessionTTL,
	)
	if cmd.Err() != nil {
		log.
			Error().
			Err(cmd.Err()).
			Str("sessionId", session.ID).
			Msg("Failed to update session status")
		return cmd.Err()
	}

	return nil
}

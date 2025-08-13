package session

import (
	"context"
	"github.com/pmdroid/clickjitsu/pkg/models"
	"github.com/rs/zerolog/log"
	v1 "k8s.io/api/core/v1"
	"time"
)

const (
	workerInterval = 10 * time.Second
	workerTimeout  = 30 * time.Second
	scanBatchSize  = 100
)

func (m *Manager) kubernetesWorker() {
	ticker := time.NewTicker(workerInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.updateKubernetesInfo()
	}
}

func (m *Manager) updateKubernetesInfo() {
	ctx, cancel := context.WithTimeout(context.Background(), workerTimeout)
	defer cancel()

	var cursor uint64 = 0
	var sessions []string

	for {
		keys, nextCursor, err := m.redisClient.Scan(ctx, cursor, "sessions:*", scanBatchSize).Result()
		if err != nil {
			log.Error().Err(err).Msg("Failed to scan sessions")
			return
		}
		sessions = append(sessions, keys...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	for _, sessionId := range sessions {
		var session models.Session
		err := m.redisClient.Get(ctx, sessionId).Scan(&session)
		if err != nil {
			log.
				Error().
				Err(err).
				Str("sessionId", sessionId).
				Msg("Failed to get session")
			continue
		}

		pods, err := m.k8sClient.ListPod(
			ctx,
			session.Namespace,
			session.ID,
		)
		if err != nil {
			log.
				Error().
				Err(err).
				Str("sessionId", session.ID).
				Msg("Failed to get pod")
			continue
		}

		var sessionStatus models.SessionStatus
		for _, pod := range pods.Items {
			if pod.Status.Phase == v1.PodRunning {
				sessionStatus = models.StatusRunning
			}
		}

		if session.Status != sessionStatus {
			session.Status = sessionStatus
			if err := m.updateSession(ctx, &session); err != nil {
				log.Error().Err(err).Str("sessionId", session.ID).Msg("Failed to update session status")
			}
		}
	}
}

func (m *Manager) cleanupWorker() {
	ticker := time.NewTicker(workerInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanupExpiredSessions()
	}
}

func (m *Manager) cleanupExpiredSessions() {
	expired := make([]models.Session, 0)
	ctx, cancel := context.WithTimeout(context.Background(), workerTimeout)
	defer cancel()

	var cursor uint64 = 0
	var sessions []string

	for {
		keys, nextCursor, err := m.redisClient.Scan(ctx, cursor, "sessions:*", scanBatchSize).Result()
		if err != nil {
			log.Error().Err(err).Msg("Failed to scan sessions")
			return
		}
		sessions = append(sessions, keys...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	for _, sessionId := range sessions {
		var session models.Session
		err := m.redisClient.Get(ctx, sessionId).Scan(&session)
		if err != nil {
			log.Error().Err(err).Str("sessionId", sessionId).Msg("Failed to get session")
			continue
		}

		if session.Status == models.StatusTerminated {
			continue
		}

		if time.Now().After(session.ExpiresAt) {
			expired = append(expired, session)
		}
	}

	for _, session := range expired {
		log.
			Debug().
			Str("sessionId", session.ID).
			Msg("Deleting expired session")

		err := m.DeleteSession(ctx, session.ID)
		if err != nil {
			log.
				Error().
				Err(err).
				Str("sessionId", session.ID).
				Msg("Failed to delete session")
			continue
		}
	}
}

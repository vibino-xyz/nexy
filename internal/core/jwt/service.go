package jwt

import (
	"os"
	"time"

	"github.com/vibino-xyz/commons/jwtauth"
)

const defaultRefreshTTL = 30 * 24 * time.Hour

type Service struct {
	signer     *jwtauth.Signer
	refreshTTL time.Duration
}

func NewService() (*Service, error) {
	signer, err := jwtauth.NewSignerFromEnv()
	if err != nil {
		return nil, err
	}

	return &Service{
		signer:     signer,
		refreshTTL: durationFromEnv("REFRESH_TOKEN_TTL", defaultRefreshTTL),
	}, nil
}

func (s *Service) RefreshTTL() time.Duration { return s.refreshTTL }

func (s *Service) GenerateAccessToken(userId, organizationId, onboardingStep, role string) (string, time.Time, error) {
	return s.signer.Sign(userId, organizationId, onboardingStep, role)
}

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

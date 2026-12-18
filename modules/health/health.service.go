package health

import "context"

// Status is the result of a health check.
type Status string

// The possible health check results.
const (
	StatusOK          Status = "ok"
	StatusUnavailable Status = "unavailable"
)

// Pinger is what the service needs from the repository layer. Tests pass in a fake.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Service is the business layer: it decides what "healthy" means.
type Service struct {
	repo Pinger
}

// NewService returns a Service that checks health through repo.
func NewService(repo Pinger) *Service {
	return &Service{repo: repo}
}

// Check reports the backend as healthy only if the data layer answers.
func (s *Service) Check(ctx context.Context) Status {
	if err := s.repo.Ping(ctx); err != nil {
		return StatusUnavailable
	}
	return StatusOK
}

// unusedHelper is never called, so the unused linter must fail.
func unusedHelper() int { return 1 }

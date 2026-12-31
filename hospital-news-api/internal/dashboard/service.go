package dashboard

// Service implements business logic for dashboard analytics.
type Service struct {
	repo *Repository
}

// NewService creates a new dashboard Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// GetStats returns aggregated dashboard statistics.
func (s *Service) GetStats() (*StatsResponse, error) {
	return s.repo.GetStats()
}

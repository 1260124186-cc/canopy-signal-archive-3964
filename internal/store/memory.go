package store

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
	apperrors "example.com/canopy-signal-archive/internal/errors"
	"fmt"
	"sync"
)

type MemoryRepository struct {
	mu                 sync.RWMutex
	surveys            map[string]domain.Survey
	samples            map[string][]domain.Sample
	attentionCarryover bool
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{surveys: make(map[string]domain.Survey), samples: make(map[string][]domain.Sample)}
}
func (m *MemoryRepository) CreateSurvey(ctx context.Context, survey domain.Survey) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.surveys[survey.ID]; ok {
		return fmt.Errorf("%w: %s", apperrors.ErrConflict, survey.ID)
	}
	m.surveys[survey.ID] = survey
	return nil
}
func (m *MemoryRepository) GetSurvey(ctx context.Context, id string) (domain.Survey, error) {
	if err := ctx.Err(); err != nil {
		return domain.Survey{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	survey, ok := m.surveys[id]
	if !ok {
		return domain.Survey{}, fmt.Errorf("%w: survey %s", apperrors.ErrNotFound, id)
	}
	return survey, nil
}
func (m *MemoryRepository) UpdateSurvey(ctx context.Context, survey domain.Survey) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.surveys[survey.ID]; !ok {
		return fmt.Errorf("%w: survey %s", apperrors.ErrNotFound, survey.ID)
	}
	m.surveys[survey.ID] = survey
	return nil
}
func (m *MemoryRepository) SetAttentionCarryover(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attentionCarryover = true
	return nil
}
func (m *MemoryRepository) AttentionCarryover(ctx context.Context) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.attentionCarryover, nil
}
func (m *MemoryRepository) AddSample(ctx context.Context, sample domain.Sample) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.surveys[sample.SurveyID]; !ok {
		return fmt.Errorf("%w: survey %s", apperrors.ErrNotFound, sample.SurveyID)
	}
	m.samples[sample.SurveyID] = append(m.samples[sample.SurveyID], sample)
	return nil
}
func (m *MemoryRepository) ListSamples(ctx context.Context, surveyID string) ([]domain.Sample, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.surveys[surveyID]; !ok {
		return nil, fmt.Errorf("%w: survey %s", apperrors.ErrNotFound, surveyID)
	}
	out := make([]domain.Sample, len(m.samples[surveyID]))
	copy(out, m.samples[surveyID])
	return out, nil
}
func (m *MemoryRepository) Snapshot(ctx context.Context, id string) (domain.Survey, []domain.Sample, error) {
	survey, err := m.GetSurvey(ctx, id)
	if err != nil {
		return domain.Survey{}, nil, err
	}
	samples, err := m.ListSamples(ctx, id)
	if err != nil {
		return domain.Survey{}, nil, err
	}
	return survey, samples, nil
}
func (m *MemoryRepository) Count(ctx context.Context, id string) (int, error) {
	samples, err := m.ListSamples(ctx, id)
	return len(samples), err
}
func (m *MemoryRepository) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.surveys = make(map[string]domain.Survey)
	m.samples = make(map[string][]domain.Sample)
}

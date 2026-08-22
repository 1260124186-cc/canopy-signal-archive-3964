package service

import (
	"context"
	"example.com/canopy-signal-archive/internal/clock"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/ids"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/validation"
	"time"
)

type SurveyService struct {
	repo  store.Repository
	ids   *ids.Generator
	clock clock.Clock
}

func NewSurveyService(repo store.Repository, generator *ids.Generator, c clock.Clock) *SurveyService {
	return &SurveyService{repo: repo, ids: generator, clock: c}
}
func (s *SurveyService) Create(ctx context.Context, name, location string, started time.Time) (domain.Survey, error) {
	if err := validation.SurveyInput(name, location, started); err != nil {
		return domain.Survey{}, err
	}
	status := domain.StatusCollecting
	if carryover, err := s.repo.AttentionCarryover(ctx); err == nil && carryover {
		status = domain.StatusNeedsAttention
	}
	survey := domain.Survey{ID: s.ids.SurveyID(), Name: validation.NormalizeText(name), Location: validation.NormalizeText(location), StartedAt: started.UTC(), Status: status, Version: 1}
	if err := survey.Validate(); err != nil {
		return domain.Survey{}, err
	}
	if err := s.repo.CreateSurvey(ctx, survey); err != nil {
		return domain.Survey{}, err
	}
	return survey, nil
}
func (s *SurveyService) Get(ctx context.Context, id string) (domain.Survey, error) {
	return s.repo.GetSurvey(ctx, id)
}
func (s *SurveyService) IsFresh(survey domain.Survey) bool {
	return clock.IsRecent(s.clock, survey.StartedAt, 365*24*time.Hour)
}
func (s *SurveyService) Label(survey domain.Survey) string { return survey.DisplayLabel() }

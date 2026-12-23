// Package service tem as regras de negócio. Não conhece HTTP nem DynamoDB.
package service

import (
	"context"
	"time"

	"ai-usage-tracker/api/internal/model"
)

// Repository é o que o service precisa do banco. A interface fica aqui, do lado de
// quem usa, para os testes unitários poderem trocar o DynamoDB por um fake.
type Repository interface {
	Save(ctx context.Context, e model.Event) error
	ListByDeveloper(ctx context.Context, developerID string, limit int, nextToken string) (model.EventPage, error)
	ListByMonth(ctx context.Context, developerID string, month time.Time) ([]model.Event, error)
	Ping(ctx context.Context) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func New(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

func (s *Service) Health(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

// Register valida e grava. Se houver erros de validação, nada é gravado.
func (s *Service) Register(ctx context.Context, in model.EventInput) (model.Event, []model.FieldError, error) {
	ev, errs := ValidateEvent(in, s.now())
	if len(errs) > 0 {
		return model.Event{}, errs, nil
	}
	if err := s.repo.Save(ctx, ev); err != nil {
		return model.Event{}, nil, err
	}
	return ev, nil, nil
}

// ListEvents devolve do mais recente para o mais antigo.
func (s *Service) ListEvents(ctx context.Context, developerID string, limit int, nextToken string) (model.EventPage, error) {
	page, err := s.repo.ListByDeveloper(ctx, developerID, limit, nextToken)
	if err != nil {
		return model.EventPage{}, err
	}
	if nextToken == "" && len(page.Items) == 0 {
		return model.EventPage{}, model.ErrNotFound
	}
	return page, nil
}

// CurrentMonth é o mês usado quando ?month= não é informado (UTC).
func (s *Service) CurrentMonth() time.Time {
	now := s.now().UTC()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// MonthlySummary calcula o resumo do mês.
//   - a pessoa tem eventos em outros meses -> resumo zerado (200)
//   - a pessoa não tem evento nenhum       -> model.ErrNotFound (404)
func (s *Service) MonthlySummary(ctx context.Context, developerID string, month time.Time) (model.Summary, error) {
	events, err := s.repo.ListByMonth(ctx, developerID, month)
	if err != nil {
		return model.Summary{}, err
	}
	if len(events) == 0 {
		page, err := s.repo.ListByDeveloper(ctx, developerID, 1, "")
		if err != nil {
			return model.Summary{}, err
		}
		if len(page.Items) == 0 {
			return model.Summary{}, model.ErrNotFound
		}
	}
	return Summarize(developerID, month, events), nil
}

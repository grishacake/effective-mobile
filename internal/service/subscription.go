package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"subscriptions-service/internal/domain"
	"subscriptions-service/internal/repository"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	CalculateTotal(ctx context.Context, req domain.TotalRequest) (int, error)
}

type SubscriptionService struct {
	repo SubscriptionRepository
}

func NewSubscriptionService(repo SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, sub *domain.Subscription) error {
	if err := validateSubscription(sub); err != nil {
		return err
	}

	sub.ID = uuid.New()

	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, userID *uuid.UUID, serviceName *string, limit, offset int) ([]domain.Subscription, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	if offset < 0 {
		offset = 0
	}

	return s.repo.List(ctx, userID, serviceName, limit, offset)
}

func (s *SubscriptionService) Update(ctx context.Context, sub *domain.Subscription) error {
	if err := validateSubscription(sub); err != nil {
		return err
	}

	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) CalculateTotal(ctx context.Context, req domain.TotalRequest) (int, error) {
	if req.From.After(req.To) {
		return 0, errors.New("from date must be before or equal to to date")
	}

	return s.repo.CalculateTotal(ctx, req)
}

func validateSubscription(sub *domain.Subscription) error {
	if strings.TrimSpace(sub.ServiceName) == "" {
		return errors.New("service_name is required")
	}

	if sub.Price <= 0 {
		return errors.New("price must be greater than 0")
	}

	if sub.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}

	if sub.StartDate.IsZero() {
		return errors.New("start_date is required")
	}

	if sub.EndDate != nil && sub.EndDate.Before(sub.StartDate) {
		return fmt.Errorf("end_date can not be before start_date")
	}

	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, repository.ErrNotFound)
}

package services

import (
	"context"

	"github.com/Portugal-vpv/golan/internal/core/domain"
)

type service struct{}

func NewGameService() *service {
	return &service{}
}

func (s *service) Get(ctx context.Context, id string) (*domain.Game, error) { return nil, nil }

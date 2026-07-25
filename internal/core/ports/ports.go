package ports

import (
	"context"

	"github.com/Portugal-vpv/golan/internal/core/domain"
)

type GamesRepository interface {
	Get(ctx context.Context, id string) (domain.Game, error)
	Save(ctx context.Context, game domain.Game) (string, error)
}

type GameService interface {
	Get(ctx context.Context, id string) (domain.Game, error)
	Create(ctx context.Context, name string, size uint, bombs uint) (domain.Game, error)
	Reveal(ctx context.Context, row uint, col uint) (domain.Game, error)
}

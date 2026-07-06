//go:build wireinject

package registry

import (
	"github.com/Kumoichi/typing-game/backend/internal/application"
	"github.com/Kumoichi/typing-game/backend/internal/domain"
	"github.com/Kumoichi/typing-game/backend/internal/handler"
	"github.com/Kumoichi/typing-game/backend/internal/infrastructure/persistence"
	"github.com/google/wire"
	"github.com/jmoiron/sqlx"
)

var repositorySet = wire.NewSet(
	persistence.NewScoreRepository,
	wire.Bind(new(domain.ScoreRepository), new(*persistence.ScoreRepository)),
)

var usecaseSet = wire.NewSet(
	application.NewScoreUseCase,
)

var handlerSet = wire.NewSet(
	handler.New,
)

func NewHandler(db *sqlx.DB) (*handler.Handler, error) {
	wire.Build(repositorySet, usecaseSet, handlerSet)
	return nil, nil
}

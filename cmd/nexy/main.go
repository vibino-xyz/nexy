package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/vibino-xyz/commons/jwtauth"
	"github.com/vibino-xyz/commons/whttp"
	"github.com/vibino-xyz/nexy/internal/core/jwt"
	"github.com/vibino-xyz/nexy/internal/infra/mail"
	"github.com/vibino-xyz/nexy/internal/infra/psql"
	"github.com/vibino-xyz/nexy/internal/interface/api"
	"github.com/vibino-xyz/nexy/internal/usecase/auth"
	"go.uber.org/fx"
)

func main() {
	fx.New(appOptions()).Run()
}

func appOptions() fx.Option {
	return fx.Options(
		fx.Invoke(godotenv.Load),

		fx.Provide(
			psql.NewConnection,
			psql.NewUserRepository,
			psql.NewOrganizationRepository,
			psql.NewInvitationRepository,
			psql.NewRBACRepository,
			psql.NewRefreshTokenRepository,
		),

		fx.Provide(mail.NewLogMailer),

		fx.Provide(jwt.NewService),

		fx.Provide(jwtauth.NewVerifierFromEnv),

		fx.Provide(auth.NewService),

		whttp.DefaultServer(
			whttp.WithControllers(
				api.NewAuthController,
				api.NewOnboardingController,
				api.NewOrganizationController,
			),
		),

		fx.Invoke(seedHook),
	)
}

func seedHook(lc fx.Lifecycle, pool *pgxpool.Pool) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return psql.EnsureSeedData(ctx, pool)
		},
	})
}

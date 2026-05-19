package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/qandoni/golang-sports-club/common/config"
	core_logger "github.com/qandoni/golang-sports-club/common/logger"
	core_pgx_pool "github.com/qandoni/golang-sports-club/common/repository/postgres/pool/pgx"
	core_http_middleware "github.com/qandoni/golang-sports-club/common/transport/http/middleware"
	core_http_server "github.com/qandoni/golang-sports-club/common/transport/http/server"
	"github.com/qandoni/golang-sports-club/users-service/docs"
	_ "github.com/qandoni/golang-sports-club/users-service/docs"
	users_postgres_repository "github.com/qandoni/golang-sports-club/users-service/internal/users/repository/postgres"
	users_service "github.com/qandoni/golang-sports-club/users-service/internal/users/service"
	users_transport_http "github.com/qandoni/golang-sports-club/users-service/internal/users/transport/http"
	"go.uber.org/zap"
)

// @title 		Sportsclub App
// @version 	1.0
// @description Sportsclub users service scheme
// @host 		127.0.0.1:5051
// @BasePath 	/api/v1
func main() {
	cfg := core_config.NewConfigMust()
	time.Local = cfg.TimeZone

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, _ := core_logger.NewLogger(core_logger.NewConfigMust())
	defer logger.Close()

	pool, err := core_pgx_pool.NewPool(ctx, core_pgx_pool.NewConfigMust())
	if err != nil {
		logger.Fatal("db error", zap.Error(err))
	}
	defer pool.Close()

	usersRepo := users_postgres_repository.NewUsersRepository(pool)
	usersSvc := users_service.NewUsersService(usersRepo)
	usersHTTP := users_transport_http.NewUsersHTTPHandler(usersSvc)

	server := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	v1 := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	v1.RegisterRoutes(usersHTTP.Routes()...)

	server.RegisterAPIRouters(v1)

	server.RegisterSwagger()
	server.RegisterSwaggerDocs(docs.SwaggerInfo.ReadDoc())

	if err := server.Run(ctx); err != nil {
		logger.Error("server error", zap.Error(err))
	}
}

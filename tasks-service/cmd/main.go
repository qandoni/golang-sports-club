package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	core_config "github.com/qandoni/golang-sports-club/common/config"
	core_logger "github.com/qandoni/golang-sports-club/common/logger"
	core_pgx_pool "github.com/qandoni/golang-sports-club/common/repository/postgres/pool/pgx"
	core_http_middleware "github.com/qandoni/golang-sports-club/common/transport/http/middleware"
	core_http_server "github.com/qandoni/golang-sports-club/common/transport/http/server"
	"github.com/qandoni/golang-sports-club/tasks-service/docs"
	_ "github.com/qandoni/golang-sports-club/tasks-service/docs"
	tasks_client "github.com/qandoni/golang-sports-club/tasks-service/internal/tasks/client"
	task_postgres_repository "github.com/qandoni/golang-sports-club/tasks-service/internal/tasks/repository/postgres"
	tasks_service "github.com/qandoni/golang-sports-club/tasks-service/internal/tasks/service"
	tasks_transport_http "github.com/qandoni/golang-sports-club/tasks-service/internal/tasks/transport/http"
	"go.uber.org/zap"
)

// @title 		Sportsclub App
// @version 	1.0
// @description Sportsclub tasks service scheme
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

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init app logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	pool, err := core_pgx_pool.NewPool(ctx, core_pgx_pool.NewConfigMust())
	if err != nil {
		logger.Fatal("db error", zap.Error(err))
	}
	defer pool.Close()

	usersBaseURL := os.Getenv("USERS_SERVICE_BASE_URL")
	if usersBaseURL == "" {
		logger.Fatal("USERS_SERVICE_BASE_URL is not set")
	}

	apiVersion := core_http_server.ApiVersion1

	tasksRepo := task_postgres_repository.NewTasksRepository(pool)
	httpClient := &http.Client{Timeout: 5 * time.Second}
	usersClient := tasks_client.NewClient(usersBaseURL, httpClient, string(apiVersion))
	tasksSvc := tasks_service.NewTasksService(tasksRepo, usersClient)
	tasksHTTP := tasks_transport_http.NewTasksHTTPHandler(tasksSvc)

	server := core_http_server.NewHTTPServer(
		core_http_server.NewConfigMust(),
		logger,
		core_http_middleware.CORS(),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	v1 := core_http_server.NewAPIVersionRouter(apiVersion)
	v1.RegisterRoutes(tasksHTTP.Routes()...)

	server.RegisterAPIRouters(v1)

	server.RegisterSwagger()
	server.RegisterSwaggerDocs(docs.SwaggerInfo.ReadDoc())

	if err := server.Run(ctx); err != nil {
		logger.Error("server error", zap.Error(err))
	}
}

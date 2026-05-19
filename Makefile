include .env
export

export PROJECT_ROOT=${shell pwd}

env-up:
	@docker compose up -d tasks-postgres users-postgres tasks-db-forwarder users-db-forwarder

env-down:
	@docker compose down tasks-postgres users-postgres tasks-db-forwarder users-db-forwarder

env-cleanup-tasks:
	@read -p "Очистить данные tasks БД (out/pgdata/tasks)? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down tasks-postgres tasks-db-forwarder && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata/tasks && \
		echo "Данные tasks очищены"; \
	else \
		echo "Очистка tasks отменена"; \
	fi

env-cleanup-users:
	@read -p "Очистить данные users БД (out/pgdata/users)? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down users-postgres users-db-forwarder && \
		sudo rm -rf ${PROJECT_ROOT}/out/pgdata/users && \
		echo "Данные users очищены"; \
	else \
		echo "Очистка users отменена"; \
	fi

env-cleanup: env-cleanup-tasks env-cleanup-users

env-port-forward-tasks:
	@docker compose up -d tasks-db-forwarder

env-port-forward-users:
	@docker compose up -d users-db-forwarder

env-port-close-tasks:
	@docker compose down tasks-db-forwarder

env-port-close-users:
	@docker compose down users-db-forwarder

migrate-create-tasks:
	@if [ -z "$(seq)" ]; then \
		echo "Необходим параметр seq. Пример: make migrate-create-tasks seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm tasks-migrate \
		create -ext sql -dir /migrations -seq "$(seq)"

migrate-up-tasks:
	@docker compose run --rm tasks-migrate \
		-path /migrations \
		-database postgres://${TASKS_DB_USER}:${TASKS_DB_PASSWORD}@tasks-postgres:5432/${TASKS_DB_NAME}?sslmode=disable \
		up

migrate-down-tasks:
	@docker compose run --rm tasks-migrate \
		-path /migrations \
		-database postgres://${TASKS_DB_USER}:${TASKS_DB_PASSWORD}@tasks-postgres:5432/${TASKS_DB_NAME}?sslmode=disable \
		down

migrate-create-users:
	@if [ -z "$(seq)" ]; then \
		echo "Необходим параметр seq. Пример: make migrate-create-users seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm users-migrate \
		create -ext sql -dir /migrations -seq "$(seq)"

migrate-up-users:
	@docker compose run --rm users-migrate \
		-path /migrations \
		-database postgres://${USERS_DB_USER}:${USERS_DB_PASSWORD}@users-postgres:5432/${USERS_DB_NAME}?sslmode=disable \
		up

migrate-down-users:
	@docker compose run --rm users-migrate \
		-path /migrations \
		-database postgres://${USERS_DB_USER}:${USERS_DB_PASSWORD}@users-postgres:5432/${USERS_DB_NAME}?sslmode=disable \
		down

run-tasks:
	@export POSTGRES_HOST=localhost \
	        POSTGRES_USER=${TASKS_DB_USER} \
	        POSTGRES_PASSWORD=${TASKS_DB_PASSWORD} \
	        POSTGRES_DB=${TASKS_DB_NAME} \
			POSTGRES_TIMEOUT=${POSTGRES_TIMEOUT} \
	        POSTGRES_PORT=${TASKS_DB_PORT} \
	        HTTP_ADDR=:${TASKS_HTTP_PORT} \
	        LOGGER_FOLDER=${PROJECT_ROOT}/out/logs/tasks \
			USERS_SERVICE_BASE_URL=http://localhost:${USERS_HTTP_PORT}; \
	cd ${PROJECT_ROOT}/tasks-service && \
	sudo go mod tidy && \
	sudo -E go run ${PROJECT_ROOT}/tasks-service/cmd/main.go

run-users:
	@export POSTGRES_HOST=localhost \
			POSTGRES_USER=${USERS_DB_USER} \
			POSTGRES_PASSWORD=${USERS_DB_PASSWORD} \
	        POSTGRES_DB=${USERS_DB_NAME} \
			POSTGRES_TIMEOUT=${POSTGRES_TIMEOUT} \
	        POSTGRES_PORT=${USERS_DB_PORT} \
	        HTTP_ADDR=:${USERS_HTTP_PORT} \
	        LOGGER_FOLDER=${PROJECT_ROOT}/out/logs/users; \
	cd ${PROJECT_ROOT}/users-service && \
	sudo go mod tidy && \
	sudo -E go run ${PROJECT_ROOT}/users-service/cmd/main.go

deploy-tasks:
	@docker compose up -d --build tasks-service

deploy-users:
	@docker compose up -d --build users-service

undeploy-tasks:
	@docker compose down tasks-service

undeploy-users:
	@docker compose down users-service

logs-cleanup-tasks:
	@read -p "Очистить логи tasks (out/logs/tasks)? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		sudo rm -rf ${PROJECT_ROOT}/out/logs/tasks && \
		echo "Логи tasks очищены"; \
	else \
		echo "Очистка tasks отменена"; \
	fi

logs-cleanup-users:
	@read -p "Очистить логи users (out/logs/users)? [y/N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		sudo rm -rf ${PROJECT_ROOT}/out/logs/users && \
		echo "Логи users очищены"; \
	else \
		echo "Очистка users отменена"; \
	fi

logs-cleanup: logs-cleanup-tasks logs-cleanup-users

swagger-gen-tasks:
	@docker compose run --rm \
		-w /code/tasks-service \
		swagger \
		init \
		-g cmd/main.go \
		-o docs \
		--parseInternal \
		--parseDependency

swagger-gen-users:
	@docker compose run --rm \
		-w /code/users-service \
		swagger \
		init \
		-g cmd/main.go \
		-o docs \
		--parseInternal \
		--parseDependency

test-tasks:
	@echo "Running tests for tasks-service..."
	@cd tasks-service && go test ./... -coverprofile=coverage.out 2>/dev/null || true
	@cd tasks-service && go tool cover -func=coverage.out | tail -1 | awk '{print "Tasks service coverage: " $$3}'

test-users:
	@echo "Running tests for users-service..."
	@cd users-service && go test ./... -coverprofile=coverage.out 2>/dev/null || true
	@cd users-service && go tool cover -func=coverage.out | tail -1 | awk '{print "Users service coverage: " $$3}'
ps:
	@docker compose ps
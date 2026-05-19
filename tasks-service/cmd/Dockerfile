FROM golang:1.25.0-bookworm AS builder
WORKDIR /src
COPY tasks-service/go.mod tasks-service/go.sum ./tasks-service/
COPY common/go.mod common/go.sum ./common/
RUN cd tasks-service && go mod download
COPY . .
WORKDIR /src/tasks-service
RUN CGO_ENABLED=0 go build -o /exe ./cmd/

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /exe /app/exe
ENV PROJECT_ROOT=/app
CMD ["/app/exe"]
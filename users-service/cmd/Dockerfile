FROM golang:1.25.0-bookworm AS builder
WORKDIR /src
COPY users-service/go.mod users-service/go.sum ./users-service/
COPY common/go.mod common/go.sum ./common/
RUN cd users-service && go mod download
COPY . .
WORKDIR /src/users-service
RUN CGO_ENABLED=0 go build -o /exe ./cmd/

FROM alpine:3.23
WORKDIR /app
COPY --from=builder /exe /app/exe
ENV PROJECT_ROOT=/app
CMD ["/app/exe"]
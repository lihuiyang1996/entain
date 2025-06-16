build:
	go build -o entaingo main.go

# Run the app locally (requires local PostgreSQL)
run:
	go run main.go

# Start all services using Docker Compose
up:
	docker-compose up -d --build

# Stop all services
stop:
	docker-compose down -v

# Tail application logs
logs:
	docker-compose logs -f

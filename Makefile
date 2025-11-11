.PHONY: help build build-windows build-linux run docker-up docker-down docker-logs clean

help:
	@echo "Database Sync Application - Make Commands"
	@echo ""
	@echo "Usage:"
	@echo "  make build          - Build untuk OS saat ini"
	@echo "  make build-windows  - Build untuk Windows"
	@echo "  make build-linux    - Build untuk Linux"
	@echo "  make run            - Jalankan aplikasi"
	@echo "  make docker-up      - Start Docker environment"
	@echo "  make docker-down    - Stop Docker environment"
	@echo "  make docker-logs    - Lihat logs aplikasi"
	@echo "  make clean          - Hapus binary dan cache"

build:
	@echo "Building for current OS..."
	go build -o dbsync main.go
	@echo "✅ Build selesai: dbsync"

build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 go build -o dbsync.exe main.go
	@echo "✅ Build selesai: dbsync.exe"

build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o dbsync-linux main.go
	@echo "✅ Build selesai: dbsync-linux"

run:
	@echo "Running application..."
	go run main.go

docker-up:
	@echo "Starting Docker environment..."
	docker-compose up -d
	@echo "✅ Docker services started"
	@echo "Waiting for databases to be ready..."
	@sleep 15
	@echo "✅ Environment ready!"

docker-down:
	@echo "Stopping Docker environment..."
	docker-compose down
	@echo "✅ Docker services stopped"

docker-logs:
	docker-compose logs -f dbsync_app

docker-restart:
	docker-compose restart dbsync_app
	docker-compose logs -f dbsync_app

clean:
	@echo "Cleaning up..."
	rm -f dbsync dbsync.exe dbsync-linux
	go clean -cache
	@echo "✅ Cleanup complete"

test-source:
	@echo "Testing source database..."
	docker exec -it dbsync_source mysql -uroot -ppassword source_db -e "SELECT * FROM users; SELECT * FROM products;"

test-dest:
	@echo "Testing destination database..."
	docker exec -it dbsync_dest mysql -uroot -ppassword dest_db -e "SELECT * FROM users_backup; SELECT * FROM products_backup;"

deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed"
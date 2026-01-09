.PHONY: help build run test clean migrate db-up db-down docker-build docker-run swagger swagger-clean

# 默认目标
help:
	@echo "FamilyMed - 家庭药箱管家"
	@echo ""
	@echo "Usage:"
	@echo "  make build        - 编译项目"
	@echo "  make run          - 运行项目"
	@echo "  make test         - 运行测试"
	@echo "  make clean        - 清理编译文件"
	@echo "  make tidy         - 整理依赖"
	@echo "  make migrate      - 运行数据库迁移"
	@echo "  make db-up        - 启动数据库(Docker)"
	@echo "  make db-down      - 停止数据库"
	@echo "  make docker-build - 构建Docker镜像"
	@echo "  make docker-run   - 运行Docker容器"
	@echo "  make swagger      - 生成Swagger文档"
	@echo "  make swagger-clean - 清理Swagger文档"

# 编译项目
build:
	@echo "Building..."
	@go build -o bin/familymed cmd/api/main.go

# 运行项目
run:
	@echo "Running..."
	@go run cmd/api/main.go

# 运行测试
test:
	@echo "Testing..."
	@go test -v ./...

# 清理编译文件
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@go clean

# 整理依赖
tidy:
	@echo "Tidying dependencies..."
	@go mod tidy

# 下载依赖
deps:
	@echo "Downloading dependencies..."
	@go mod download

# 运行数据库迁移
migrate:
	@echo "Running migrations..."
	@mysql -u root -p familymed < scripts/db/migrations/001_create_users_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/002_create_families_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/003_create_family_users_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/004_create_family_members_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/005_create_medicines_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/006_create_user_medicines_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/007_create_locations_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/008_create_reminders_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/009_create_medication_records_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/010_create_health_records_table.sql
	@mysql -u root -p familymed < scripts/db/migrations/011_create_ai_conversations_table.sql

# 启动数据库(Docker Compose)
db-up:
	@echo "Starting database..."
	@docker-compose up -d mysql redis

# 停止数据库
db-down:
	@echo "Stopping database..."
	@docker-compose down

# 构建Docker镜像
docker-build:
	@echo "Building Docker image..."
	@docker build -t familymed:latest .

# 运行Docker容器
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8080:8080 familymed:latest

# 生成Swagger文档
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/api/main.go -o docs
	@echo "Swagger docs generated successfully!"
	@echo "Access Swagger UI at: http://localhost:8080/swagger/index.html"

# 清理Swagger文档
swagger-clean:
	@echo "Cleaning Swagger docs..."
	@rm -rf docs/docs.go docs/swagger.json docs/swagger.yaml
	@echo "Swagger docs cleaned!"

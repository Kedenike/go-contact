.PHONY: help
.DEFAULT_GOAL := help

# OS detection
ifeq ($(OS),Windows_NT)
    DETECTED_OS := Windows
    SHELL := powershell.exe
    .SHELLFLAGS := -NoProfile -Command
else
    DETECTED_OS := $(shell uname -s)
endif

help: ## Show this help message
	@echo "=== Location Cluster Map Backend - Makefile ==="
	@echo ""
	@echo "🚀 クイックスタート:"
	@echo "  1. make setup          # 初回セットアップ"
	@echo "  2. make dev            # 開発環境起動"
	@echo "  3. make test-api       # APIテスト実行"
	@echo ""
	@echo "📋 利用可能なコマンド:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# ============================================
# Setup commands
# ============================================
setup: ## Setup development environment
	@echo "=== 開発環境セットアップ ==="
	@echo "検出されたOS: $(DETECTED_OS)"
	@echo ""
	$(MAKE) check-dependencies
	$(MAKE) install-dependencies
	$(MAKE) setup-env
	$(MAKE) deps
	@echo ""
	@echo "=== セットアップ完了 ==="
	@echo "次のステップ:"
	@echo "  1. make dev            # 開発環境起動"
	@echo "  2. make test-api       # APIテスト実行"

setup-env: ## Setup .env file from .env.sample
	@echo "=== 環境変数ファイルのセットアップ ==="
	@if [ ! -f .env ]; then \
		echo "📝 .envファイルを作成しています..."; \
		cp .env.sample .env; \
		echo "✅ .envファイルを作成しました"; \
		echo ""; \
		echo "⚠️  必要に応じて.envファイルを編集してください"; \
	else \
		echo "✅ .envファイルは既に存在します"; \
	fi

check-dependencies: ## Check required dependencies
	@echo "=== 依存関係チェック ==="
ifeq ($(DETECTED_OS),Darwin)
	@echo "macOS環境を検出しました"
	@command -v go >/dev/null 2>&1 || { echo "❌ Go が見つかりません"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "❌ Docker が見つかりません"; exit 1; }
	@command -v aws >/dev/null 2>&1 || { echo "⚠️  AWS CLI が見つかりません（インストールします）"; }
	@command -v sam >/dev/null 2>&1 || { echo "⚠️  SAM CLI が見つかりません（インストールします）"; }
	@command -v jq >/dev/null 2>&1 || { echo "⚠️  jq が見つかりません（インストールします）"; }
	@echo "✅ Go: $$(go version)"
	@echo "✅ Docker: $$(docker --version)"
else ifeq ($(DETECTED_OS),Linux)
	@echo "Linux環境を検出しました"
	@command -v go >/dev/null 2>&1 || { echo "❌ Go が見つかりません"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "❌ Docker が見つかりません"; exit 1; }
	@echo "✅ Go: $$(go version)"
	@echo "✅ Docker: $$(docker --version)"
else ifeq ($(DETECTED_OS),Windows)
	@echo "Windows環境を検出しました"
	@where go >nul 2>&1 || (echo "❌ Go が見つかりません" && exit 1)
	@where docker >nul 2>&1 || (echo "❌ Docker が見つかりません" && exit 1)
	@go version
	@docker --version
endif

install-dependencies: ## Install missing dependencies
	@echo "=== 依存関係インストール ==="
ifeq ($(DETECTED_OS),Darwin)
	@echo "Homebrewを使用してインストールします..."
	@command -v brew >/dev/null 2>&1 || { echo "❌ Homebrew が見つかりません。https://brew.sh からインストールしてください"; exit 1; }
	@command -v aws >/dev/null 2>&1 || { echo "AWS CLI をインストール中..."; brew install awscli; }
	@command -v sam >/dev/null 2>&1 || { echo "SAM CLI をインストール中..."; brew install aws-sam-cli; }
	@command -v jq >/dev/null 2>&1 || { echo "jq をインストール中..."; brew install jq; }
	@echo "✅ 依存関係のインストール完了"
else ifeq ($(DETECTED_OS),Linux)
	@echo "パッケージマネージャーを使用してインストールします..."
	@echo "⚠️  Linux環境では手動でインストールしてください:"
	@echo "  - AWS CLI: https://aws.amazon.com/cli/"
	@echo "  - SAM CLI: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html"
	@echo "  - jq: apt-get install jq または yum install jq"
else ifeq ($(DETECTED_OS),Windows)
	@echo "Windowsでは以下のツールを手動でインストールしてください:"
	@echo "  1. AWS CLI: https://aws.amazon.com/cli/"
	@echo "  2. SAM CLI: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html"
	@echo "  3. jq: https://jqlang.github.io/jq/download/"
	@echo ""
	@echo "または Chocolatey を使用:"
	@echo "  choco install awscli aws-sam-cli jq"
endif

deps: ## Download dependencies
	go mod download
	go mod tidy

# ============================================
# Development commands
# ============================================
dev: ## Start development environment
	@echo "=== 開発環境を起動 ==="
	$(MAKE) local-setup
	@echo ""
	@echo "=== 起動完了 ==="
	@echo "✅ DynamoDB Local: http://localhost:8000"
	@echo "✅ DynamoDB Admin UI: http://localhost:8001"
	@echo ""
	@echo "次のステップ:"
	@echo "  別ターミナルで: make server"
	@echo "  APIテスト: make test-api"

local-setup: ## Setup local DynamoDB with Admin UI
	@echo "=== DynamoDB Local セットアップ ==="
	@if docker ps | grep -q dynamodb-local; then \
		echo "✅ DynamoDBは既に起動しています"; \
	elif docker ps -a | grep -q dynamodb-local; then \
		echo "既存のコンテナを起動..."; \
		docker start dynamodb-local dynamodb-admin 2>/dev/null || true; \
	else \
		echo "新規コンテナを作成..."; \
		docker-compose up -d; \
	fi
	@echo "起動を待機中..."
	@sleep 5
	@TABLES=$$(AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy AWS_REGION=ap-northeast-1 aws dynamodb list-tables --endpoint-url http://localhost:8000 --output text 2>/dev/null || echo ""); \
	if echo "$$TABLES" | grep -q "dev-contacts"; then \
		echo "✅ テーブルは既に存在します"; \
	else \
		echo "テーブルを作成..."; \
		$(MAKE) create-tables; \
	fi
	$(MAKE) build
	@echo "✅ セットアップ完了"

create-tables: ## Create DynamoDB tables
	@AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy AWS_REGION=ap-northeast-1 \
	aws dynamodb create-table --table-name dev-contacts \
		--attribute-definitions AttributeName=id,AttributeType=S \
		--key-schema AttributeName=id,KeyType=HASH \
		--billing-mode PAY_PER_REQUEST \
		--endpoint-url http://localhost:8000 2>/dev/null || echo "⚠️  テーブルは既に存在します"

stop: ## Stop development environment
	@echo "=== 開発環境を停止 ==="
	@command -v lsof >/dev/null 2>&1 && lsof -ti:3003 | xargs kill -9 2>/dev/null || true
	docker-compose down
	@echo "✅ 停止完了"

clean: ## Clean all data and containers
	@echo "=== 環境をクリーンアップ ==="
	@echo "⚠️  すべてのデータが削除されます。続行しますか? [y/N]"
	@read -r response; \
	if [ "$$response" = "y" ] || [ "$$response" = "Y" ]; then \
		$(MAKE) stop; \
		rm -rf data/dynamodb; \
		rm -f cmd/lambda/contacts/bootstrap cmd/lambda/contacts/contacts.zip; \
		docker system prune -f; \
		echo "✅ クリーンアップ完了"; \
	else \
		echo "❌ キャンセルしました"; \
	fi

# ============================================
# Build commands
# ============================================
build: ## Build Lambda function
	@echo "=== Lambda関数をビルド ==="
	cd cmd/lambda/contacts && GOOS=linux GOARCH=amd64 go build -tags=lambda.norpc -o bootstrap main.go
	@echo "✅ ビルド完了"

package: build ## Create deployment package
	@echo "=== デプロイパッケージを作成 ==="
	cd cmd/lambda/contacts && zip contacts.zip bootstrap
	@echo "✅ パッケージ作成完了"

# ============================================
# Server commands
# ============================================
server: ## Start SAM Local API server
	@echo "=== APIサーバーを起動 ==="
	@command -v lsof >/dev/null 2>&1 && lsof -ti:3003 | xargs kill -9 2>/dev/null || true
	@echo "✅ ポート3003をクリーンアップ"
	sam local start-api --port 3003

# ============================================
# Test commands
# ============================================
test: ## Run Go tests
	go test ./...

test-api: ## Test API endpoints
	@echo "=== APIテスト ==="
	@echo ""
	@echo "📧 1. お問い合わせ作成 (POST /contacts)"
	@RESPONSE=$$(curl -s --max-time 10 -X POST http://localhost:3003/contacts \
		-H "Content-Type: application/json" \
		-d '{"name":"山田太郎","email":"yamada@example.com","message":"テストです"}'); \
	if [ -z "$$RESPONSE" ]; then \
		echo '{"error":"レスポンスが空です"}'; \
	else \
		echo "$$RESPONSE" | jq '{id,name,email,created_at}'; \
	fi
	@sleep 1
	@echo ""
	@echo "📧 2. お問い合わせ一覧取得 (GET /contacts)"
	@curl -s http://localhost:3003/contacts | jq 'length'
	@sleep 1
	@echo ""
	@echo "📧 3. 個別お問い合わせ取得 (GET /contacts/{id})"
	@ID=$$(curl -s http://localhost:3003/contacts | jq -r '.[0].id'); \
	if [ -n "$$ID" ] && [ "$$ID" != "null" ]; then \
		curl -s "http://localhost:3003/contacts/$$ID" | jq '{id,name,email,created_at}'; \
	else \
		echo '{"error":"お問い合わせが見つかりません"}'; \
	fi
	@echo ""
	@echo "✅ APIテスト完了"

# ============================================
# Code quality commands
# ============================================
lint: ## Run linter
	@test -f /opt/homebrew/bin/golangci-lint || command -v golangci-lint >/dev/null 2>&1 || { echo "❌ golangci-lint が見つかりません"; exit 1; }
	@export PATH="/opt/homebrew/bin:$$PATH" && golangci-lint run ./...

fmt: ## Format code
	@echo "=== コードフォーマット ==="
	gofmt -s -w .
	@command -v goimports >/dev/null 2>&1 && goimports -w . || echo "⚠️  goimports が見つかりません"
	@echo "✅ フォーマット完了"

fmt-check: ## Check code format
	@echo "=== フォーマットチェック ==="
	@test -z "$$(gofmt -l .)" || (echo "❌ フォーマットされていないファイル:"; gofmt -l .; exit 1)
	@echo "✅ すべてフォーマット済み"

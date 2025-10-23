# Contacts API Backend

**AWS Lambda + DynamoDB** を使用したお問い合わせAPIのサーバーレスバックエンド（クリーンアーキテクチャ実装）

## 🚀 クイックスタート

### 前提条件

-   [Go 1.22+](https://go.dev/dl/)
-   [Docker Desktop](https://www.docker.com/products/docker-desktop/)

### セットアップ（2 ステップ）

```bash
# 1. 依存関係を自動インストール & .envファイルを自動生成
make setup

# 2. 開発環境を起動（これだけでOK！）
make dev
```

**📝 .envファイルについて:**
- `make setup` で自動的に `.env.sample` から `.env` が作成されます
- デフォルト設定でもすぐに開発を開始できます（SQLite + モックメール）
- 本番環境では `.env` ファイルを編集して以下を設定：
  - `USE_DYNAMODB=true` でDynamoDBに切り替え
  - `SMTP_HOST` などを設定して実メール送信を有効化

### 開発サーバーを起動

```bash
# 別ターミナルで実行
make server
```

### API テスト

```bash
make test-api
```

### データ確認

```bash
# DynamoDB Admin UIで確認
open http://localhost:8001

# APIで確認
curl http://localhost:3003/contacts | jq
```

### 環境設定

`.env`ファイルで以下の設定をカスタマイズできます：

#### **データベース切り替え**
```bash
# SQLite（開発環境・デフォルト）
USE_DYNAMODB=false
SQLITE_DB_PATH=/tmp/contacts.db

# DynamoDB（本番環境）
USE_DYNAMODB=true
CONTACTS_TABLE=dev-contacts
AWS_ENDPOINT_URL=http://localhost:8000
```

#### **メール送信設定**
```bash
# モックメール（開発環境・デフォルト）
SMTP_HOST=

# 実メール送信（本番環境）
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=noreply@example.com
SMTP_TO=admin@example.com
```

### その他のコマンド

```bash
# 環境停止
make stop

# 完全クリーンアップ（データ削除）
make clean

# ビルドのみ
make build

# コード品質チェック
make lint
make fmt
```

### 手動で API テスト

```bash
# お問い合わせ作成
curl -X POST http://localhost:3003/contacts \
  -H "Content-Type: application/json" \
  -d '{"name":"山田太郎","email":"yamada@example.com","message":"お問い合わせ内容"}'

# お問い合わせ一覧取得
curl http://localhost:3003/contacts | jq

# 個別取得
curl http://localhost:3003/contacts/{id} | jq
```

---

## 📋 アーキテクチャ

### 技術スタック

-   **言語**: [Go](https://go.dev/) 1.22+
-   **実行環境**: AWS Lambda (provided.al2023)
-   **データベース**: Amazon DynamoDB or SQLite
-   **API**: API Gateway (REST API)
-   **ローカル開発**: AWS SAM Local
-   **アーキテクチャパターン**: クリーンアーキテクチャ（ヘキサゴナルアーキテクチャ）

### 主要ライブラリ

-   [aws-lambda-go](https://github.com/aws/aws-lambda-go) - Lambda 実行環境
-   [aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2) - AWS SDK
-   [google/uuid](https://github.com/google/uuid) - UUID 生成

## 📁 プロジェクト構成（クリーンアーキテクチャ）

```
├── cmd/
│   ├── lambda/contacts/                # Lambda関数（エントリーポイント）
│   │   └── main.go
│   └── server/                         # Ginサーバー（開発用）
│       └── main.go
├── internal/
│   ├── domain/                         # ドメイン層（ビジネスルール）
│   │   ├── entities/                   # エンティティ
│   │   │   ├── contact.go
│   │   │   └── errors.go
│   │   └── services/                   # ドメインサービス
│   │
│   ├── usecases/                       # ユースケース層（アプリケーションロジック）
│   │   └── contact_usecase.go
│   │
│   ├── interfaces/                     # インターフェース層（入出力の変換）
│   │   ├── controllers/                # コントローラー（入力処理）
│   │   │   └── contact_controller.go
│   │   ├── presenters/                 # プレゼンター（出力整形）
│   │   │   ├── contact_presenter.go
│   │   │   └── response.go
│   │   └── repositories/               # リポジトリインターフェース
│   │       └── contact_repository.go
│   │
│   └── infrastructure/                 # インフラ層（外部依存の実装）
│       ├── common/                     # 共通インフラ
│       │   ├── logger.go
│       │   ├── request_id.go
│       │   └── response.go
│       ├── config/                     # 設定管理
│       │   └── config.go
│       ├── di/                         # 依存性注入
│       │   └── container.go
│       ├── persistence/                # データ永続化
│       │   ├── factory.go
│       │   ├── dynamodb/
│       │   │   ├── client.go
│       │   │   └── contact_repository.go
│       │   └── sqlite/
│       │       └── contact_repository.go
│       ├── email/                      # メール送信
│       │   ├── email_service.go
│       │   └── factory.go
│       └── http/                       # HTTPルーティング
│           ├── gin_router.go           # Ginルーター
│           └── lambda_adapter.go       # Lambdaアダプター
├── template.yaml                        # SAM テンプレート
├── Makefile                            # 開発コマンド
└── README.md                           # このファイル
```
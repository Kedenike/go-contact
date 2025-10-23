package persistence

import (
	"context"
	"database/sql"

	"go-contact/internal/infrastructure/common"
	"go-contact/internal/infrastructure/config"
	"go-contact/internal/infrastructure/persistence/dynamodb"
	"go-contact/internal/infrastructure/persistence/sqlite"
	"go-contact/internal/interfaces/repositories"

	_ "github.com/mattn/go-sqlite3"
)

// NewContactRepository は設定に基づいてリポジトリを作成
func NewContactRepository(ctx context.Context, cfg *config.Config, logger *common.Logger) (repositories.ContactRepository, error) {
	if cfg.UseDynamoDB {
		logger.InfoContext(ctx, "Using DynamoDB", "table", cfg.ContactsTable)
		client, err := dynamodb.NewClient(ctx)
		if err != nil {
			logger.LogError(ctx, err, "Failed to create DynamoDB client")
			return nil, err
		}
		return dynamodb.NewContactRepository(client, cfg.ContactsTable), nil
	}

	// SQLite
	logger.InfoContext(ctx, "Using SQLite", "path", cfg.SQLiteDBPath)
	db, err := sql.Open("sqlite3", cfg.SQLiteDBPath)
	if err != nil {
		logger.LogError(ctx, err, "Failed to open SQLite database")
		return nil, err
	}

	return sqlite.NewContactRepository(db), nil
}

package sqlite

import (
	"context"
	"database/sql"
	"go-contact/internal/domain/entities"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

// ContactRepository はSQLiteを使用したお問い合わせリポジトリの実装
type ContactRepository struct {
	db *sql.DB
}

// NewContactRepository は新しいContactRepositoryを作成
func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{db: db}
}

// InitTable はテーブルを初期化
func (r *ContactRepository) InitTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS contacts (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL,
			message TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)
	`
	_, err := r.db.ExecContext(ctx, query)
	return err
}

// Save はお問い合わせを保存
func (r *ContactRepository) Save(ctx context.Context, contact *entities.Contact) error {
	// IDが未設定の場合は生成
	if contact.ID == "" {
		contact.ID = uuid.New().String()
	}

	query := `
		INSERT INTO contacts (id, name, email, message, created_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		contact.ID,
		contact.Name,
		contact.Email,
		contact.Message,
		contact.CreatedAt,
	)
	return err
}

// FindByID はIDでお問い合わせを取得
func (r *ContactRepository) FindByID(ctx context.Context, id string) (*entities.Contact, error) {
	query := `
		SELECT id, name, email, message, created_at
		FROM contacts
		WHERE id = ?
	`
	
	var contact entities.Contact
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&contact.ID,
		&contact.Name,
		&contact.Email,
		&contact.Message,
		&contact.CreatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, entities.ErrContactNotFound
	}
	if err != nil {
		return nil, err
	}
	
	return &contact, nil
}

// FindAll はすべてのお問い合わせを取得
func (r *ContactRepository) FindAll(ctx context.Context) ([]*entities.Contact, error) {
	query := `
		SELECT id, name, email, message, created_at
		FROM contacts
		ORDER BY created_at DESC
	`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var contacts []*entities.Contact
	for rows.Next() {
		var contact entities.Contact
		err := rows.Scan(
			&contact.ID,
			&contact.Name,
			&contact.Email,
			&contact.Message,
			&contact.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		contacts = append(contacts, &contact)
	}
	
	return contacts, rows.Err()
}

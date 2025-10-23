package repositories

import (
	"context"
	"go-contact/internal/domain/entities"
)

// ContactRepository はお問い合わせリポジトリのインターフェース
// ドメイン層が定義し、インフラ層が実装する（依存性逆転の原則）
type ContactRepository interface {
	// Save はお問い合わせを保存
	Save(ctx context.Context, contact *entities.Contact) error
	
	// FindByID はIDでお問い合わせを取得
	FindByID(ctx context.Context, id string) (*entities.Contact, error)
	
	// FindAll はすべてのお問い合わせを取得
	FindAll(ctx context.Context) ([]*entities.Contact, error)
}

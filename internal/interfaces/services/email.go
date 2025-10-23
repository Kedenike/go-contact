package services

import (
	"context"
	"go-contact/internal/domain/entities"
)

// EmailService はメール送信サービスのインターフェース
// ユースケース層がこのインターフェースに依存し、インフラ層が実装を提供する
type EmailService interface {
	SendContactNotification(ctx context.Context, contact *entities.Contact) error
}

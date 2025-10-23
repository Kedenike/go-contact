package usecases

import (
	"context"
	"go-contact/internal/domain/entities"
	"go-contact/internal/interfaces/repositories"
	"go-contact/internal/interfaces/services"
)

// ContactUsecase はお問い合わせのユースケース
// アプリケーション層のビジネスロジックを実装
type ContactUsecase struct {
	contactRepo  repositories.ContactRepository
	emailService services.EmailService
}

// NewContactUsecase は新しいContactUsecaseを作成
func NewContactUsecase(
	contactRepo repositories.ContactRepository,
	emailService services.EmailService,
) *ContactUsecase {
	return &ContactUsecase{
		contactRepo:  contactRepo,
		emailService: emailService,
	}
}

// CreateContactInput はお問い合わせ作成の入力
type CreateContactInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

// ContactOutput はお問い合わせの出力
type ContactOutput struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
}

// CreateContact はお問い合わせを作成
func (u *ContactUsecase) CreateContact(ctx context.Context, input CreateContactInput) (*ContactOutput, error) {
	// 1. エンティティを作成
	contact := entities.NewContact(input.Name, input.Email, input.Message)

	// 2. ビジネスルールの検証
	if err := contact.Validate(); err != nil {
		return nil, err
	}

	// 3. リポジトリに保存
	if err := u.contactRepo.Save(ctx, contact); err != nil {
		return nil, err
	}

	// 4. メール通知を送信（非同期処理が望ましいが、シンプルに同期処理）
	// エラーが発生してもお問い合わせ自体は成功とする
	if err := u.emailService.SendContactNotification(ctx, contact); err != nil {
		// ログ出力のみ（実際にはロガーを使用すべき）
		// エラーを返さずに続行
		_ = err
	}

	// 5. 出力に変換
	return toContactOutput(contact), nil
}

// GetContact はIDでお問い合わせを取得
func (u *ContactUsecase) GetContact(ctx context.Context, id string) (*ContactOutput, error) {
	contact, err := u.contactRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toContactOutput(contact), nil
}

// ListContacts はすべてのお問い合わせを取得
func (u *ContactUsecase) ListContacts(ctx context.Context) ([]*ContactOutput, error) {
	contacts, err := u.contactRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	outputs := make([]*ContactOutput, len(contacts))
	for i, contact := range contacts {
		outputs[i] = toContactOutput(contact)
	}
	return outputs, nil
}

// toContactOutput はエンティティを出力に変換
func toContactOutput(contact *entities.Contact) *ContactOutput {
	return &ContactOutput{
		ID:        contact.ID,
		Name:      contact.Name,
		Email:     contact.Email,
		Message:   contact.Message,
		CreatedAt: contact.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

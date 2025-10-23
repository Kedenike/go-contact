package controllers

import (
	"context"
	"encoding/json"
	"errors"

	"go-contact/internal/domain/entities"
	"go-contact/internal/interfaces/presenters"
	"go-contact/internal/usecases"
)

// ContactController はプレゼンテーション層のコントローラー
// HTTPリクエストの制御とユースケースの呼び出しを担当
type ContactController struct {
	usecase   *usecases.ContactUsecase
	presenter presenters.ContactPresenter
}

// NewContactController は新しいContactControllerを作成
func NewContactController(usecase *usecases.ContactUsecase, presenter presenters.ContactPresenter) *ContactController {
	return &ContactController{
		usecase:   usecase,
		presenter: presenter,
	}
}

// CreateContact はお問い合わせ作成を制御
func (c *ContactController) CreateContact(ctx context.Context, requestBody string) (*presenters.HTTPResponse, error) {
	// 1. リクエスト解析
	var input usecases.CreateContactInput
	if err := json.Unmarshal([]byte(requestBody), &input); err != nil {
		return c.presenter.PresentError("Invalid request body", 400), nil
	}

	// 2. ユースケース実行
	output, err := c.usecase.CreateContact(ctx, input)
	if err != nil {
		// バリデーションエラーの場合は400を返す
		if isValidationError(err) {
			return c.presenter.PresentError(err.Error(), 400), nil
		}
		return c.presenter.PresentError(err.Error(), 500), nil
	}

	// 3. レスポンス生成
	return c.presenter.PresentContactCreated(output), nil
}

// GetContact はお問い合わせ取得を制御
func (c *ContactController) GetContact(ctx context.Context, id string) (*presenters.HTTPResponse, error) {
	output, err := c.usecase.GetContact(ctx, id)
	if err != nil {
		// errors.Is()を使った型安全なエラー比較
		if errors.Is(err, entities.ErrContactNotFound) {
			return c.presenter.PresentError("Contact not found", 404), nil
		}
		return c.presenter.PresentError(err.Error(), 500), nil
	}

	return c.presenter.PresentContact(output), nil
}

// ListContacts はお問い合わせ一覧取得を制御
func (c *ContactController) ListContacts(ctx context.Context) (*presenters.HTTPResponse, error) {
	outputs, err := c.usecase.ListContacts(ctx)
	if err != nil {
		return c.presenter.PresentError(err.Error(), 500), nil
	}

	return c.presenter.PresentContactList(outputs), nil
}

// isValidationError はバリデーションエラーかどうかを判定
func isValidationError(err error) bool {
	// errors.Is()を使った型安全なエラー比較
	return errors.Is(err, entities.ErrInvalidContactName) ||
		errors.Is(err, entities.ErrInvalidContactEmail) ||
		errors.Is(err, entities.ErrInvalidContactEmailFormat) ||
		errors.Is(err, entities.ErrInvalidContactMessage)
}

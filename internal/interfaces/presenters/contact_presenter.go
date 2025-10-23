package presenters

import (
	"go-contact/internal/usecases"
)

// ContactPresenter はプレゼンテーション層のインターフェース
// フレームワーク非依存の抽象的なレスポンスを返す
type ContactPresenter interface {
	PresentContact(output *usecases.ContactOutput) *HTTPResponse
	PresentContactList(outputs []*usecases.ContactOutput) *HTTPResponse
	PresentContactCreated(output *usecases.ContactOutput) *HTTPResponse
	PresentError(message string, statusCode int) *HTTPResponse
}

// DefaultContactPresenter はデフォルトのプレゼンター実装
// フレームワーク非依存の抽象的なレスポンスを返す
type DefaultContactPresenter struct{}

// NewDefaultContactPresenter は新しいDefaultContactPresenterを作成
func NewDefaultContactPresenter() *DefaultContactPresenter {
	return &DefaultContactPresenter{}
}

// PresentContact はお問い合わせ詳細を表示
func (p *DefaultContactPresenter) PresentContact(output *usecases.ContactOutput) *HTTPResponse {
	return NewHTTPResponse(200, output)
}

// PresentContactList はお問い合わせ一覧を表示
func (p *DefaultContactPresenter) PresentContactList(outputs []*usecases.ContactOutput) *HTTPResponse {
	return NewHTTPResponse(200, outputs)
}

// PresentContactCreated はお問い合わせ作成成功を表示
func (p *DefaultContactPresenter) PresentContactCreated(output *usecases.ContactOutput) *HTTPResponse {
	return NewHTTPResponse(201, output)
}

// PresentError はエラーを表示
func (p *DefaultContactPresenter) PresentError(message string, statusCode int) *HTTPResponse {
	return NewErrorResponse(statusCode, message)
}

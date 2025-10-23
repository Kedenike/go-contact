package entities

import "errors"

// ドメインエラー定義
var (
	ErrInvalidContactName        = errors.New("contact name is required")
	ErrInvalidContactEmail       = errors.New("contact email is required")
	ErrInvalidContactEmailFormat = errors.New("contact email format is invalid")
	ErrInvalidContactMessage     = errors.New("contact message is required")
	ErrContactNotFound           = errors.New("contact not found")
)

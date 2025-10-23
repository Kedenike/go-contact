package entities

import (
	"regexp"
	"time"
)

// Contact はお問い合わせエンティティ
// ドメインの中核となるビジネスルールを持つ
type Contact struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// NewContact は新しいお問い合わせエンティティを作成
func NewContact(name, email, message string) *Contact {
	return &Contact{
		Name:      name,
		Email:     email,
		Message:   message,
		CreatedAt: time.Now(),
	}
}

// Validate はビジネスルールの検証
func (c *Contact) Validate() error {
	if c.Name == "" {
		return ErrInvalidContactName
	}
	if c.Email == "" {
		return ErrInvalidContactEmail
	}
	if !isValidEmail(c.Email) {
		return ErrInvalidContactEmailFormat
	}
	if c.Message == "" {
		return ErrInvalidContactMessage
	}
	return nil
}

// isValidEmail はメールアドレスの形式を検証
func isValidEmail(email string) bool {
	// RFC 5322準拠の簡易的なメールアドレス検証
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

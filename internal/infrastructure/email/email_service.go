package email

import (
	"context"
	"fmt"
	"go-contact/internal/domain/entities"

	"github.com/wneessen/go-mail"
)

// SMTPEmailService はSMTPを使用したメール送信サービスの実装
type SMTPEmailService struct {
	host     string
	port     int
	username string
	password string
	from     string
	to       string
}

// SMTPConfig はSMTP設定
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	To       string
}

// NewSMTPEmailService は新しいSMTPEmailServiceを作成
func NewSMTPEmailService(config SMTPConfig) *SMTPEmailService {
	return &SMTPEmailService{
		host:     config.Host,
		port:     config.Port,
		username: config.Username,
		password: config.Password,
		from:     config.From,
		to:       config.To,
	}
}

// SendContactNotification はお問い合わせ通知メールを送信
func (s *SMTPEmailService) SendContactNotification(ctx context.Context, contact *entities.Contact) error {
	// メールメッセージを作成
	m := mail.NewMsg()
	if err := m.From(s.from); err != nil {
		return fmt.Errorf("failed to set from address: %w", err)
	}
	if err := m.To(s.to); err != nil {
		return fmt.Errorf("failed to set to address: %w", err)
	}

	// 件名と本文を設定
	m.Subject(fmt.Sprintf("【お問い合わせ】%s様より", contact.Name))

	body := fmt.Sprintf(`
	お問い合わせを受け付けました。

	■ お名前
	%s

	■ メールアドレス
	%s

	■ お問い合わせ内容
	%s

	■ 受付日時
	%s
	`, contact.Name, contact.Email, contact.Message, contact.CreatedAt.Format("2006-01-02 15:04:05"))

	m.SetBodyString(mail.TypeTextPlain, body)

	// SMTPクライアントを作成して送信
	client, err := mail.NewClient(s.host,
		mail.WithPort(s.port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(s.username),
		mail.WithPassword(s.password),
	)
	if err != nil {
		return fmt.Errorf("failed to create mail client: %w", err)
	}

	if err := client.DialAndSendWithContext(ctx, m); err != nil {
		return fmt.Errorf("failed to send mail: %w", err)
	}

	return nil
}

// MockEmailService はテスト用のモックメール送信サービス
type MockEmailService struct{}

// NewMockEmailService は新しいMockEmailServiceを作成
func NewMockEmailService() *MockEmailService {
	return &MockEmailService{}
}

// SendContactNotification はメール送信をシミュレート（実際には送信しない）
func (m *MockEmailService) SendContactNotification(ctx context.Context, contact *entities.Contact) error {
	// ログ出力のみ（実際のメール送信は行わない）
	fmt.Printf("[Mock Email] Contact notification sent for: %s (%s)\n", contact.Name, contact.Email)
	return nil
}

package email

import (
	"context"

	"go-contact/internal/infrastructure/common"
	"go-contact/internal/infrastructure/config"
	"go-contact/internal/interfaces/services"
)

// NewEmailService は設定に基づいてメールサービスを作成
func NewEmailService(ctx context.Context, cfg *config.Config, logger *common.Logger) services.EmailService {
	if cfg.SMTPHost == "" {
		logger.WarnContext(ctx, "⚠️  SMTP_HOST not configured. Using mock email service (emails will not be sent).")
		return NewMockEmailService()
	}

	// SMTP設定の検証
	if cfg.SMTPFrom == "" || cfg.SMTPTo == "" {
		logger.WarnContext(ctx, "⚠️  SMTP_FROM or SMTP_TO not configured. Using mock email service.")
		return NewMockEmailService()
	}

	logger.InfoContext(ctx, "Using SMTP email service", "host", cfg.SMTPHost, "from", cfg.SMTPFrom, "to", cfg.SMTPTo)
	return NewSMTPEmailService(SMTPConfig{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
		To:       cfg.SMTPTo,
	})
}

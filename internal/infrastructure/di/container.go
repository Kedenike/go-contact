package di

import (
	"context"

	"go-contact/internal/infrastructure/common"
	"go-contact/internal/infrastructure/config"
	"go-contact/internal/infrastructure/email"
	"go-contact/internal/infrastructure/persistence"
	"go-contact/internal/interfaces/controllers"
	"go-contact/internal/interfaces/presenters"
	"go-contact/internal/usecases"
)

// Container は依存性注入コンテナ
// Composition Root パターン
type Container struct {
	Config            *config.Config
	Logger            *common.Logger
	ContactController *controllers.ContactController
}

// NewContainer は新しいContainerを作成
// アプリケーション全体の依存性を初期化
func NewContainer(ctx context.Context) (*Container, error) {
	// 1. 設定の読み込み
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	// 2. ロガーの初期化
	logger := common.NewLogger()

	// 3. リポジトリの初期化
	contactRepo, err := persistence.NewContactRepository(ctx, cfg, logger)
	if err != nil {
		return nil, err
	}

	// 4. メールサービスの初期化
	emailService := email.NewEmailService(ctx, cfg, logger)

	// 5. ユースケースの初期化
	contactUsecase := usecases.NewContactUsecase(contactRepo, emailService)

	// 6. Presenter と Controller の初期化
	presenter := presenters.NewDefaultContactPresenter()
	contactController := controllers.NewContactController(contactUsecase, presenter)

	return &Container{
		Config:            cfg,
		Logger:            logger,
		ContactController: contactController,
	}, nil
}

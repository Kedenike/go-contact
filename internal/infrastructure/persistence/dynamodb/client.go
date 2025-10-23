package dynamodb

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// NewClient はDynamoDBクライアントを作成
// インフラ層でAWS SDKの詳細を隠蔽
func NewClient(ctx context.Context) (*dynamodb.Client, error) {
	var cfg aws.Config
	var err error

	// ローカル開発時はダミー認証情報を使用
	if endpointURL := os.Getenv("AWS_ENDPOINT_URL"); endpointURL != "" {
		cfg, err = config.LoadDefaultConfig(ctx,
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				os.Getenv("AWS_ACCESS_KEY_ID"),
				os.Getenv("AWS_SECRET_ACCESS_KEY"),
				"",
			)),
		)
	} else {
		cfg, err = config.LoadDefaultConfig(ctx)
	}

	if err != nil {
		return nil, err
	}

	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpointURL := os.Getenv("AWS_ENDPOINT_URL"); endpointURL != "" {
			o.BaseEndpoint = &endpointURL
		}
	})

	return client, nil
}

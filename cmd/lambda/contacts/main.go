package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"go-contact/internal/infrastructure/di"
	"go-contact/internal/infrastructure/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func main() {
	ctx := context.Background()

	// ローカルテスト用: Lambda環境変数がない場合は標準入力からテスト実行
	if os.Getenv("AWS_LAMBDA_RUNTIME_API") == "" {
		// ローカルテストモード
		runLocalTest()
		return
	}

	// DIコンテナの初期化
	container, err := di.NewContainer(ctx)
	if err != nil {
		fmt.Printf("Failed to initialize container: %v\n", err)
		os.Exit(1)
	}

	// Lambdaアダプターの作成
	adapter := http.NewLambdaAdapter(container.ContactController, container.Logger)

	// Lambda起動
	lambda.Start(adapter.Handle)
}

// runLocalTest はローカル環境でのテスト実行
func runLocalTest() {
	fmt.Println("=== ローカルテストモード ===")

	// 標準入力からJSONイベントを読み取り
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Printf("入力読み取りエラー: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("受信イベント: %s\n", string(input))

	// JSONをAPIGatewayProxyRequestに変換
	var request events.APIGatewayProxyRequest
	if err := json.Unmarshal(input, &request); err != nil {
		fmt.Printf("JSON解析エラー: %v\n", err)
		os.Exit(1)
	}

	// DIコンテナの初期化
	container, err := di.NewContainer(context.Background())
	if err != nil {
		fmt.Printf("container初期化エラー: %v\n", err)
		os.Exit(1)
	}

	// Lambdaアダプターの作成
	adapter := http.NewLambdaAdapter(container.ContactController, container.Logger)

	// handler関数を実行
	response, err := adapter.Handle(context.Background(), request)
	if err != nil {
		fmt.Printf("handler実行エラー: %v\n", err)
		os.Exit(1)
	}

	// レスポンスを出力
	output, _ := json.MarshalIndent(response, "", "  ")
	fmt.Println("\n=== レスポンス ===")
	fmt.Println(string(output))
}

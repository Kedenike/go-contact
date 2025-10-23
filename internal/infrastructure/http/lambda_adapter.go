package http

import (
	"context"
	"encoding/json"
	"time"

	"go-contact/internal/infrastructure/common"
	"go-contact/internal/interfaces/controllers"
	"go-contact/internal/interfaces/presenters"

	"github.com/aws/aws-lambda-go/events"
)

// LambdaAdapter はLambdaイベントをControllerに変換するアダプター
type LambdaAdapter struct {
	controller *controllers.ContactController
	logger     *common.Logger
}

// NewLambdaAdapter は新しいLambdaAdapterを作成
func NewLambdaAdapter(controller *controllers.ContactController, logger *common.Logger) *LambdaAdapter {
	return &LambdaAdapter{
		controller: controller,
		logger:     logger,
	}
}

// Handle はLambdaイベントを処理
func (a *LambdaAdapter) Handle(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	start := time.Now()

	// 1. リクエスト追跡の準備
	requestID := common.GetOrGenerateRequestID(request)
	ctx = common.AddRequestIDToContext(ctx, requestID)

	// 2. ロガーの準備
	logger := a.logger.WithRequestID(ctx, requestID)
	logger.LogRequest(ctx, request)

	// 3. ルーティング（Lambdaの場合はswitch文で処理）
	var response *presenters.HTTPResponse
	var err error

	switch request.HTTPMethod {
	case "GET":
		// パスパラメータで処理分岐
		if id := request.PathParameters["id"]; id != "" {
			// 個別取得: GET /contacts/{id}
			response, err = a.controller.GetContact(ctx, id)
		} else {
			// 一覧取得: GET /contacts
			response, err = a.controller.ListContacts(ctx)
		}

	case "POST":
		// 新規作成: POST /contacts
		response, err = a.controller.CreateContact(ctx, request.Body)

	default:
		// 未対応メソッドのエラーレスポンス
		response = presenters.NewErrorResponse(405, "Method not allowed")
	}

	// 4. エラーハンドリング
	if err != nil {
		logger.LogError(ctx, err, "Handler error")
		response = presenters.NewErrorResponse(500, "Internal server error")
	}

	// 5. HTTPResponse → Lambda変換
	apiResponse := convertToAPIGatewayResponse(response)

	// 6. ログ出力
	logger.LogResponse(ctx, apiResponse, time.Since(start))
	return apiResponse, nil
}

// convertToAPIGatewayResponse はHTTPResponseをLambdaのAPIGatewayProxyResponseに変換
func convertToAPIGatewayResponse(httpResp *presenters.HTTPResponse) events.APIGatewayProxyResponse {
	if httpResp == nil {
		return events.APIGatewayProxyResponse{
			StatusCode: 500,
			Body:       `{"error":"internal server error"}`,
		}
	}

	// BodyをJSON文字列に変換
	body := ""
	if httpResp.Body != nil {
		bytes, err := json.Marshal(httpResp.Body)
		if err != nil {
			body = `{"error":"failed to marshal response"}`
		} else {
			body = string(bytes)
		}
	}

	return events.APIGatewayProxyResponse{
		StatusCode: httpResp.StatusCode,
		Headers:    httpResp.Headers,
		Body:       body,
	}
}

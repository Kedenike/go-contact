package common

import (
	"context"
	"go-contact/internal/infrastructure/util"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
)

func GetOrGenerateRequestID(request events.APIGatewayProxyRequest) string {
	// API Gatewayから自動生成されるRequest IDを使用
	if requestID := request.RequestContext.RequestID; requestID != "" {
		return requestID
	}

	// ヘッダーからRequest IDを取得
	if requestID := request.Headers[util.XRequestID.String()]; requestID != "" {
		return requestID
	}

	// 新しいRequest IDを生成
	return uuid.New().String()
}

func AddRequestIDToContext(ctx context.Context, requestID string) context.Context {
	return util.AddRequestIdValue(ctx, requestID)
}

func GetRequestIDFromContext(ctx context.Context) string {
	if requestID, ok := ctx.Value(util.XRequestID).(string); ok {
		return requestID
	}
	return ""
}

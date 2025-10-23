package presenters

// HTTPResponse は抽象的なHTTPレスポンス
// フレームワーク非依存の共通レスポンス構造
type HTTPResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       interface{}
}

// NewHTTPResponse は新しいHTTPResponseを作成
func NewHTTPResponse(statusCode int, body interface{}) *HTTPResponse {
	return &HTTPResponse{
		StatusCode: statusCode,
		Headers:    defaultHeaders(),
		Body:       body,
	}
}

// NewErrorResponse はエラーレスポンスを作成
func NewErrorResponse(statusCode int, message string) *HTTPResponse {
	return &HTTPResponse{
		StatusCode: statusCode,
		Headers:    defaultHeaders(),
		Body:       map[string]string{"error": message},
	}
}

// defaultHeaders はデフォルトヘッダーを返す
func defaultHeaders() map[string]string {
	return map[string]string{
		"Content-Type":                 "application/json",
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type, Authorization, X-Request-Id",
	}
}

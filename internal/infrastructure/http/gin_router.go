package http

import (
	"io"
	"net/http"

	"go-contact/internal/interfaces/controllers"
	"go-contact/internal/interfaces/presenters"

	"github.com/gin-gonic/gin"
)

// NewGinRouter はGinルーターを作成
// ルーティングの定義のみを行い、実際のルーティング処理はGinに任せる
func NewGinRouter(controller *controllers.ContactController) *gin.Engine {
	r := gin.Default()

	// Contacts API
	contacts := r.Group("/contacts")
	{
		// GET /contacts - 一覧取得
		contacts.GET("", func(c *gin.Context) {
			handleControllerResponse(c, func() (*presenters.HTTPResponse, error) {
				return controller.ListContacts(c.Request.Context())
			})
		})

		// POST /contacts - 新規作成
		contacts.POST("", func(c *gin.Context) {
			handleControllerResponse(c, func() (*presenters.HTTPResponse, error) {
				body, err := io.ReadAll(c.Request.Body)
				if err != nil {
					return presenters.NewErrorResponse(400, "Failed to read request body"), nil
				}
				return controller.CreateContact(c.Request.Context(), string(body))
			})
		})

		// GET /contacts/:id - 個別取得
		contacts.GET("/:id", func(c *gin.Context) {
			handleControllerResponse(c, func() (*presenters.HTTPResponse, error) {
				id := c.Param("id")
				return controller.GetContact(c.Request.Context(), id)
			})
		})
	}

	return r
}

// handleControllerResponse はControllerのレスポンスをGinのレスポンスに変換
func handleControllerResponse(c *gin.Context, handler func() (*presenters.HTTPResponse, error)) {
	response, err := handler()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Internal server error",
		})
		return
	}

	// HTTPResponseをGinのレスポンスに変換
	writeHTTPResponse(c, response)
}

// writeHTTPResponse はHTTPResponseをGinのレスポンスに書き出す
func writeHTTPResponse(c *gin.Context, response *presenters.HTTPResponse) {
	// ヘッダーを設定
	for k, v := range response.Headers {
		c.Header(k, v)
	}

	// ボディを書き出す
	if response.Body != nil {
		c.JSON(response.StatusCode, response.Body)
	} else {
		c.Status(response.StatusCode)
	}
}

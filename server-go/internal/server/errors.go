package server

import (
	"context"
	"encoding/json"
	"log"
	"memo-server/internal/api"
	"net/http"

	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

// 錯誤代碼與訊息，集中管理
const (
	codeNotFound    = "NOT_FOUND"
	msgMemoNotFound = "找不到該Memo"
)

// notFoundBody 產生 404 的回應內容，所有 API 共用
func notFoundBody() api.NotFoundJSONResponse {
	var body api.NotFoundJSONResponse
	body.Error.Code = codeNotFound
	body.Error.Message = msgMemoNotFound
	return body
}

// codeFromStatus 依 HTTP 狀態碼決定錯誤代碼
func codeFromStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "VALIDATION_ERROR"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return codeNotFound
	default:
		return "BAD_REQUEST"
	}

}

// ValidationErrorHandler 把驗證錯誤寫成 API 約定的 JSON 格式
func ValidationErrorHandler(_ context.Context, err error, w http.ResponseWriter, _ *http.Request, opts nethttpmiddleware.ErrorHandlerOpts) {
	var body api.Error
	body.Error.Code = codeFromStatus(opts.StatusCode)
	body.Error.Message = err.Error()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(opts.StatusCode)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write error response: %v", err)
	}
}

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

	codeInternalError = "INTERNAL_ERROR"
	msgInternalError = "Internal Server Error"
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
func ValidationErrorHandler(_ context.Context, err error, w http.ResponseWriter, r *http.Request, opts nethttpmiddleware.ErrorHandlerOpts) {
	// 有 server 錯誤時，先攔截
	// status >= 500 的錯誤，交給 InternalErrorHandler 處理
	if opts.StatusCode >= http.StatusInternalServerError {
		InternalErrorHandler(w, r, err)
		return
	}

	var body api.Error
	body.Error.Code = codeFromStatus(opts.StatusCode)
	body.Error.Message = err.Error()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(opts.StatusCode)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write error response: %v", err)
	}
}

// InternalErrorHandler 處理 handler 回傳的 error：細節寫 log，只回固定訊息
func InternalErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	// STEP 1：log.Printf 印出 r.Method、r.URL.Path、err
	log.Printf("Internal error: %v", err)
	log.Printf("Request method: %s, Request path: %s", r.Method, r.URL.Path)
	
	// STEP 2：建立 api.Error，Code 用 "INTERNAL_ERROR"，Message 用 "Internal Server Error"
	var body api.Error
	body.Error.Code = codeInternalError
	body.Error.Message = msgInternalError
	
	// STEP 3：依序設定 header、狀態碼 500、寫出 JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write error response: %v", err)
	}
}
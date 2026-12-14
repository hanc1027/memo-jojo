package main

import (
	"log"
	"net/http"
	"os"

	"memo-server/internal/api"
	"memo-server/internal/db"
	"memo-server/internal/memos"
	"memo-server/internal/server"

	"github.com/go-chi/chi/v5"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func main() {
	// 1. 建立 DB 連線池（整個程式只呼叫這一次）
	conn, err := db.NewConnection()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err) // 印出錯誤訊息並結束程式
	}
	log.Println("Database connected.")

	// 2. 把連線放進 Repository
	repo := memos.NewRepository(conn)

	// 3. 把 Repository 放進 Server
	srv := server.NewServer(repo)

	// 4. 把 Server 包成 HTTP handler（產生的程式碼幫你處理解析參數、寫出 JSON）
	handler := api.NewStrictHandlerWithOptions(srv, nil, api.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: server.InternalErrorHandler, // handler 回傳 error 時用這個處理
	})

	// 5. 建立 router，並註冊所有路由
	r := chi.NewRouter()

	// 掛middleware，檢查請求是否符合 openapi.yaml 的規範 (ex. minLength、maxLength)
	spec, err := api.GetSpec() // 取得嵌在程式裡的 openapi.yaml
	if err != nil {
		log.Fatalf("Load OpenAPI spec failed: %v", err)
	}
	spec.Servers = nil // 不檢查請求的主機名稱
	r.Use(nethttpmiddleware.OapiRequestValidatorWithOptions(spec, &nethttpmiddleware.Options{
	ErrorHandlerWithOpts: server.ValidationErrorHandler, // 傳函式本身，不加 ()
}))

	api.HandlerFromMux(handler, r)

	// 6. 啟動 server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("server listening on %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

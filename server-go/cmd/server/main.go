package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// 6. 啟動 server（放在背景跑）
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	httpServer := &http.Server{Addr: ":" + port, Handler: r}

	// 使用 goroutine 啟動 server，這樣程式才不會被阻塞
	go func() {
		log.Printf("server listening on %s", port)
		// 呼叫 Shutdown 後會回傳 ErrServerClosed，這是正常結束
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 7. 等停止訊號（Ctrl+C 或 docker stop）
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // 登記：要監聽 Ctrl+C 或 docker stop 的訊號
	// 函式結束前取消登記
	defer stop()
	// 在這裡等，訊號來了才往下
	<-ctx.Done()
	log.Println("shutting down...")

	// 8. 關閉 HTTP server，最多等 8 秒
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	// 提早做完時，把計時器收掉
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Shutdown failed: %v", err)
	}

	// 9. 關閉 DB 連線池
	sqlDB, err := conn.DB() // 從 GORM 拿出底層的連線池
	if err != nil {
		log.Printf("Get DB failed: %v", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		log.Printf("Close DB failed: %v", err)
	}
	log.Println("bye.")
}

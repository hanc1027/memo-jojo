package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"memo-server/internal/api"
	"memo-server/internal/cache"
	"memo-server/internal/db"
	"memo-server/internal/memos"
	"memo-server/internal/server"

	"github.com/go-chi/chi/v5"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func main() {
	// 0. 設定全域 logger，輸出 JSON 格式
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 1. 建立 DB 連線池（整個程式只呼叫這一次）
	conn, err := db.NewConnection()
	if err != nil {
		slog.Error("Database connection failed", "error", err) // 印出錯誤訊息
		os.Exit(1)                                             // 結束程式，回傳非 0 表示異常
	}
	slog.Info("database connected")

	// 2. 把連線放進 Repository
	repo := memos.NewRepository(conn)

	// 3. 把 Repository 放進 Server
	srv := server.NewServer(repo)

	// 3-1. Redis 連不上只警告，不結束程式（降級：直接查 DB）
	rdb := cache.NewClient()
	defer rdb.Close()

	pingCtx, pingCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer pingCancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		slog.Warn("redis unavailable", "error", err)
	} else {
		slog.Info("redis connected")
	}

	// 4. 把 Server 包成 HTTP handler（產生的程式碼幫你處理解析參數、寫出 JSON）
	handler := api.NewStrictHandlerWithOptions(srv, nil, api.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: server.InternalErrorHandler, // handler 回傳 error 時用這個處理
	})

	// 5. 建立 router，並註冊所有路由
	r := chi.NewRouter()
	r.Use(server.RequestLogger) // 記錄每個請求的 log

	// 掛middleware，檢查請求是否符合 openapi.yaml 的規範 (ex. minLength、maxLength)
	spec, err := api.GetSpec() // 取得嵌在程式裡的 openapi.yaml
	if err != nil {
		slog.Error("Load OpenAPI spec failed", "error", err)
		os.Exit(1)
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
		slog.Info("server listening", "port", port)
		// 呼叫 Shutdown 後會回傳 ErrServerClosed，這是正常結束
		if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err)
			os.Exit(1) // 結束程式，回傳非 0 表示異常
		}
	}()

	// 7. 等停止訊號（Ctrl+C 或 docker stop）
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // 登記：要監聽 Ctrl+C 或 docker stop 的訊號
	// 函式結束前取消登記
	defer stop()
	// 在這裡等，訊號來了才往下
	<-ctx.Done()
	slog.Info("shutting down...")

	// 8. 關閉 HTTP server，最多等 8 秒
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	// 提早做完時，把計時器收掉
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("Shutdown failed", "error", err)
	}

	// 9. 關閉 DB 連線池
	sqlDB, err := conn.DB() // 從 GORM 拿出底層的連線池
	if err != nil {
		slog.Error("Get DB failed", "error", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		slog.Error("Close DB failed", "error", err)
	}
	slog.Info("bye.")
}

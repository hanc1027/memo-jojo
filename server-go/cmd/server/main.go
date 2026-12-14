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
	handler := api.NewStrictHandler(srv, nil)

	// 5. 建立 router，並註冊所有路由
	r := chi.NewRouter()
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

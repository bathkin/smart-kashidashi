package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"smart-kashidashi/handlers"
	"smart-kashidashi/models"

	"smart-kashidashi/middleware"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
)

func main() {
	// 本番では環境変数 DATABASE_URL を使い、未設定ならローカルのDBに接続する
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://app:password@localhost:5432/smart_kashidashi?sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB接続に失敗しました: %v", err)
	}

	// モデルの定義に合わせてテーブルを作成する
	if err := db.AutoMigrate(&models.User{}, &models.Item{}, &models.Reservation{}); err != nil {
		log.Fatalf("テーブル作成に失敗しました: %v", err)
	}

	r := gin.Default()
	store := cookie.NewStore([]byte("dev-only-secret-change-me"))
	r.Use(sessions.Sessions("smart_session", store))
	r.LoadHTMLGlob("templates/*.html")
	auth := &handlers.Auth{DB: db}
	r.GET("/login", auth.ShowLogin)
	r.POST("/login", auth.Login)
	r.GET("/signup", auth.ShowSignup)
	r.POST("/signup", auth.Signup)
	member := r.Group("/", middleware.RequireLogin())
	member.GET("/", func(c *gin.Context) {
		session := sessions.Default(c)
		// 今ある r.GET("/", ...) の中身をそのまま移す
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":  "smart貸出",
			"userID": session.Get("user_id"),
		})
	})
	member.POST("/logout", auth.Logout)

	// ポート番号は環境変数 PORT（未設定なら8080）
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}

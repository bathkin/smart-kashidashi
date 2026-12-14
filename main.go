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

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"golang.org/x/crypto/bcrypt"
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
	// テスト用ユーザー（開発中だけ。後で消します）
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	user := models.User{
		Name:         "テスト",
		Email:        "test@example.com",
		PasswordHash: string(hash),
		Role:         models.RoleMember,
	}
	db.Where("email = ?", user.Email).FirstOrCreate(&user)

	r := gin.Default()
	store := cookie.NewStore([]byte("dev-only-secret-change-me"))
	r.Use(sessions.Sessions("smart_session", store))
	r.LoadHTMLGlob("templates/*.html")
	r.GET("/", func(c *gin.Context) {
		session := sessions.Default(c)
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":  "smart貸出",
			"userID": session.Get("user_id"),
		})
	})
	auth := &handlers.Auth{DB: db}
	r.GET("/login", auth.ShowLogin)
	r.POST("/login", auth.Login)

	// ポート番号は環境変数 PORT（未設定なら8080）
	if err := r.Run(); err != nil {
		log.Fatal(err)
	}
}

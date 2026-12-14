package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"smart-kashidashi/models"

	"github.com/gin-contrib/sessions"
)

type Auth struct {
	DB *gorm.DB
}

func (h *Auth) ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", gin.H{})
}

func (h *Auth) Login(c *gin.Context) {
	email := strings.ToLower(strings.TrimSpace(c.PostForm("email")))
	password := c.PostForm("password")

	var user models.User
	err := h.DB.Where("email = ?", email).First(&user).Error
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"Error": "メールアドレスまたはパスワードが違います",
			"Email": email,
		})
		return
	}

	// ログイン状態の保存
	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	if err := session.Save(); err != nil {
		c.String(http.StatusInternalServerError, "ログインに失敗しました")
		return
	}
	c.Redirect(http.StatusSeeOther, "/")
}

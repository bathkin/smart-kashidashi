package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"smart-kashidashi/models"

	"net/mail"
	"unicode/utf8"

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
func (h *Auth) Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	_ = session.Save()
	c.Redirect(http.StatusSeeOther, "/login")
}
func (h *Auth) ShowSignup(c *gin.Context) {
	c.HTML(http.StatusOK, "signup.html", gin.H{})
}

func (h *Auth) Signup(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	email := strings.ToLower(strings.TrimSpace(c.PostForm("email")))
	password := c.PostForm("password")

	var errs []string
	if n := utf8.RuneCountInString(name); n < 1 || n > 50 {
		errs = append(errs, "名前は1〜50文字で入力してください")
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		errs = append(errs, "メールアドレスの形式が正しくありません")
	}
	if len(password) < 8 || len(password) > 72 {
		errs = append(errs, "パスワードは8文字以上72バイト以内で入力してください")
	}
	if len(errs) == 0 {
		var count int64
		h.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
		if count > 0 {
			errs = append(errs, "このメールアドレスは既に登録されています")
		}
	}
	if len(errs) > 0 {
		c.HTML(http.StatusUnprocessableEntity, "signup.html", gin.H{
			"Errors": errs, "Name": name, "Email": email,
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.String(http.StatusInternalServerError, "登録に失敗しました")
		return
	}
	user := models.User{Name: name, Email: email, PasswordHash: string(hash), Role: models.RoleMember}
	if err := h.DB.Create(&user).Error; err != nil {
		c.String(http.StatusInternalServerError, "登録に失敗しました")
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	if err := session.Save(); err != nil {
		c.String(http.StatusInternalServerError, "ログインに失敗しました")
		return
	}
	c.Redirect(http.StatusSeeOther, "/")
}

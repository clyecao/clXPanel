package session

import (
	"crypto/rand"
	"errors"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	gsessions "github.com/gorilla/sessions"
	"gorm.io/gorm"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
	"github.com/mhsanaei/3x-ui/v3/internal/util/crypto"
)

const (
	loginSessionKey   = "LOGIN_SESSION"
	loginMaxAgeKey    = "login_max_age"
	browserUserKey    = "browser_login_user"
	apiAuthUserKey    = "api_auth_user"
	sessionCookieName = "3x-ui"
)

type cookieStore struct {
	*gsessions.CookieStore
}

func (s cookieStore) Options(options sessions.Options) {
	s.CookieStore.Options = options.ToGorillaOptions()
	s.MaxAge(options.MaxAge)
}

func Middleware(secret []byte, options sessions.Options) gin.HandlerFunc {
	store := cookieStore{gsessions.NewCookieStore(secret)}
	store.Options(options)
	handle := sessions.Sessions(sessionCookieName, store)
	return func(c *gin.Context) {
		c.Set(loginMaxAgeKey, options.MaxAge)
		handle(c)
	}
}

func SetLoginUser(c *gin.Context, user *model.User) error {
	if user == nil {
		return nil
	}
	maxAge := c.GetInt(loginMaxAgeKey)
	db := database.GetDB()
	if maxAge <= 0 || db == nil {
		return errors.New("login session store unavailable")
	}

	s := sessions.Default(c)
	oldToken, _ := s.Get(loginSessionKey).(string)
	token := rand.Text()
	now := time.Now().Unix()
	login := model.LoginSession{TokenHash: crypto.HashTokenSHA256(token), UserID: user.Id, LoginEpoch: user.LoginEpoch, ExpiresAt: now + int64(maxAge)}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("expires_at <= ? OR token_hash = ?", now, crypto.HashTokenSHA256(oldToken)).Delete(&model.LoginSession{}).Error; err != nil {
			return err
		}
		return tx.Create(&login).Error
	})
	if err != nil {
		return err
	}
	// Discard anonymous state, including the pre-login CSRF token.
	s.Clear()
	s.Set(loginSessionKey, token)
	if err := s.Save(); err != nil {
		return errors.Join(err, db.Delete(&login).Error)
	}
	c.Set(browserUserKey, user)
	return nil
}

func SetAPIAuthUser(c *gin.Context, user *model.User) {
	if user == nil {
		return
	}
	c.Set(apiAuthUserKey, user)
}

func GetLoginUser(c *gin.Context) *model.User {
	if v, ok := c.Get(apiAuthUserKey); ok {
		if u, ok2 := v.(*model.User); ok2 {
			return u
		}
	}
	if value, exists := c.Get(browserUserKey); exists {
		user, _ := value.(*model.User)
		return user
	}
	user := lookupLogin(sessionHash(c))
	c.Set(browserUserKey, user)
	return user
}

func sessionHash(c *gin.Context) string {
	token, _ := sessions.Default(c).Get(loginSessionKey).(string)
	if token == "" {
		return ""
	}
	return crypto.HashTokenSHA256(token)
}

// LoginValidator rechecks a browser login after the upgrade request has returned.
func LoginValidator(c *gin.Context) func() bool {
	hash := sessionHash(c)
	return func() bool { return lookupLogin(hash) != nil }
}

func lookupLogin(hash string) *model.User {
	db := database.GetDB()
	if hash == "" || db == nil {
		return nil
	}
	var user model.User
	err := db.Model(&model.User{}).Joins("JOIN login_sessions ON login_sessions.user_id = users.id AND login_sessions.login_epoch = users.login_epoch").
		Where("login_sessions.token_hash = ? AND login_sessions.expires_at > ?", hash, time.Now().Unix()).Take(&user).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Warning("session: login lookup failed:", err)
		}
		return nil
	}
	return &user
}

func IsLogin(c *gin.Context) bool {
	return GetLoginUser(c) != nil
}

func ClearSession(c *gin.Context) error {
	s := sessions.Default(c)
	if token, _ := s.Get(loginSessionKey).(string); token != "" {
		db := database.GetDB()
		if db == nil {
			return errors.New("login session store unavailable")
		}
		if err := db.Where("token_hash = ?", crypto.HashTokenSHA256(token)).Delete(&model.LoginSession{}).Error; err != nil {
			return err
		}
	}
	c.Set(browserUserKey, nil)
	s.Clear()
	cookiePath := c.GetString("base_path")
	if cookiePath == "" {
		cookiePath = "/"
	}
	secure := c.Request.TLS != nil
	s.Options(sessions.Options{
		Path:     cookiePath,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	if err := s.Save(); err != nil {
		return err
	}
	if cookiePath != "/" {
		http.SetCookie(c.Writer, &http.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
			HttpOnly: true,
			Secure:   secure,
			SameSite: http.SameSiteLaxMode,
		})
	}
	return nil
}

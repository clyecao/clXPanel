package session

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/mhsanaei/3x-ui/v3/internal/database"
	"github.com/mhsanaei/3x-ui/v3/internal/database/dbtest"
	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/util/crypto"
)

func loginTestRouter(t *testing.T) (*gin.Engine, model.User) {
	t.Helper()
	dbtest.InitDB(t, filepath.Join(t.TempDir(), "session.db"))
	var user model.User
	if err := database.GetDB().First(&user).Error; err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(Middleware([]byte("01234567890123456789012345678901"), sessions.Options{Path: "/", MaxAge: 60}))
	return router, user
}

func TestLoginSessionLifecycle(t *testing.T) {
	router, user := loginTestRouter(t)
	var tokens []string
	var validators []func() bool
	router.POST("/login", func(c *gin.Context) {
		if err := SetLoginUser(c, &user); err != nil {
			t.Fatal(err)
		}
		s := sessions.Default(c)
		token, ok := s.Get(loginSessionKey).(string)
		if !ok || token == "" || s.Get("LOGIN_USER") != nil {
			t.Fatal("expected an opaque login identifier")
		}
		tokens = append(tokens, token)
		validators = append(validators, LoginValidator(c))
	})
	router.POST("/logout", func(c *gin.Context) {
		if err := ClearSession(c); err != nil {
			t.Fatal(err)
		}
	})
	router.GET("/", func(c *gin.Context) {
		if !IsLogin(c) {
			c.Status(http.StatusUnauthorized)
		}
	})
	request := func(method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	first := request("POST", "/login", nil).Result().Cookies()[0]
	second := request("POST", "/login", nil).Result().Cookies()[0]
	var login model.LoginSession
	db := database.GetDB()
	if err := db.First(&login, "token_hash = ?", crypto.HashTokenSHA256(tokens[1])).Error; err != nil {
		t.Fatal(err)
	}
	if left := login.ExpiresAt - time.Now().Unix(); left < 58 || left > 60 || second.MaxAge != 60 {
		t.Fatal("cookie and server expiry must use the configured duration")
	}
	request("POST", "/logout", first)
	if validators[0]() || !validators[1]() || request("GET", "/", first).Code != http.StatusUnauthorized || request("GET", "/", second).Code != http.StatusOK {
		t.Fatal("logout must revoke exactly one login")
	}
	if err := db.Model(&login).Update("expires_at", time.Now().Unix()).Error; err != nil {
		t.Fatal(err)
	}
	if validators[1]() || request("GET", "/", second).Code != http.StatusUnauthorized {
		t.Fatal("expired session accepted")
	}
}

// Anyone can fetch an anonymous session with its CSRF token and plant that cookie in a
// browser from a sibling host; the token must not survive the login it was planted for.
func TestSetLoginUserReplacesThePreLoginCSRFToken(t *testing.T) {
	router, user := loginTestRouter(t)
	var planted, afterLogin string
	router.GET("/csrf", func(c *gin.Context) {
		planted, _ = EnsureCSRFToken(c)
		c.Status(http.StatusNoContent)
	})
	router.GET("/login", func(c *gin.Context) {
		if err := SetLoginUser(c, &user); err != nil {
			t.Fatal(err)
		}
		afterLogin, _ = EnsureCSRFToken(c)
		c.Status(http.StatusNoContent)
	})
	first := httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/csrf", nil))
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	for _, cookie := range first.Result().Cookies() {
		req.AddCookie(cookie)
	}
	router.ServeHTTP(httptest.NewRecorder(), req)
	if planted == "" || afterLogin == "" || afterLogin == planted {
		t.Fatalf("CSRF token before login %q, after login %q; want a fresh token", planted, afterLogin)
	}
}

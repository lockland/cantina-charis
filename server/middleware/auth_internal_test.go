package middleware

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBasicAuth(t *testing.T) {
	t.Run("given valid basic header when parse then user and password", func(t *testing.T) {
		raw := base64.StdEncoding.EncodeToString([]byte("admin:secret"))
		u, p, ok := parseBasicAuth("Basic " + raw)
		require.True(t, ok)
		assert.Equal(t, "admin", u)
		assert.Equal(t, "secret", p)
	})

	t.Run("given missing basic prefix when parse then not ok", func(t *testing.T) {
		_, _, ok := parseBasicAuth("Bearer xxx")
		assert.False(t, ok)
	})

	t.Run("given invalid base64 when parse then not ok", func(t *testing.T) {
		_, _, ok := parseBasicAuth("Basic !!!")
		assert.False(t, ok)
	})

	t.Run("given credentials without colon when parse then not ok", func(t *testing.T) {
		raw := base64.StdEncoding.EncodeToString([]byte("nocolon"))
		_, _, ok := parseBasicAuth("Basic " + raw)
		assert.False(t, ok)
	})
}

func TestBasicAuthRejection(t *testing.T) {
	t.Run("given admin and wrong password when check then senha incorreta", func(t *testing.T) {
		assert.Equal(t, "senha incorreta", basicAuthRejection("admin", adminPassword+"errada"))
	})

	t.Run("given viewer and wrong password when check then senha incorreta", func(t *testing.T) {
		assert.Equal(t, "senha incorreta", basicAuthRejection("viewer", viewerPassword+"errada"))
	})

	t.Run("given configured password when check then accepted", func(t *testing.T) {
		assert.Empty(t, basicAuthRejection("admin", adminPassword))
		assert.Empty(t, basicAuthRejection("viewer", viewerPassword))
	})

	t.Run("given unknown user when check then usuário desconhecido", func(t *testing.T) {
		assert.Equal(t, "usuário desconhecido", basicAuthRejection("outro", "qualquer"))
	})
}

func TestAuthLogsWrongPassword(t *testing.T) {
	t.Run("given admin and wrong password when request then slog omits the password", func(t *testing.T) {
		logs := captureLogs(t)
		app := fiber.New(fiber.Config{ErrorHandler: RespondWithClientFacingHTTPError})
		app.Use(Auth())
		app.Get("/api/auth/me", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		wrongPassword := adminPassword + "errada"
		req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
		req.SetBasicAuth("admin", wrongPassword)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
		assert.Contains(t, logs.String(), "senha incorreta")
		assert.Contains(t, logs.String(), "username=admin")
		assert.NotContains(t, logs.String(), wrongPassword)
	})

	t.Run("given admin and wrong password when request then fiber access log shows senha incorreta", func(t *testing.T) {
		var access bytes.Buffer
		app := fiber.New(fiber.Config{ErrorHandler: RespondWithClientFacingHTTPError})
		app.Use(logger.New(logger.Config{Stream: &access, DisableColors: true}))
		app.Use(Auth())
		app.Get("/api/auth/me", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		wrongPassword := adminPassword + "errada"
		req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
		req.SetBasicAuth("admin", wrongPassword)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
		assert.Contains(t, access.String(), "senha incorreta")
		assert.NotContains(t, access.String(), wrongPassword)
	})

	t.Run("given no authorization header when request then password log stays absent", func(t *testing.T) {
		logs := captureLogs(t)
		app := fiber.New()
		app.Use(Auth())
		app.Get("/api/auth/me", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

		req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
		assert.NotContains(t, logs.String(), "senha incorreta")
	})
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

func TestSessionCookie(t *testing.T) {
	t.Run("given admin session when validate then round trip role and user", func(t *testing.T) {
		cookie := makeSessionCookie("admin", "alice")
		role, username, ok := validateSessionCookie(cookie)
		require.True(t, ok)
		assert.Equal(t, "admin", role)
		assert.Equal(t, "alice", username)
	})

	t.Run("given viewer session when validate then role viewer", func(t *testing.T) {
		cookie := makeSessionCookie("viewer", "bob")
		role, username, ok := validateSessionCookie(cookie)
		require.True(t, ok)
		assert.Equal(t, "viewer", role)
		assert.Equal(t, "bob", username)
	})

	t.Run("given tampered cookie when validate then rejected", func(t *testing.T) {
		cookie := makeSessionCookie("admin", "x")
		if len(cookie) < 2 {
			t.Fatal("cookie too short")
		}
		tampered := cookie[:len(cookie)-1] + "X"
		_, _, ok := validateSessionCookie(tampered)
		assert.False(t, ok)
	})
}
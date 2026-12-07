package config

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/database"
	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoginWhenNoEventIsOpen(t *testing.T) {
	t.Run("given no events when admin signs in then session works and open list is empty", func(t *testing.T) {
		app := appWithEvents(t)
		assertUnauthorizedWithoutCredentials(t, app)
		cookie := signIn(t, app, "admin", os.Getenv("ADMIN_PASSWORD"))
		assertOpenEventListEmpty(t, app, cookie)
		assertHomePageWithSession(t, app, cookie)
	})

	t.Run("given only closed events when admin signs in then session works and open list is empty", func(t *testing.T) {
		app := appWithEvents(t, closedEvent("Caixa de ontem"))
		cookie := signIn(t, app, "admin", os.Getenv("ADMIN_PASSWORD"))
		assertOpenEventListEmpty(t, app, cookie)
	})

	t.Run("given no events when viewer signs in then session works and open list is empty", func(t *testing.T) {
		app := appWithEvents(t)
		cookie := signIn(t, app, "viewer", os.Getenv("VIEWER_PASSWORD"))
		assertOpenEventListEmpty(t, app, cookie)
	})

	t.Run("given wrong password when no event is open then login stays unauthorized", func(t *testing.T) {
		app := appWithEvents(t)
		req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
		req.SetBasicAuth("admin", os.Getenv("ADMIN_PASSWORD")+"errada")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
		assert.Empty(t, resp.Cookies())
	})
}

func appWithEvents(t *testing.T, events ...models.Event) *fiber.App {
	t.Helper()
	db := testutil.OpenSQLite(t)
	eventsRepo := repository.NewEventRepository(db)
	for i := range events {
		shouldStayOpen := events[i].Open
		require.NoError(t, db.Create(&events[i]).Error)
		if !shouldStayOpen {
			require.NoError(t, eventsRepo.Close(events[i].ID))
		}
	}
	previousDatabase := database.Conn
	t.Cleanup(func() { database.Conn = previousDatabase })
	database.Conn = db
	useTempViews(t)
	app := fiber.New(FiberConfig())
	Configure(app)
	return app
}

func closedEvent(name string) models.Event {
	return models.Event{Name: name, Open: false}
}

func useTempViews(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "views"), 0o755))
	body := []byte(`<!doctype html><div id="root">cantina</div>`)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "views", "index.html"), body, 0o644))
	wd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() {
		require.NoError(t, os.Chdir(wd))
	})
}

func assertUnauthorizedWithoutCredentials(t *testing.T, app *fiber.App) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("WWW-Authenticate"), "Basic")
}

func signIn(t *testing.T, app *fiber.App, username, password string) string {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/api/auth/me", nil)
	req.SetBasicAuth(username, password)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var me struct {
		Role     string `json:"role"`
		Username string `json:"username"`
	}
	require.NoError(t, json.Unmarshal(body, &me))
	assert.Equal(t, username, me.Role)
	assert.Equal(t, username, me.Username)
	var session *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "session" {
			session = cookie
		}
	}
	require.NotNil(t, session)
	require.NotEmpty(t, session.Value)
	assert.True(t, session.HttpOnly)
	assert.Equal(t, "/", session.Path)
	assert.Equal(t, http.SameSiteStrictMode, session.SameSite)
	return session.Value
}

func assertOpenEventListEmpty(t *testing.T, app *fiber.App, session string) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/api/events?open=true", nil)
	req.AddCookie(sessionCookie(session))
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var events []map[string]any
	require.NoError(t, json.Unmarshal(body, &events))
	assert.Empty(t, events)
}

func assertHomePageWithSession(t *testing.T, app *fiber.App, session string) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	req.AddCookie(sessionCookie(session))
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), `id="root"`)
}

func sessionCookie(value string) *http.Cookie {
	return &http.Cookie{Name: "session", Value: value}
}

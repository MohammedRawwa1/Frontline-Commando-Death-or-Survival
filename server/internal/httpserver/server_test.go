// Integration tests: run against real PostgreSQL and Redis
// (provided as services in CI, or via docker-compose locally).
package httpserver_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"frontline/server/internal/config"
	"frontline/server/internal/database"
	"frontline/server/internal/game"
	"frontline/server/internal/httpserver"

	"github.com/redis/go-redis/v9"
)

const testPassword = "a-very-strong-passphrase"

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	redisURL := os.Getenv("TEST_REDIS_URL")
	if dbURL == "" || redisURL == "" {
		t.Skip("TEST_DATABASE_URL / TEST_REDIS_URL not set; skipping integration tests")
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE players, progression_events, telemetry_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatal(err)
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	if err := rdb.FlushDB(ctx).Err(); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Env: "test", DatabaseURL: dbURL, RedisURL: redisURL,
		JWTSecret: []byte("test-secret"), AccessTokenTTL: 30 * time.Minute,
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	sessionMgr := game.NewSessionManager(logger, pool)
	bm := game.NewBotManager(sessionMgr)
	dm := game.NewDeployableManager(sessionMgr)
	tm := game.NewTacticalManager()
	chatMgr := game.NewChatManager(logger)
	lobbyMgr := game.NewLobbyManager(logger)
	wsHub := httpserver.NewWSHub(sessionMgr, bm, logger, dm, tm, pool)
	srv := httptest.NewServer(httpserver.New(cfg, pool, rdb, logger, sessionMgr, wsHub, bm, dm, tm, chatMgr, lobbyMgr))
	t.Cleanup(srv.Close)
	return srv
}

func register(t *testing.T, srv *httptest.Server, username, faction string) *http.Response {
	t.Helper()
	body := fmt.Sprintf(`{"username":%q,"password":%q,"faction":%q}`, username, testPassword, faction)
	resp, err := http.Post(srv.URL+"/auth/register", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func login(t *testing.T, srv *httptest.Server, username string) string {
	t.Helper()
	resp, err := http.PostForm(srv.URL+"/auth/token", url.Values{
		"username": {username}, "password": {testPassword},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login returned %d", resp.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out.AccessToken
}

func authedDo(t *testing.T, method, u, token, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, u, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRegisterAndLogin(t *testing.T) {
	srv := newTestServer(t)
	resp := register(t, srv, "syndicate_ghost", "shadow_syndicate")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	if token := login(t, srv, "syndicate_ghost"); token == "" {
		t.Fatal("expected access token")
	}
}

func TestWeakPasswordRejected(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Post(srv.URL+"/auth/register", "application/json",
		strings.NewReader(`{"username":"weakling","password":"short"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
}

func TestDuplicateUsernameRejected(t *testing.T) {
	srv := newTestServer(t)
	r1 := register(t, srv, "dupe", "unaligned")
	r1.Body.Close()
	r2 := register(t, srv, "dupe", "unaligned")
	defer r2.Body.Close()
	if r2.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", r2.StatusCode)
	}
}

func TestDenyByDefault(t *testing.T) {
	srv := newTestServer(t)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/players/me"},
		{"POST", "/progression/events"},
		{"POST", "/telemetry"},
		{"POST", "/matchmaking/queue"},
	} {
		req, _ := http.NewRequest(tc.method, srv.URL+tc.path, strings.NewReader("{}"))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s %s: expected 401, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}
}

func TestAntiCheatClampAndReject(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "wolf_leader", "iron_wolves").Body.Close()
	token := login(t, srv, "wolf_leader")

	// Claim above the 500 cap: clamped, not rejected.
	resp := authedDo(t, "POST", srv.URL+"/progression/events", token,
		`{"event_type":"mission_complete","xp_claimed":600}`)
	var out struct {
		Accepted  bool   `json:"accepted"`
		XPAwarded int    `json:"xp_awarded"`
		Reason    string `json:"reason"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if !out.Accepted || out.XPAwarded != 500 {
		t.Fatalf("expected clamp to 500, got %+v", out)
	}

	// More than double the cap: cheat signal, rejected outright.
	resp = authedDo(t, "POST", srv.URL+"/progression/events", token,
		`{"event_type":"loot_drop","xp_claimed":5000}`)
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out.Accepted || out.Reason != "xp_claim_out_of_bounds" {
		t.Fatalf("expected rejection, got %+v", out)
	}

	// Above schema bound: never reaches game logic.
	resp = authedDo(t, "POST", srv.URL+"/progression/events", token,
		`{"event_type":"mission_complete","xp_claimed":999999}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
}

func TestLevelUpServerSide(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "grinder", "crimson_dawn").Body.Close()
	token := login(t, srv, "grinder")

	for i := 0; i < 2; i++ {
		resp := authedDo(t, "POST", srv.URL+"/progression/events", token,
			`{"event_type":"mission_complete","xp_claimed":500}`)
		resp.Body.Close()
	}
	resp := authedDo(t, "GET", srv.URL+"/players/me", token, "")
	defer resp.Body.Close()
	var me struct {
		Level int `json:"level"`
		XP    int `json:"xp"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&me)
	if me.Level != 2 || me.XP != 0 {
		t.Fatalf("expected level 2 / 0 xp, got %d / %d", me.Level, me.XP)
	}
}

func TestMatchmakingPair(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "alpha_wolf", "iron_wolves").Body.Close()
	register(t, srv, "beta_wolf", "iron_wolves").Body.Close()
	t1 := login(t, srv, "alpha_wolf")
	t2 := login(t, srv, "beta_wolf")

	resp := authedDo(t, "POST", srv.URL+"/matchmaking/queue", t1, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 queued, got %d", resp.StatusCode)
	}

	resp = authedDo(t, "POST", srv.URL+"/matchmaking/queue", t2, "")
	var out struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out.Status != "matched" {
		t.Fatalf("expected matched, got %q", out.Status)
	}

	resp = authedDo(t, "GET", srv.URL+"/matchmaking/status", t1, "")
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out.Status != "matched" {
		t.Fatalf("expected first player matched too, got %q", out.Status)
	}
}

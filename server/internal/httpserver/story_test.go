package httpserver_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

type storyStateView struct {
	Act        string   `json:"act"`
	Title      string   `json:"title"`
	TimedMS    int      `json:"timed_ms"`
	Squad      []string `json:"squad"`
	Intel      int      `json:"intel"`
	Difficulty string   `json:"difficulty"`
	Ended      bool     `json:"ended"`
	Ending     string   `json:"ending"`
	Choices    []struct {
		ID     string `json:"id"`
		Locked bool   `json:"locked"`
	} `json:"choices"`
}

type storyChoiceView struct {
	Events    []string       `json:"events"`
	XPAwarded int            `json:"xp_awarded"`
	TimedOut  bool           `json:"timed_out"`
	State     storyStateView `json:"state"`
}

func getStoryState(t *testing.T, srvURL, token string) storyStateView {
	t.Helper()
	resp := authedDo(t, "GET", srvURL+"/story/state", token, "")
	defer resp.Body.Close()
	var st storyStateView
	_ = json.NewDecoder(resp.Body).Decode(&st)
	return st
}

func chooseStory(t *testing.T, srvURL, token, id string) (storyChoiceView, int) {
	t.Helper()
	resp := authedDo(t, "POST", srvURL+"/story/choice", token, `{"choice_id":"`+id+`"}`)
	defer resp.Body.Close()
	var out storyChoiceView
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return out, resp.StatusCode
}

func TestStoryStartAndAdvance(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "operator_one", "iron_wolves").Body.Close()
	token := login(t, srv, "operator_one")

	st := getStoryState(t, srv.URL, token)
	if st.Title != "Cold Open" || len(st.Squad) != 3 || st.Difficulty != "regular" {
		t.Fatalf("unexpected start state: %+v", st)
	}

	out, code := chooseStory(t, srv.URL, token, "rally")
	if code != http.StatusOK || out.State.Title != "Breach and Clear" || out.XPAwarded != 100 {
		t.Fatalf("unexpected advance: code=%d %+v", code, out)
	}
	if out.State.TimedMS != 5000 {
		t.Fatalf("expected 5000ms breach timer on regular, got %d", out.State.TimedMS)
	}
}

func TestStoryLockedChoiceRejected(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "rookie", "unaligned").Body.Close()
	token := login(t, srv, "rookie")

	// "lone" requires level 2; a fresh player is level 1.
	_, code := chooseStory(t, srv.URL, token, "lone")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for locked choice, got %d", code)
	}
}

func TestStoryTimeoutPermadeath(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "hesitant", "iron_wolves").Body.Close()
	token := login(t, srv, "hesitant")

	chooseStory(t, srv.URL, token, "rally")
	out, code := chooseStory(t, srv.URL, token, "timeout") // client countdown expired
	if code != http.StatusOK || !out.TimedOut {
		t.Fatalf("expected timeout outcome, got code=%d %+v", code, out)
	}
	if out.State.Title != "Dust and Blood" || len(out.State.Squad) != 2 {
		t.Fatalf("expected Doc lost on timeout, got %+v", out.State)
	}
}

func TestStoryIntelPickup(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "collector", "shadow_syndicate").Body.Close()
	token := login(t, srv, "collector")

	chooseStory(t, srv.URL, token, "rally")
	chooseStory(t, srv.URL, token, "flash")

	out, code := chooseStory(t, srv.URL, token, "intel1")
	if code != http.StatusOK || out.State.Intel != 1 || out.State.Title != "The Whisper" {
		t.Fatalf("expected intel pickup to stay on node, got code=%d %+v", code, out)
	}
	// Second grab of the same intel must be rejected.
	_, code = chooseStory(t, srv.URL, token, "intel1")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for duplicate intel, got %d", code)
	}
}

func TestStoryFullPlaythroughSurvivalEnding(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "survivor", "iron_wolves").Body.Close()
	token := login(t, srv, "survivor")

	path := []string{"rally", "flash", "pocket", "tunnels", "silent", "shoot", "stand"}
	var last storyChoiceView
	for _, step := range path {
		var code int
		last, code = chooseStory(t, srv.URL, token, step)
		if code != http.StatusOK {
			t.Fatalf("step %q failed with code %d", step, code)
		}
	}
	if !last.State.Ended || last.State.Ending != "survival" {
		t.Fatalf("expected survival ending, got %+v", last.State)
	}

	// No choices after the credits roll.
	_, code := chooseStory(t, srv.URL, token, "stand")
	if code != http.StatusConflict {
		t.Fatalf("expected 409 after ending, got %d", code)
	}
}

func TestStoryRestartVeteranScalesTimers(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "veteran_op", "crimson_dawn").Body.Close()
	token := login(t, srv, "veteran_op")

	resp := authedDo(t, "POST", srv.URL+"/story/restart", token, `{"difficulty":"veteran"}`)
	var st storyStateView
	_ = json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if st.Difficulty != "veteran" || st.Title != "Cold Open" {
		t.Fatalf("unexpected restart state: %+v", st)
	}

	out, _ := chooseStory(t, srv.URL, token, "rally")
	if out.State.TimedMS != 2500 { // 5000 * 50%
		t.Fatalf("expected veteran breach timer 2500ms, got %d", out.State.TimedMS)
	}

	resp = authedDo(t, "POST", srv.URL+"/story/restart", token, `{"difficulty":"nightmare"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for invalid difficulty, got %d", resp.StatusCode)
	}
}

func TestSurvivalRunLifecycle(t *testing.T) {
	srv := newTestServer(t)
	register(t, srv, "wave_rider", "iron_wolves").Body.Close()
	token := login(t, srv, "wave_rider")

	// Wave without a run: rejected.
	resp := authedDo(t, "POST", srv.URL+"/survival/wave", token, "{}")
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 without a run, got %d", resp.StatusCode)
	}

	// Invalid loadout: rejected.
	resp = authedDo(t, "POST", srv.URL+"/survival/start", token, `{"loadout":"juggernaut"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for invalid loadout, got %d", resp.StatusCode)
	}

	// Start and fight until the run ends (bounded loop - death is certain
	// as threat scales linearly and power does not).
	resp = authedDo(t, "POST", srv.URL+"/survival/start", token, `{"loadout":"demolitions"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 starting run, got %d", resp.StatusCode)
	}

	var lastWave, bestWave int
	survivedAtLeastOnce := false
	for i := 0; i < 60; i++ {
		resp = authedDo(t, "POST", srv.URL+"/survival/wave", token, "{}")
		var out struct {
			Wave     int  `json:"wave"`
			Survived bool `json:"survived"`
			BestWave int  `json:"best_wave"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		lastWave, bestWave = out.Wave, out.BestWave
		if out.Survived {
			survivedAtLeastOnce = true
			continue
		}
		break
	}
	if !survivedAtLeastOnce {
		t.Logf("harsh rolls: died on wave %d", lastWave)
	}
	if lastWave == 0 {
		t.Fatal("expected at least one wave to resolve")
	}
	if bestWave < lastWave-1 {
		t.Fatalf("best wave %d inconsistent with last wave %d", bestWave, lastWave)
	}

	// After death, the next wave requires a new run.
	resp = authedDo(t, "POST", srv.URL+"/survival/wave", token, "{}")
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 after run ended, got %d", resp.StatusCode)
	}
}

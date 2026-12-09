package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"hth/internal/api"
	"hth/internal/program/programtest"
)

type fakeAPI struct {
	mu          sync.Mutex
	submissions [][]byte
	fetchStatus int
	fetchMsg    string
	submitCode  int
	script      string
	submittedAt time.Time
	notice      string
}

func (f *fakeAPI) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /puzzles/{puzzle}/challenges", func(w http.ResponseWriter, r *http.Request) {
		if f.fetchStatus != 0 {
			w.WriteHeader(f.fetchStatus)
			json.NewEncoder(w).Encode(map[string]string{"error": f.fetchMsg})
			return
		}
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]any{
			"challengeId": "c1", "puzzle": r.PathValue("puzzle"), "size": 16,
			"script": f.scriptText(), "expiresAt": "2030-01-01T00:00:00Z",
		})
	})
	mux.HandleFunc("POST /challenges/{id}/submission", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.submissions = append(f.submissions, body)
		f.submittedAt = time.Now()
		f.mu.Unlock()
		if f.submitCode != 0 {
			w.WriteHeader(f.submitCode)
			json.NewEncoder(w).Encode(map[string]string{"error": "expired"})
			return
		}
		if f.notice != "" {
			json.NewEncoder(w).Encode(map[string]any{
				"puzzle": "1.4", "correct": 136, "bulbCount": 136,
				"points": 100, "bestPoints": 100, "unlocked": nil, "notice": f.notice,
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{
			"puzzle": "1.1", "correct": 136, "bulbCount": 136,
			"points": 100, "bestPoints": 100, "unlocked": "1.2", "notice": nil,
		})
	})
	return mux
}

func setup(t *testing.T, f *fakeAPI) {
	t.Helper()
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	loginTo(t, srv.URL)
}

func loginTo(t *testing.T, url string) {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("HTH_CONFIG", t.TempDir()+"/config.json")
	if err := api.SaveConfig(api.Config{Server: url, Team: "team-07", Secret: "s"}); err != nil {
		t.Fatal(err)
	}
}

func TestRunHappyPath(t *testing.T) {
	f := &fakeAPI{}
	setup(t, f)
	code, out, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	for _, want := range []string{"Puzzle 1.1: 136/136 correct (100%), 100 points (best 100)", "Unlocked 1.2"} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q: %q", want, out)
		}
	}
	if len(f.submissions) != 1 {
		t.Fatalf("got %d submissions, want 1", len(f.submissions))
	}
	img, err := png.Decode(bytes.NewReader(f.submissions[0]))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 1200 || b.Dy() != 1200 {
		t.Errorf("png is %dx%d, want 1200x1200", b.Dx(), b.Dy())
	}
}

func TestRunPrintsGateNoticeAfterScore(t *testing.T) {
	const notice = "Round 1 done. Explain your solution to an organiser to unlock 2.1."
	f := &fakeAPI{notice: notice}
	setup(t, f)
	code, out, errs := runCapture("run", "1.4", "--", programtest.FakePath(t), "echo-k")
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	score := strings.Index(out, "Puzzle 1.4: 136/136 correct (100%), 100 points (best 100)\n")
	gate := strings.Index(out, notice+"\n")
	if score < 0 || gate < score {
		t.Errorf("want the score line, then the notice on its own line: %q", out)
	}
	if strings.Contains(out, "Unlocked") {
		t.Errorf("a gate puzzle unlocks nothing: %q", out)
	}
}

func TestRunWithoutNoticePrintsNoGateLine(t *testing.T) {
	f := &fakeAPI{}
	setup(t, f)
	_, out, _ := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if strings.Contains(out, "organiser") {
		t.Errorf("unexpected gate notice: %q", out)
	}
}

func TestRunWrongLengthSubmitsNothing(t *testing.T) {
	f := &fakeAPI{}
	setup(t, f)
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "print", "KKK")
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if !strings.HasPrefix(errs, "hth: ") {
		t.Errorf("stderr = %q", errs)
	}
	if len(f.submissions) != 0 {
		t.Errorf("got %d submissions, want none", len(f.submissions))
	}
}

func TestRunNotLoggedIn(t *testing.T) {
	t.Setenv("HTH_CONFIG", t.TempDir()+"/missing.json")
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 1 || !strings.Contains(errs, "not logged in; run hth login <team>") {
		t.Errorf("code = %d, stderr %q", code, errs)
	}
}

func TestRunLocked(t *testing.T) {
	f := &fakeAPI{fetchStatus: 403, fetchMsg: "puzzle 1.2 is locked: reach 80% on 1.1 first"}
	setup(t, f)
	code, _, errs := runCapture("run", "1.2", "--", programtest.FakePath(t), "echo-k")
	if code != 1 || !strings.Contains(errs, f.fetchMsg) {
		t.Errorf("code = %d, stderr %q", code, errs)
	}
}

func TestRunExpired(t *testing.T) {
	f := &fakeAPI{submitCode: 410}
	setup(t, f)
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 1 || !strings.Contains(errs, "expired") {
		t.Errorf("code = %d, stderr %q", code, errs)
	}
}

func TestRunServerDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	loginTo(t, url)
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 1 || !strings.Contains(errs, "could not reach") {
		t.Errorf("code = %d, stderr %q", code, errs)
	}
}

func TestRunUsage(t *testing.T) {
	for _, args := range [][]string{
		{"run", "--", "x"},
		{"run", "1.1", "--"},
		{"run", "1.1"},
		{"run"},
	} {
		code, _, errs := runCapture(args...)
		if code != 1 || !strings.Contains(errs, "hth: usage: hth run <puzzle> -- <command…>") {
			t.Errorf("%v: code = %d, stderr %q", args, code, errs)
		}
	}
}

func TestRunNotLoggedInEmptySecret(t *testing.T) {
	t.Setenv("HTH_CONFIG", t.TempDir()+"/config.json")
	if err := api.SaveConfig(api.Config{Server: "http://127.0.0.1:1/", Team: "team-07"}); err != nil {
		t.Fatal(err)
	}
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 1 || !strings.Contains(errs, "not logged in; run hth login <team>") {
		t.Errorf("code = %d, stderr %q", code, errs)
	}
}

func TestRunStreamsProgramStderr(t *testing.T) {
	setup(t, &fakeAPI{})
	_, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "stderr")
	if !strings.Contains(errs, "hello from stderr") {
		t.Errorf("stderr = %q", errs)
	}
}

func (f *fakeAPI) scriptText() string {
	if f.script != "" {
		return f.script
	}
	return "SIZE 16\n"
}

// opened records the pages hth asked the browser to open.
var opened struct {
	sync.Mutex
	paths []string
}

func stubBrowser(path string) error {
	opened.Lock()
	opened.paths = append(opened.paths, path)
	opened.Unlock()
	return nil
}

func openedPages() []string {
	opened.Lock()
	defer opened.Unlock()
	return append([]string(nil), opened.paths...)
}

func TestMain(m *testing.M) {
	openPage = stubBrowser
	// Tests run in a temporary working folder, so outputs land there.
	outputsDir = func() (string, error) { return "outputs", nil }
	os.Exit(m.Run())
}

func TestRunSubmitsBeforeAnimating(t *testing.T) {
	f := &fakeAPI{script: "SIZE 16\nA\nB\nC\n"}
	setup(t, f)
	logPath := filepath.Join(t.TempDir(), "runs.log")
	code, out, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "log", logPath)
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	for _, want := range []string{"Animating 3 frames…", "Saved " + filepath.Join("outputs", "hth-run-1.1.gif")} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q: %q", want, out)
		}
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(data))
	if len(lines) != 4 {
		t.Fatalf("got %d program runs, want 4", len(lines))
	}
	f.mu.Lock()
	submitted := f.submittedAt
	f.mu.Unlock()
	before := 0
	for _, l := range lines {
		started, err := time.Parse(time.RFC3339Nano, l)
		if err != nil {
			t.Fatal(err)
		}
		if started.Before(submitted) {
			before++
		}
	}
	if before != 1 {
		t.Errorf("%d runs started before the submission, want 1", before)
	}
}

func TestRunSavesAndOpensThePage(t *testing.T) {
	setup(t, &fakeAPI{})
	before := len(openedPages())
	code, out, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	page := filepath.Join("outputs", "hth-run-1.1.html")
	if !strings.Contains(out, "Saved "+page) {
		t.Errorf("stdout = %q", out)
	}
	if b, err := os.ReadFile(page); err != nil || !strings.Contains(string(b), `"answer":"`) {
		t.Errorf("page not written with the answer: %v", err)
	}
	if got := openedPages()[before:]; len(got) != 1 || got[0] != page {
		t.Errorf("opened %v, want [%s]", got, page)
	}
}

func TestRunSucceedsWhenTheBrowserFails(t *testing.T) {
	openPage = func(string) error { return errors.New("no browser") }
	t.Cleanup(func() { openPage = stubBrowser })
	setup(t, &fakeAPI{})
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	if !strings.Contains(errs, "hth: viewer: no browser") {
		t.Errorf("stderr = %q", errs)
	}
	if _, err := os.Stat(filepath.Join("outputs", "hth-run-1.1.html")); err != nil {
		t.Errorf("page not written: %v", err)
	}
}

func TestRunInterruptedWhileAnimatingStaysQuiet(t *testing.T) {
	interruptContext = func() (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx, cancel
	}
	t.Cleanup(func() { interruptContext = notifyInterrupt })
	setup(t, &fakeAPI{})
	before := len(openedPages())
	code, _, errs := runCapture("run", "1.1", "--", programtest.FakePath(t), "echo-k")
	if code != 0 {
		t.Fatalf("code = %d, stderr %q", code, errs)
	}
	if strings.Contains(errs, "gif") {
		t.Errorf("stderr = %q, want no gif warning after Ctrl-C", errs)
	}
	if got := openedPages()[before:]; len(got) != 0 {
		t.Errorf("opened %v after Ctrl-C", got)
	}
}

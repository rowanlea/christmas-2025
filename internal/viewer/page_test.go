package viewer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func writePage(t *testing.T, p *Page) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out", "page.html")
	if err := p.Write(path); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// embedded returns the body of the <script type="application/json" id=id> block.
func embedded(t *testing.T, html, id string) string {
	t.Helper()
	m := regexp.MustCompile(`(?s)<script type="application/json" id="` + id + `">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatalf("no %s block in page", id)
	}
	return m[1]
}

func TestPageLoadsNothingFromOutside(t *testing.T) {
	p := NewPage("run", []Card{{ID: "c", Title: "Puzzle 1.1", Size: 5}})
	html := writePage(t, p)
	for _, banned := range []string{"src=", "href=", "fetch(", "import ", "EventSource", "/static/", "/art/"} {
		if strings.Contains(html, banned) {
			t.Errorf("page contains %q; a file:// page must not load anything else", banned)
		}
	}
	if !strings.Contains(html, "data:image/png;base64,") {
		t.Error("page has no inline tree background")
	}
}

func TestPageEmbedsOnlyTheGridsItsCardsUse(t *testing.T) {
	html := writePage(t, NewPage("run", []Card{{ID: "c", Size: 5}}))
	var art map[string]struct {
		Background string          `json:"background"`
		Bulbs      json.RawMessage `json:"bulbs"`
	}
	if err := json.Unmarshal([]byte(embedded(t, html, "hth-art")), &art); err != nil {
		t.Fatal(err)
	}
	if len(art) != 1 || art["16"].Background == "" || len(art["16"].Bulbs) == 0 {
		t.Fatalf("art grids = %v, want only 16", keys(art))
	}
}

func keys[V any](m map[string]V) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestPageSortsFramesByCardThenIndex(t *testing.T) {
	p := NewPage("test", []Card{{ID: "a", Size: 2}, {ID: "b", Size: 2}})
	var wg sync.WaitGroup
	for _, f := range []FrameEvent{{Card: "b", Index: 0}, {Card: "a", Index: 1}, {Card: "a", Index: 0, Failed: true}} {
		wg.Add(1)
		go func() { defer wg.Done(); p.Frame(f) }()
	}
	wg.Wait()
	p.Done("a", 3)
	var data struct {
		Kind   string
		Cards  []Card
		Frames []FrameEvent
		Done   []DoneEvent
	}
	if err := json.Unmarshal([]byte(embedded(t, writePage(t, p), "hth-data")), &data); err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, f := range data.Frames {
		order = append(order, f.Card+string(rune('0'+f.Index)))
	}
	if strings.Join(order, " ") != "a0 a1 b0" || !data.Frames[0].Failed {
		t.Errorf("frames = %v", data.Frames)
	}
	if data.Kind != "test" || len(data.Cards) != 2 || len(data.Done) != 1 || data.Done[0].SkippedAtEnd != 3 {
		t.Errorf("data = %+v", data)
	}
}

func TestPageTitleCannotCloseTheScript(t *testing.T) {
	html := writePage(t, NewPage("run", []Card{{ID: "c", Title: "</script><b>x", Size: 2}}))
	if strings.Contains(html, "</script><b>") {
		t.Fatal("card title closed the data script")
	}
}

func TestInlinedFilesCannotCloseTheirTags(t *testing.T) {
	for _, name := range []string{"tree.js", "viewer.js", "viewer.css"} {
		b, err := static.ReadFile("static/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.ToLower(string(b)); strings.Contains(s, "</script") || strings.Contains(s, "</style") {
			t.Errorf("%s would close the tag it is inlined in", name)
		}
	}
}

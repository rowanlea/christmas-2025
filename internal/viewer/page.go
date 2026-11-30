// Package viewer writes a self-contained HTML page that plays a run, test or
// show in the browser. The page inlines its script, style, art and frames, so
// it opens straight from disk with nothing to serve or fetch.
package viewer

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"hth/internal/art"
)

//go:embed static/*
var static embed.FS

// Card is one tree, with any expected tree beside it.
type Card struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Size       int    `json:"size"`
	Answer     string `json:"answer"`
	Expected   string `json:"expected"` // test only
	Summary    string `json:"summary"`
	FrameCount int    `json:"frameCount"`
	IntervalMs int    `json:"intervalMs"`
}

// FrameEvent is one sampled tree of a card.
type FrameEvent struct {
	Card          string `json:"card"`
	Index         int    `json:"index"`
	Line          string `json:"line"`
	SkippedBefore int64  `json:"skippedBefore"`
	Failed        bool   `json:"failed,omitempty"`
}

// DoneEvent marks the end of a card's frames.
type DoneEvent struct {
	Card         string `json:"card"`
	SkippedAtEnd int64  `json:"skippedAtEnd"`
}

// Page collects the frames of one run, test or show. Frame and Done are safe
// to call from several goroutines.
type Page struct {
	mu     sync.Mutex
	kind   string
	cards  []Card
	frames []FrameEvent
	done   []DoneEvent
}

// NewPage starts a page of the given kind ("run", "test" or "show").
func NewPage(kind string, cards []Card) *Page {
	return &Page{kind: kind, cards: cards}
}

// Frame adds one sampled tree.
func (p *Page) Frame(f FrameEvent) {
	p.mu.Lock()
	p.frames = append(p.frames, f)
	p.mu.Unlock()
}

// Done marks the end of a card's frames.
func (p *Page) Done(card string, skippedAtEnd int64) {
	p.mu.Lock()
	p.done = append(p.done, DoneEvent{Card: card, SkippedAtEnd: skippedAtEnd})
	p.mu.Unlock()
}

type pageData struct {
	Kind   string       `json:"kind"`
	Cards  []Card       `json:"cards"`
	Frames []FrameEvent `json:"frames"`
	Done   []DoneEvent  `json:"done"`
}

type gridArt struct {
	Background string          `json:"background"`
	Bulbs      json.RawMessage `json:"bulbs"`
}

// Write saves the page to path, creating its folder if needed.
func (p *Page) Write(path string) error {
	p.mu.Lock()
	data := pageData{Kind: p.kind, Cards: p.cards, Frames: append([]FrameEvent{}, p.frames...), Done: append([]DoneEvent{}, p.done...)}
	p.mu.Unlock()
	order := map[string]int{}
	for i, c := range data.Cards {
		order[c.ID] = i
	}
	sort.SliceStable(data.Frames, func(i, j int) bool {
		a, b := data.Frames[i], data.Frames[j]
		if order[a.Card] != order[b.Card] {
			return order[a.Card] < order[b.Card]
		}
		return a.Index < b.Index
	})
	grids := map[string]gridArt{}
	for _, c := range data.Cards {
		g := art.Grid(c.Size)
		key := fmt.Sprint(g)
		if _, ok := grids[key]; ok {
			continue
		}
		png, err := fs.ReadFile(art.Assets(), fmt.Sprintf("tree-%d.png", g))
		if err != nil {
			continue // no grid for this size; the page draws the plain layout
		}
		bulbs, err := fs.ReadFile(art.Assets(), fmt.Sprintf("bulbs-%d.json", g))
		if err != nil {
			return err
		}
		grids[key] = gridArt{Background: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), Bulbs: bulbs}
	}
	// json.Marshal escapes <, > and &, so no value can close the script tags.
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return err
	}
	artJSON, err := json.Marshal(grids)
	if err != nil {
		return err
	}
	read := func(name string) string {
		b, err := static.ReadFile("static/" + name)
		if err != nil {
			panic(err)
		}
		return string(b)
	}
	out := strings.NewReplacer(
		"{{TITLE}}", html.EscapeString("hth "+data.Kind),
		"{{CSS}}", read("viewer.css"),
		"{{ART}}", string(artJSON),
		"{{DATA}}", string(dataJSON),
		"{{JS}}", read("tree.js")+"\n"+read("viewer.js"),
	).Replace(read("page.html"))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(out), 0o644)
}

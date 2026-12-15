package main

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/volcanicll/diffscope/internal/agent"
)

// Settings are the user's preferences, in ~/.diffscope/diffscope.jsonc.
type Settings struct {
	CodeFontFamily      string `json:"codeFontFamily"`
	CodeFontSize        int    `json:"codeFontSize"`
	CopyCommentsOnClose bool   `json:"copyCommentsOnClose"`
	DiffStyle           string `json:"diffStyle"` // split or unified
	EditorCommand       string `json:"editorCommand"`
	// GithubToken reads and reviews pull requests; empty, the token of
	// the GitHub CLI is used.
	GithubToken string `json:"githubToken"`
	// AIAgent reviews changes when aiReviewEnabled: claude, codex,
	// opencode or pi, or empty for the first installed. AIModel is the
	// model it uses, of any of its providers, as the AI Review card
	// chooses it; empty for its own default, which for OpenCode is the one
	// its own interface starts with.
	AIAgent              string `json:"aiAgent"`
	AIModel              string `json:"aiModel"`
	ReviewCommentsPrefix string `json:"reviewCommentsPrefix"`
	// SidebarPosition is accepted for older configs; the navigator stays
	// beside the rail, on the left.
	SidebarPosition  string `json:"sidebarPosition"`
	TerminalPosition string `json:"terminalPosition"` // bottom or right
	ShowWhitespace   bool   `json:"showWhitespace"`
	Theme            string `json:"theme"` // system, light or dark
	WordWrap         bool   `json:"wordWrap"`
}

func defaultSettings() Settings {
	return Settings{
		CodeFontSize:         13,
		DiffStyle:            "split",
		ReviewCommentsPrefix: "# Address these Review Comments",
		SidebarPosition:      "left",
		TerminalPosition:     "bottom",
		Theme:                "system",
	}
}

// normalize keeps the settings within what they may be.
func (s *Settings) normalize() {
	d := defaultSettings()
	s.CodeFontFamily = strings.TrimSpace(s.CodeFontFamily)
	if s.CodeFontSize == 0 {
		s.CodeFontSize = d.CodeFontSize
	}
	s.CodeFontSize = min(max(s.CodeFontSize, 10), 32)
	if s.DiffStyle != "split" && s.DiffStyle != "unified" {
		s.DiffStyle = d.DiffStyle
	}
	if s.SidebarPosition != "left" && s.SidebarPosition != "right" {
		s.SidebarPosition = d.SidebarPosition
	}
	if s.TerminalPosition != "bottom" && s.TerminalPosition != "right" {
		s.TerminalPosition = d.TerminalPosition
	}
	if s.Theme != "system" && s.Theme != "light" && s.Theme != "dark" {
		s.Theme = d.Theme
	}
	if s.ReviewCommentsPrefix == "" {
		s.ReviewCommentsPrefix = d.ReviewCommentsPrefix
	}
	s.GithubToken = strings.TrimSpace(s.GithubToken)
	s.AIModel = strings.TrimSpace(s.AIModel)
	if _, ok := agent.ByName(s.AIAgent); !ok {
		s.AIAgent = ""
	}
}

// config holds the settings, shared by the windows, and keeps them in
// step with the file.
type config struct {
	mu       sync.Mutex
	path     string
	settings Settings
	modTime  time.Time
	onChange map[int]func(Settings)
	nextID   int
}

var cfg = newConfig()

func newConfig() *config {
	home, _ := os.UserHomeDir()
	c := &config{path: filepath.Join(home, ".diffscope", "diffscope.jsonc"), settings: defaultSettings()}
	c.load()
	return c
}

func (c *config) Get() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings
}

// Update changes the settings and writes them.
func (c *config) Update(fn func(s *Settings)) {
	c.mu.Lock()
	fn(&c.settings)
	c.settings.normalize()
	s := c.settings
	c.mu.Unlock()
	c.write(s)
	c.notify(s)
}

// OnChange calls fn whenever the settings change, from any goroutine, and
// returns a function that stops it.
func (c *config) OnChange(fn func(Settings)) (off func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.onChange == nil {
		c.onChange = map[int]func(Settings){}
	}
	c.nextID++
	id := c.nextID
	c.onChange[id] = fn
	return func() {
		c.mu.Lock()
		delete(c.onChange, id)
		c.mu.Unlock()
	}
}

func (c *config) notify(s Settings) {
	c.mu.Lock()
	fns := make([]func(Settings), 0, len(c.onChange))
	for _, fn := range c.onChange {
		fns = append(fns, fn)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn(s)
	}
}

func (c *config) load() bool {
	fi, err := os.Stat(c.path)
	if err != nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if fi.ModTime().Equal(c.modTime) {
		return false
	}
	c.modTime = fi.ModTime()
	data, err := os.ReadFile(c.path)
	if err != nil {
		return false
	}
	var file struct {
		Settings json.RawMessage `json:"settings"`
	}
	if err := json.Unmarshal(stripJSONC(data), &file); err != nil {
		log.Printf(cliName+": %s: %v", c.path, err)
		return false
	}
	s := defaultSettings()
	if len(file.Settings) > 0 {
		// Fields of the wrong type keep their defaults.
		var fields map[string]json.RawMessage
		json.Unmarshal(file.Settings, &fields)
		for k, v := range fields {
			one, _ := json.Marshal(map[string]json.RawMessage{k: v})
			json.Unmarshal(one, &s)
		}
	}
	s.normalize()
	c.settings = s
	return true
}

func (c *config) write(s Settings) {
	data, err := json.MarshalIndent(map[string]any{"settings": s}, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return
	}
	if err := os.WriteFile(c.path, append(data, '\n'), 0o644); err != nil {
		log.Printf(cliName+": %v", err)
		return
	}
	if fi, err := os.Stat(c.path); err == nil {
		c.mu.Lock()
		c.modTime = fi.ModTime()
		c.mu.Unlock()
	}
}

// ensure writes the file with the defaults when there is none, for the
// user to edit.
func (c *config) ensure() string {
	if _, err := os.Stat(c.path); err != nil {
		c.write(c.Get())
	}
	return c.path
}

// watch reads the file again when it changes.
func (c *config) watch() {
	go func() {
		for range time.Tick(time.Second) {
			if c.load() {
				c.notify(c.Get())
			}
		}
	}()
}

// stripJSONC removes the comments and trailing commas of JSONC.
func stripJSONC(data []byte) []byte {
	var out bytes.Buffer
	inString := false
	for i := 0; i < len(data); i++ {
		ch := data[i]
		if inString {
			out.WriteByte(ch)
			if ch == '\\' && i+1 < len(data) {
				i++
				out.WriteByte(data[i])
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		switch {
		case ch == '"':
			inString = true
			out.WriteByte(ch)
		case ch == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			out.WriteByte('\n')
		case ch == '/' && i+1 < len(data) && data[i+1] == '*':
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++
		case ch == ',':
			// A comma before a closing bracket goes.
			j := i + 1
			for j < len(data) && (data[j] == ' ' || data[j] == '\t' || data[j] == '\n' || data[j] == '\r') {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
			out.WriteByte(ch)
		default:
			out.WriteByte(ch)
		}
	}
	return out.Bytes()
}

// store keeps what the app remembers apart from the settings: the files
// viewed in each repository, and the layout of the window.
type store struct {
	mu   sync.Mutex
	path string
	data storeData
}

type storeData struct {
	// Viewed maps repository roots to the fingerprints of the files
	// viewed, by path.
	Viewed       map[string]map[string]string `json:"viewed"`
	SidebarWidth float32                      `json:"sidebarWidth"`
	SidebarShown *bool                        `json:"sidebarShown"`
	// Recent are the repositories opened, the last first: File → Open
	// Recent lists them, and the app opens the first when started without
	// one, from the Dock.
	Recent []string `json:"recent"`
	// LastRepository is the repository opened last, as kept before Recent.
	LastRepository string `json:"lastRepository,omitempty"`
	// The terminal: whether its panel shows, how tall the review above it
	// is, and how wide the panel beside it is.
	TermShown *bool   `json:"termShown"`
	TermSplit float32 `json:"termSplit"`
	TermWidth float32 `json:"termWidth"`
	// UI state is per repository so switching windows restores the review context.
	LastTab       map[string]int    `json:"lastTab,omitempty"`
	LastStage     map[string]int    `json:"lastStage,omitempty"`
	CommitSubject map[string]string `json:"commitSubject,omitempty"`
	CommitBody    map[string]string `json:"commitBody,omitempty"`
}

// maxRecent is how many repositories File → Open Recent lists.
const maxRecent = 10

var state = &store{}

func (s *store) open() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	s.path = filepath.Join(dir, "state.json")
	if data, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(data, &s.data)
	}
	if s.data.Viewed == nil {
		s.data.Viewed = map[string]map[string]string{}
	}
	if s.data.LastTab == nil {
		s.data.LastTab = map[string]int{}
	}
	if s.data.LastStage == nil {
		s.data.LastStage = map[string]int{}
	}
	if s.data.CommitSubject == nil {
		s.data.CommitSubject = map[string]string{}
	}
	if s.data.CommitBody == nil {
		s.data.CommitBody = map[string]string{}
	}
	if len(s.data.Recent) == 0 && s.data.LastRepository != "" {
		s.data.Recent = []string{s.data.LastRepository}
	}
	s.data.LastRepository = ""
}

func (s *store) viewed(root string) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]string{}
	for k, v := range s.data.Viewed[root] {
		out[k] = v
	}
	return out
}

func (s *store) setViewed(root, path, fingerprint string) {
	s.mu.Lock()
	if s.data.Viewed == nil {
		s.data.Viewed = map[string]map[string]string{}
	}
	m := s.data.Viewed[root]
	if m == nil {
		m = map[string]string{}
		s.data.Viewed[root] = m
	}
	if fingerprint == "" {
		delete(m, path)
	} else {
		m[path] = fingerprint
	}
	s.mu.Unlock()
	s.save()
}

func (s *store) layout() (width float32, shown bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	width, shown = s.data.SidebarWidth, true
	if width == 0 {
		width = 280
	}
	if s.data.SidebarShown != nil {
		shown = *s.data.SidebarShown
	}
	return
}

func (s *store) setLayout(width float32, shown bool) {
	s.mu.Lock()
	s.data.SidebarWidth, s.data.SidebarShown = width, &shown
	s.mu.Unlock()
	s.save()
}

// termLayout is whether the terminal panel shows, how tall the review
// above it is, and how wide the panel beside it is.
func (s *store) termLayout() (split, width float32, shown bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	split, width, shown = s.data.TermSplit, s.data.TermWidth, false
	if s.data.TermShown != nil {
		shown = *s.data.TermShown
	}
	return
}

func (s *store) setTermLayout(split, width float32, shown bool) {
	s.mu.Lock()
	s.data.TermSplit, s.data.TermWidth, s.data.TermShown = split, width, &shown
	s.mu.Unlock()
	s.save()
}

func (s *store) uiState(root string) (tab, stage int, subject, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tab, stage = s.data.LastTab[root], s.data.LastStage[root]
	subject, body = s.data.CommitSubject[root], s.data.CommitBody[root]
	return
}

func (s *store) setUIState(root string, tab, stage int, subject, body string) {
	s.mu.Lock()
	if s.data.LastTab == nil {
		s.data.LastTab = map[string]int{}
	}
	if s.data.LastStage == nil {
		s.data.LastStage = map[string]int{}
	}
	if s.data.CommitSubject == nil {
		s.data.CommitSubject = map[string]string{}
	}
	if s.data.CommitBody == nil {
		s.data.CommitBody = map[string]string{}
	}
	s.data.LastTab[root], s.data.LastStage[root] = tab, stage
	s.data.CommitSubject[root], s.data.CommitBody[root] = subject, body
	s.mu.Unlock()
	s.save()
}

// recent returns the repositories opened, the last first.
func (s *store) recent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.data.Recent)
}

// addRecent puts a repository first among the recent ones, and reports
// whether that changed them.
func (s *store) addRecent(root string) bool {
	s.mu.Lock()
	if len(s.data.Recent) > 0 && s.data.Recent[0] == root {
		s.mu.Unlock()
		return false
	}
	recent := slices.DeleteFunc(slices.Clone(s.data.Recent), func(r string) bool { return r == root })
	recent = slices.Insert(recent, 0, root)
	s.data.Recent = recent[:min(len(recent), maxRecent)]
	s.mu.Unlock()
	s.save()
	return true
}

func (s *store) clearRecent() {
	s.mu.Lock()
	s.data.Recent = nil
	s.mu.Unlock()
	s.save()
}

func (s *store) save() {
	if s.path == "" {
		return
	}
	s.mu.Lock()
	data, err := json.Marshal(s.data)
	s.mu.Unlock()
	if err == nil {
		os.WriteFile(s.path, data, 0o644)
	}
}

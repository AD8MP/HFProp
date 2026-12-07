package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Named parameter sets ("setups") are stored as JSON files in a "settings"
// folder beside the program (or in %APPDATA% if that folder is read-only).
// last.txt remembers the most recently saved setup, which is loaded at start.

var (
	settingsMu  sync.Mutex
	settingsDir string
)

func setupSettingsDir() string {
	try := func(d string) bool {
		if err := os.MkdirAll(d, 0755); err != nil {
			return false
		}
		t := filepath.Join(d, ".write-test")
		if err := os.WriteFile(t, []byte("ok"), 0644); err != nil {
			return false
		}
		os.Remove(t)
		return true
	}
	d := filepath.Join(exeDir, "settings")
	if try(d) {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	d = filepath.Join(base, "HFPropagation-AD8MP", "settings")
	try(d)
	return d
}

func cleanName(n string) string {
	n = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(n), ".json"))
	var b strings.Builder
	for _, r := range n {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == ' ', r == '-', r == '_', r == '.', r == '(', r == ')':
			b.WriteRune(r)
		}
	}
	s := strings.Trim(b.String(), " .")
	if len(s) > 60 {
		s = s[:60]
	}
	if strings.EqualFold(s, "last") {
		s = "last setup"
	}
	return s
}

func listSetups() []string {
	out := []string{}
	ents, _ := os.ReadDir(settingsDir)
	for _, e := range ents {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
			out = append(out, strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

func lastSetup() string {
	b, err := os.ReadFile(filepath.Join(settingsDir, "last.txt"))
	if err != nil {
		return newestSetup()
	}
	n := cleanName(string(b))
	if _, err := os.Stat(filepath.Join(settingsDir, n+".json")); err == nil && n != "" {
		return n
	}
	return newestSetup()
}

// newestSetup is used when the last-saved setup was deleted.
func newestSetup() string {
	best, bt := "", int64(0)
	for _, n := range listSetups() {
		if fi, err := os.Stat(filepath.Join(settingsDir, n+".json")); err == nil && fi.ModTime().UnixNano() > bt {
			best, bt = n, fi.ModTime().UnixNano()
		}
	}
	return best
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func handleSettings(w http.ResponseWriter, r *http.Request) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	action := strings.TrimPrefix(r.URL.Path, "/api/settings")
	action = strings.Trim(action, "/")
	name := cleanName(r.URL.Query().Get("name"))
	file := filepath.Join(settingsDir, name+".json")

	switch action {
	case "", "list":
		writeJSON(w, map[string]interface{}{"names": listSetups(), "last": lastSetup(), "dir": settingsDir})

	case "load", "last":
		if action == "last" {
			name = lastSetup()
			if name == "" {
				writeJSON(w, map[string]interface{}{"name": "", "data": nil})
				return
			}
			file = filepath.Join(settingsDir, name+".json")
		}
		if name == "" {
			http.Error(w, "no name", 400)
			return
		}
		b, err := os.ReadFile(file)
		if err != nil || !json.Valid(b) {
			http.Error(w, "setup not found or damaged", 404)
			return
		}
		writeJSON(w, map[string]interface{}{"name": name, "data": json.RawMessage(b), "path": file})

	case "save":
		if r.Method != http.MethodPost || name == "" {
			http.Error(w, "POST with a name required", 400)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil || !json.Valid(b) {
			http.Error(w, "bad data", 400)
			return
		}
		var pretty interface{}
		json.Unmarshal(b, &pretty)
		pb, _ := json.MarshalIndent(pretty, "", "  ")
		if err := os.WriteFile(file, pb, 0644); err != nil {
			http.Error(w, "could not write "+file+": "+err.Error(), 500)
			return
		}
		os.WriteFile(filepath.Join(settingsDir, "last.txt"), []byte(name), 0644)
		writeJSON(w, map[string]interface{}{"name": name, "path": file, "names": listSetups(), "last": name})

	case "delete":
		if r.Method != http.MethodPost || name == "" {
			http.Error(w, "POST with a name required", 400)
			return
		}
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]interface{}{"names": listSetups(), "last": lastSetup()})

	default:
		http.NotFound(w, r)
	}
}

// HF Propagation - AD8MP — HF ionospheric ray-tracing simulator.
// A single self-contained executable: it serves an embedded HTML5 user
// interface on 127.0.0.1, opens it in an app window (Microsoft Edge or
// Chrome in --app mode, else the default browser) and proxies live
// ionosonde / space-weather data from the internet for the UI.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web/index.html
var indexHTML []byte

//go:embed web/HFProp.ico
var iconICO []byte

// Country, Canadian province, US state and county outlines for the
// "Aim at" Map picker (built by tools/build_mapdata.py), so the map
// works offline.
//
//go:embed web/mapdata.json
var mapDataJSON []byte

const version = "1.0"

var (
	lastPing  atomic.Int64
	everPing  atomic.Bool
	client    = &http.Client{Timeout: 15 * time.Second}
	exeDir    string
	landMu    sync.Mutex
	startTime = time.Now()
)

func main() {
	exe, err := os.Executable()
	if err == nil {
		exeDir = filepath.Dir(exe)
	} else {
		exeDir = "."
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fatal("Could not open a local port for the user interface:\n" + err.Error())
	}
	url := fmt.Sprintf("http://%s/", ln.Addr().String())

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(indexHTML)
	})
	mux.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/x-icon")
		w.Write(iconICO)
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		everPing.Store(true)
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/bye", func(w http.ResponseWriter, r *http.Request) {
		// Window closing (or reloading). Exit soon unless a new ping arrives.
		lastPing.Store(time.Now().Unix() - 170)
		w.Write([]byte("bye"))
	})
	mux.HandleFunc("/api/live", handleLive)
	mux.HandleFunc("/api/land", handleLand)
	mux.HandleFunc("/api/mapdata", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "max-age=86400")
		w.Write(mapDataJSON)
	})
	settingsDir = setupSettingsDir()
	mux.HandleFunc("/api/settings", handleSettings)
	mux.HandleFunc("/api/settings/", handleSettings)

	go func() {
		if err := http.Serve(ln, mux); err != nil {
			fatal("Web server stopped: " + err.Error())
		}
	}()

	// Watchdog: quit when the UI window has gone away.
	go func() {
		for {
			time.Sleep(5 * time.Second)
			if everPing.Load() {
				if time.Now().Unix()-lastPing.Load() > 180 {
					os.Exit(0)
				}
			} else if time.Since(startTime) > 5*time.Minute {
				os.Exit(0)
			}
		}
	}()

	if os.Getenv("ATW_NO_BROWSER") != "" {
		fmt.Println("Serving on", url)
		select {}
	}
	openUI(url) // blocks while an app window is open, when possible
	select {}
}

// ---------------------------------------------------------------- live data

type station struct {
	Name   string   `json:"name"`
	Code   string   `json:"code"`
	Lat    float64  `json:"lat"`
	Lon    float64  `json:"lon"`
	Time   string   `json:"time"`
	FoF2   *float64 `json:"fof2"`
	MUFD   *float64 `json:"mufd"`
	HmF2   *float64 `json:"hmf2"`
	MD     *float64 `json:"md"`
	FoE    *float64 `json:"foe"`
	CS     *float64 `json:"cs"`
	Source string   `json:"source"`
}

type liveResp struct {
	Fetched  string    `json:"fetched"`
	Stations []station `json:"stations"`
	SFI      *float64  `json:"sfi"`
	SFITime  string    `json:"sfiTime"`
	Kp       *float64  `json:"kp"`
	KpTime   string    `json:"kpTime"`
	Errors   []string  `json:"errors"`
}

func num(v interface{}) *float64 {
	switch t := v.(type) {
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return nil
		}
		return &t
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		if err != nil {
			return nil
		}
		return &f
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return nil
		}
		return &f
	}
	return nil
}

func str(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return ""
}

func getJSON(url string) (interface{}, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "HFPropagation-AD8MP/"+version)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	var v interface{}
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("%s: %v", url, err)
	}
	return v, nil
}

func fetchStations() ([]station, error) {
	v, err := getJSON("https://prop.kc2g.com/api/stations.json")
	if err != nil {
		return nil, err
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil, fmt.Errorf("ionosonde data: unexpected format")
	}
	out := []station{}
	for _, e := range arr {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		st, _ := m["station"].(map[string]interface{})
		if st == nil {
			continue
		}
		lat, lon := num(st["latitude"]), num(st["longitude"])
		if lat == nil || lon == nil {
			continue
		}
		lo := *lon
		for lo > 180 {
			lo -= 360
		}
		for lo < -180 {
			lo += 360
		}
		out = append(out, station{
			Name: str(st["name"]), Code: str(st["code"]), Lat: *lat, Lon: lo,
			Time: str(m["time"]), FoF2: num(m["fof2"]), MUFD: num(m["mufd"]),
			HmF2: num(m["hmf2"]), MD: num(m["md"]), FoE: num(m["foe"]),
			CS: num(m["cs"]), Source: str(m["source"]),
		})
	}
	return out, nil
}

// lastRecord returns the newest record of a NOAA SWPC JSON product, whether it
// is an array of objects or an array of arrays with a header row.
func lastRecord(v interface{}, keys []string) (*float64, string) {
	arr, ok := v.([]interface{})
	if !ok || len(arr) == 0 {
		return nil, ""
	}
	// array of arrays with header
	if hdr, ok := arr[0].([]interface{}); ok {
		idx, tIdx := -1, -1
		for i, h := range hdr {
			hs := strings.ToLower(str(h))
			for _, k := range keys {
				if hs == strings.ToLower(k) && idx < 0 {
					idx = i
				}
			}
			if hs == "time_tag" {
				tIdx = i
			}
		}
		for j := len(arr) - 1; j >= 1 && idx >= 0; j-- {
			row, ok := arr[j].([]interface{})
			if !ok || idx >= len(row) {
				continue
			}
			if f := num(row[idx]); f != nil {
				t := ""
				if tIdx >= 0 && tIdx < len(row) {
					t = str(row[tIdx])
				}
				return f, t
			}
		}
		return nil, ""
	}
	// array of objects: pick the latest time_tag having a value
	var best *float64
	bestT := ""
	for _, e := range arr {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		var f *float64
		for _, k := range keys {
			if f = num(m[k]); f != nil {
				break
			}
		}
		if f == nil {
			continue
		}
		t := str(m["time_tag"])
		if best == nil || t >= bestT {
			best, bestT = f, t
		}
	}
	return best, bestT
}

func handleLive(w http.ResponseWriter, r *http.Request) {
	res := liveResp{Fetched: time.Now().UTC().Format(time.RFC3339), Errors: []string{}}
	var wg sync.WaitGroup
	var mu sync.Mutex
	addErr := func(e error) { mu.Lock(); res.Errors = append(res.Errors, e.Error()); mu.Unlock() }

	wg.Add(3)
	go func() {
		defer wg.Done()
		s, err := fetchStations()
		if err != nil {
			addErr(err)
			return
		}
		mu.Lock()
		res.Stations = s
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		v, err := getJSON("https://services.swpc.noaa.gov/json/f107_cm_flux.json")
		if err != nil {
			addErr(err)
			return
		}
		// The standard daily index is the Penticton local-noon (20 UT) reading;
		// the morning and afternoon readings are only checks. Use Noon when present.
		if arr, ok := v.([]interface{}); ok {
			noon := []interface{}{}
			for _, e := range arr {
				if m, ok := e.(map[string]interface{}); ok && strings.EqualFold(str(m["reporting_schedule"]), "Noon") {
					noon = append(noon, e)
				}
			}
			if len(noon) > 0 {
				v = noon
			}
		}
		f, t := lastRecord(v, []string{"flux"})
		mu.Lock()
		res.SFI, res.SFITime = f, t
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		v, err := getJSON("https://services.swpc.noaa.gov/products/noaa-planetary-k-index.json")
		var f *float64
		t := ""
		if err == nil {
			f, t = lastRecord(v, []string{"Kp", "kp_index", "estimated_kp", "kp"})
		}
		if f == nil {
			v2, err2 := getJSON("https://services.swpc.noaa.gov/json/planetary_k_index_1m.json")
			if err2 == nil {
				f, t = lastRecord(v2, []string{"estimated_kp", "kp_index", "Kp", "kp"})
			} else if err != nil {
				addErr(err2)
			}
		}
		mu.Lock()
		res.Kp, res.KpTime = f, t
		mu.Unlock()
	}()
	wg.Wait()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

// Coastline outlines for the world map (downloaded once, cached beside the exe).
func handleLand(w http.ResponseWriter, r *http.Request) {
	landMu.Lock()
	defer landMu.Unlock()
	cache := filepath.Join(exeDir, "land110m.json")
	if b, err := os.ReadFile(cache); err == nil && len(b) > 1000 {
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
		return
	}
	urls := []string{
		"https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_110m_land.geojson",
		"https://cdn.jsdelivr.net/npm/world-atlas@2/land-110m.json",
	}
	for _, u := range urls {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", "HFPropagation-AD8MP/"+version)
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 || !json.Valid(b) {
			continue
		}
		os.WriteFile(cache, b, 0644) // best effort
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
		return
	}
	http.Error(w, "map outlines unavailable (offline?)", 502)
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"
)

var (
	GitCommit = "dev"
	BuildTime = "dev"
	Version   = "0.1.0"
)

type Info struct {
	OK        bool      `json:"ok"`
	Service   string    `json:"service"`
	Hostname  string    `json:"hostname"`
	GoVersion string    `json:"go_version"`
	GOOS      string    `json:"go_os"`
	GOARCH    string    `json:"go_arch"`
	TimeUTC   time.Time `json:"time_utc"`
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	hn, _ := os.Hostname()
	resp := Info{
		OK:        true,
		Service:   "api",
		Hostname:  hn,
		GoVersion: runtime.Version(),
		GOOS:      runtime.GOOS,
		GOARCH:    runtime.GOARCH,
		TimeUTC:   time.Now().UTC(),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintln(w, "ok")
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"version":    Version,
		"git_commit": GitCommit,
		"build_time": BuildTime,
	})
}

func main() {
	// Exposes /info (JSON) and /healthz (plain text), listens on :8081.
	http.HandleFunc("/info", infoHandler)
	http.HandleFunc("/healthz", healthHandler)
	http.HandleFunc("/version", versionHandler)
	if err := http.ListenAndServe(":8081", nil); err != nil {
		panic(err)
	}
}

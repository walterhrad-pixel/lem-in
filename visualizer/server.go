package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// globalData holds the parsed colony — shared between handlers
var globalData *ColonyData

// handleIndex serves the HTML page with colony data embedded as JSON
func handleIndex(w http.ResponseWriter, r *http.Request) {
	jsonBytes, err := json.Marshal(globalData)
	if err != nil {
		http.Error(w, "json marshal error", 500)
		return
	}

	// use strings.Replace instead of fmt.Sprintf to avoid % interpretation issues
	page := strings.Replace(htmlTemplate, "COLONY_DATA_PLACEHOLDER", string(jsonBytes), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}

// handleTurns streams each turn to the browser via Server-Sent Events
// one turn every 600ms so the animation has time to play
func handleTurns(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", 500)
		return
	}

	for _, turn := range globalData.Turns {
		// stop streaming if browser disconnected
		select {
		case <-r.Context().Done():
			return
		default:
		}

		b, _ := json.Marshal(turn)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
		time.Sleep(600 * time.Millisecond)
	}
}

// openBrowser opens the given URL in the default browser
// handles Linux, macOS, and Windows
func openBrowser(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		fmt.Println("open your browser at", url)
		return
	}

	exec.Command(cmd, args...).Start()
}
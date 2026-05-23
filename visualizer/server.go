package main

import (
	"fmt"
	"os/exec"
	"net/http"
	"encoding/json"
	"runtime"
	"time"
)

var globalData *ColonyData

func handleIndex(w http.ResponseWriter, r *http.Request) {
	jsonBytes, err := json.Marshal(globalData)
	if err != nil {
		http.Error(w, "json marshal error", 500)
		return
	}
	page := fmt.Sprintf(htmlTemplate, string(jsonBytes))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, page)
}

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
		select {
		case <-r.Context().Done():
			return
		default:
		}

		b, _ := json.Marshal(turn)
		fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
		time.Sleep(600* time.Millisecond)
	}
}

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
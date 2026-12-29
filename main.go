package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed panel.html
var panel []byte

func main() {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		fmt.Println(e)
		return
	}
	id := make([]byte, 24)
	rand.Read(id)
	token := hex.EncodeToString(id)
	host := l.Addr().String()
	origin := "http://" + host
	page := origin + "/#" + token
	var mu sync.Mutex
	busy := false
	status := "Select the root of a backed-up card."
	var stop context.CancelFunc
	last := time.Now()
	quit := make(chan bool, 1)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != host {
			http.Error(w, "Wrong address", 403)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(panel)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Retrofabs") != token {
			http.Error(w, "Session denied", 403)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		last = time.Now()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/scan":
			json.NewEncoder(w).Encode(discover())
			return
		case "/stop":
			if stop != nil {
				stop()
			}
		case "/quit":
			if !busy {
				select {
				case quit <- true:
				default:
				}
			}
		case "/run":
			var q struct {
				Path, Action string
				Artwork      bool
			}
			if busy || json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&q) != nil {
				http.Error(w, "Cannot start", 409)
				return
			}
			if strings.HasPrefix(q.Path, "\\\\") || strings.HasPrefix(q.Path, "//") {
				http.Error(w, "Use a local card", 400)
				return
			}
			busy = true
			status = "Checking card…"
			ctx, cancel := context.WithCancel(context.Background())
			stop = cancel
			go func() {
				defer cancel()
				update := func(s string) { mu.Lock(); status = s; mu.Unlock() }
				c := card(q.Path)
				msg, err := c.run(q.Action)
				if err != nil {
					msg = "Stopped · " + err.Error()
				} else if q.Action == "install" && q.Artwork {
					update(msg + " Scanning folders…")
					result, ae := c.art(ctx, update)
					if ae != nil {
						result = "Artwork paused · " + ae.Error()
					}
					msg += " " + result
				}
				mu.Lock()
				busy = false
				stop = nil
				status = msg
				last = time.Now()
				mu.Unlock()
			}()
		case "/status":
		default:
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"busy": busy, "message": status})
	})
	srv := http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
	go srv.Serve(l)
	fmt.Println("Retrofabs 1.1 RC1 - keep this window open. If the browser does not open, use", page)
	if os.Getenv("RF_NO_BROWSER") == "" {
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			cmd = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", page)
		case "darwin":
			cmd = exec.Command("/usr/bin/open", page)
		default:
			cmd = exec.Command("xdg-open", page)
		}
		if cmd.Start() == nil {
			go cmd.Wait()
		}
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-quit:
			srv.Shutdown(context.Background())
			return
		case <-tick.C:
			mu.Lock()
			idle := !busy && time.Since(last) > 10*time.Minute
			mu.Unlock()
			if idle {
				srv.Close()
				return
			}
		}
	}
}

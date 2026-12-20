package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/acme/autocert"
)

//go:embed web/*
var assets embed.FS

func (a *app) serve() {
	o := a.opts
	srv := http.Server{Addr: net.JoinHostPort(o.WebHost, strconv.Itoa(o.WebPort)), Handler: a.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	if o.AutoTLS {
		mgr := autocert.Manager{Prompt: autocert.AcceptTOS, HostPolicy: autocert.HostWhitelist(o.Domain), Cache: autocert.DirCache(filepath.Join(o.Dir, "acme"))}
		srv.TLSConfig = mgr.TLSConfig()
		log.Fatal(srv.ListenAndServeTLS("", ""))
	}
	if o.Cert != "" {
		log.Fatal(srv.ListenAndServeTLS(o.Cert, o.Key))
	}
	log.Fatal(srv.ListenAndServe())
}
func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func (a *app) handler() http.Handler {
	web, _ := fs.Sub(assets, "web")
	files := http.StripPrefix(a.creds.Path, http.FileServer(http.FS(web)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		path, ok := strings.CutPrefix(r.URL.Path, a.creds.Path)
		if !ok {
			http.NotFound(w, r)
			return
		}
		if path == "" || path == "app.js" || path == "style.css" || path == "mark.svg" || path == "vazirmatn.woff2" {
			files.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-Matsurify") != "1" || r.Method != "POST" {
			http.NotFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if path == "login" {
			var form struct{ Username, Password string }
			if dec.Decode(&form) != nil || !equal(form.Username, a.creds.Username) || !equal(form.Password, a.creds.Password) {
				time.Sleep(500 * time.Millisecond)
				http.Error(w, "Invalid credentials", 401)
				return
			}
			a.mu.Lock()
			defer a.mu.Unlock()
			for k, expiry := range a.sessions {
				if time.Now().After(expiry) {
					delete(a.sessions, k)
				}
			}
			if len(a.sessions) >= 32 {
				http.Error(w, "Too many sessions", 429)
				return
			}
			session := token(32)
			a.sessions[session] = time.Now().Add(12 * time.Hour)
			http.SetCookie(w, &http.Cookie{Name: "msf", Path: a.creds.Path, Value: session, MaxAge: 43200, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
			return
		}
		cookie, err := r.Cookie("msf")
		a.mu.Lock()
		defer a.mu.Unlock()
		if err != nil || time.Now().After(a.sessions[cookie.Value]) {
			http.Error(w, "Sign in", 401)
			return
		}
		switch path {
		case "logout":
			delete(a.sessions, cookie.Value)
			http.SetCookie(w, &http.Cookie{Name: "msf", Path: a.creds.Path, MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		case "status":
			s := a.state
			s.HasLink = a.settings.Link != ""
			s.Policy = a.settings.Policy
			s.Telegram = a.settings.TelegramToken != ""
			s.Webhook = a.settings.Webhook != ""
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(s)
		case "test":
			a.recordLocked("Test notification", true)
		case "settings", "refresh", "check", "speed":
			if a.state.Busy != "" || len(a.wake) > 0 {
				http.Error(w, "Busy, retry shortly", 409)
				return
			}
			if path == "settings" {
				// Omitted fields keep their saved values. Never send secrets back to the browser.
				var changes struct {
					Link, TelegramToken, ChatID, Webhook *string
					Policy                               *policy
				}
				if dec.Decode(&changes) != nil {
					http.Error(w, "Invalid settings", 400)
					return
				}
				s := a.settings
				if changes.Link != nil {
					s.Link = *changes.Link
				}
				if changes.Policy != nil {
					s.Policy = *changes.Policy
				}
				if changes.TelegramToken != nil {
					s.TelegramToken = *changes.TelegramToken
				}
				if changes.ChatID != nil {
					s.ChatID = *changes.ChatID
				}
				if changes.Webhook != nil {
					s.Webhook = *changes.Webhook
				}
				if err := s.validate(); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				if a.opts.write("settings.json", s) != nil {
					http.Error(w, "Cannot save settings", 500)
					return
				}
				changed := s.Link != a.settings.Link
				if changes.Policy != nil && (s.Policy.Mode == "pin" || s.Policy.Mode == "only") {
					// Revoke existing tunnels too when an operator imposes a strict route.
					for conn := range a.clients {
						conn.Close()
					}
				}
				a.settings = s
				if changed {
					a.core.stop()
					a.core = nil
					a.state.Nodes = nil
					a.state.Quota = quota{}
					a.state.Skipped = 0
					a.state.Fetched = time.Time{}
					a.state.Checked = time.Time{}
				}
				a.selectLocked()
				a.recordLocked("Settings saved", false)
				if !changed || s.Link == "" {
					return
				}
				path = "refresh"
			}
			if path == "speed" {
				var req struct{ ID string }
				if dec.Decode(&req) != nil {
					http.Error(w, "Invalid node", 400)
					return
				}
				found := false
				for _, n := range a.state.Nodes {
					if n.ID == req.ID {
						found = true
						break
					}
				}
				if !found {
					http.Error(w, "Unknown node", 400)
					return
				}
				path = "speed/" + req.ID
			}
			a.state.Busy = "queued"
			a.wake <- path
		default:
			http.NotFound(w, r)
		}
	})
}

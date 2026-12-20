package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

var version = "dev"

func env(key, def string) string { return fallback(os.Getenv(key), def) }
func number(key string, def, minVal, maxVal int) int {
	n, err := strconv.Atoi(env(key, strconv.Itoa(def)))
	if err != nil || n < minVal || n > maxVal {
		log.Fatalf("invalid %s", key)
	}
	return n
}
func duration(key, def string, minVal time.Duration) time.Duration {
	d, err := time.ParseDuration(env(key, def))
	if err != nil || d < minVal {
		log.Fatalf("invalid %s", key)
	}
	return d
}
func token(size int) string {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

type options struct {
	Dir, Binary, Host, WebHost, Domain, Cert, Key, Probe, Speed, User, Pass string
	HTTP, SOCKS, WebPort, Workers                                           int
	Web, AutoTLS                                                            bool
	Interval, Refresh, Timeout                                              time.Duration
}

func bundledXray() string {
	if exe, err := os.Executable(); err == nil {
		binary := filepath.Join(filepath.Dir(exe), "xray")
		if info, err := os.Stat(binary); err == nil && info.Mode().IsRegular() {
			return binary
		}
	}
	return "xray"
}

func loadOptions() options {
	o := options{
		Dir: env("DATA_DIR", "./data"), Binary: env("XRAY_BIN", bundledXray()), Host: env("PROXY_BIND", "127.0.0.1"),
		HTTP: number("HTTP_PORT", 8080, 1, 65535), SOCKS: number("SOCKS_PORT", 1080, 1, 65535),
		Web: env("WEB_ENABLED", "true") != "false", WebHost: env("WEB_BIND", "127.0.0.1"), WebPort: number("WEB_PORT", 9090, 1, 65535),
		Domain: os.Getenv("DOMAIN"), Cert: os.Getenv("TLS_CERT"), Key: os.Getenv("TLS_KEY"), AutoTLS: os.Getenv("AUTO_TLS") == "true",
		Probe: env("PROBE_URL", "https://www.gstatic.com/generate_204"), Speed: env("SPEED_URL", "https://speed.cloudflare.com/__down?bytes=2000000"),
		Workers: number("WORKERS", 4, 1, 16), Interval: duration("CHECK_INTERVAL", "1m", 5*time.Second), Refresh: duration("REFRESH_INTERVAL", "30m", time.Minute), Timeout: duration("PROBE_TIMEOUT", "6s", time.Second),
		User: os.Getenv("PROXY_USER"), Pass: os.Getenv("PROXY_PASS")}
	if (o.User == "") != (o.Pass == "") || len(o.User) > 255 || len(o.Pass) > 255 || strings.Contains(o.User, ":") {
		log.Fatal("invalid proxy credentials")
	}
	for _, key := range []string{"WEB_ENABLED", "AUTO_TLS", "PRINT_ACCESS"} {
		if v := os.Getenv(key); v != "" && v != "true" && v != "false" {
			log.Fatalf("set %s to true or false", key)
		}
	}
	if o.AutoTLS && (o.Domain == "" || o.Cert != "") {
		log.Fatal("AUTO_TLS requires DOMAIN and no TLS_CERT")
	}
	if (o.Cert == "") != (o.Key == "") {
		log.Fatal("set both TLS_CERT and TLS_KEY")
	}
	return o
}

type policy struct {
	Mode      string
	Locations []string
	Pinned    string
}
type settings struct {
	Link                           string
	Policy                         policy
	TelegramToken, ChatID, Webhook string
}
type credentials struct{ Username, Password, Path, ProxyUser, ProxyPass string }
type event struct {
	At      time.Time
	Message string
}
type status struct {
	Version                               string
	HTTP, SOCKS                           int
	HasLink, Telegram, Webhook, ProxyAuth bool
	Policy                                policy
	Nodes                                 []node
	Quota                                 quota
	Active, Busy                          string
	Events                                []event
	Checked, Fetched                      time.Time
	Skipped                               int
}
type app struct {
	mu       sync.RWMutex
	opts     options
	creds    credentials
	settings settings
	state    status
	active   node
	core     *core
	wake     chan string
	alerts   chan event
	sessions map[string]time.Time
	clients  map[net.Conn]struct{}
}

func (o options) read(file string, v any) error {
	b, err := os.ReadFile(filepath.Join(o.Dir, file))
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
func (o options) write(file string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(o.Dir, ".new-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(o.Dir, file))
}

var country = regexp.MustCompile(`^([A-Z]{2}|OTHER)$`)
var botToken = regexp.MustCompile(`^[0-9]+:[a-zA-Z0-9_-]+$`)

func (s *settings) validate() error {
	if s.Link != "" && !subscription.MatchString(s.Link) {
		return errors.New("use https://sub.matsurify.com/<token>")
	}
	switch s.Policy.Mode {
	case "fastest", "first":
	case "prefer", "only":
		if len(s.Policy.Locations) == 0 {
			return errors.New("select locations")
		}
	case "pin":
		if s.Policy.Pinned == "" {
			return errors.New("choose a node")
		}
	default:
		return errors.New("invalid policy")
	}
	for i, c := range s.Policy.Locations {
		c = strings.ToUpper(strings.TrimSpace(c))
		if !country.MatchString(c) {
			return errors.New("use country codes, e.g. DE,NL")
		}
		s.Policy.Locations[i] = c
	}
	if s.Webhook != "" {
		u, err := url.Parse(s.Webhook)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return errors.New("invalid HTTPS webhook")
		}
	}
	if s.TelegramToken != "" && !botToken.MatchString(s.TelegramToken) || (s.ChatID == "") != (s.TelegramToken == "") {
		return errors.New("set Telegram token and chat ID together")
	}
	return nil
}
func initApp(o options) (*app, error) {
	if err := os.MkdirAll(o.Dir, 0700); err != nil {
		return nil, err
	}
	var c credentials
	first := false
	if err := o.read("credentials.json", &c); errors.Is(err, os.ErrNotExist) {
		if len(os.Args) > 1 && os.Args[1] == "credentials" {
			return nil, errors.New("start the gateway first or check DATA_DIR")
		}
		first = true
		c = credentials{"admin-" + token(4), token(18), "/" + token(16) + "/", "proxy-" + token(4), token(16)}
		if err = o.write("credentials.json", c); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if c.Password == "" || len(c.Path) < 10 || c.Username == "" {
		return nil, errors.New("invalid credentials file")
	}
	if o.User == "" && !net.ParseIP(o.Host).IsLoopback() {
		if c.ProxyUser == "" || c.ProxyPass == "" {
			return nil, errors.New("missing proxy credentials")
		}
		o.User = c.ProxyUser
		o.Pass = c.ProxyPass
	}
	s := settings{Policy: policy{Mode: env("MODE", "fastest"), Pinned: os.Getenv("PINNED")}, Link: os.Getenv("SUB_URL"), TelegramToken: os.Getenv("TELEGRAM_TOKEN"), ChatID: os.Getenv("TELEGRAM_CHAT_ID"), Webhook: os.Getenv("WEBHOOK_URL")}
	if loc := os.Getenv("LOCATIONS"); loc != "" {
		s.Policy.Locations = strings.Split(loc, ",")
	}
	readErr := o.read("settings.json", &s)
	if err := readErr; err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	if readErr != nil {
		if err := o.write("settings.json", s); err != nil {
			return nil, err
		}
	}
	a := &app{creds: c, opts: o, settings: s, sessions: make(map[string]time.Time), clients: make(map[net.Conn]struct{}), alerts: make(chan event, 32), wake: make(chan string, 1)}
	a.state = status{Version: version, HTTP: o.HTTP, SOCKS: o.SOCKS, ProxyAuth: o.User != ""}
	if first && env("PRINT_ACCESS", "true") == "true" || len(os.Args) > 1 && os.Args[1] == "credentials" {
		a.printAccess()
	}
	return a, nil
}
func (a *app) printAccess() {
	o, c := a.opts, a.creds
	if o.Web {
		scheme := "http"
		if o.AutoTLS || o.Cert != "" {
			scheme = "https"
		}
		host := fallback(o.Domain, o.WebHost)
		if host == "0.0.0.0" || host == "::" {
			host = "127.0.0.1"
		}
		fmt.Printf("Panel: %s://%s%s\nUsername: %s\nPassword: %s\n", scheme, net.JoinHostPort(host, strconv.Itoa(o.WebPort)), c.Path, c.Username, c.Password)
	}
	if o.User != "" {
		fmt.Printf("Proxy user: %s\nProxy password: %s\n", o.User, o.Pass)
	}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] != "credentials" && os.Args[1] != "version" {
		log.Fatal("Usage: matsurify-gateway [version|credentials]")
	}
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(version)
		return
	}
	o := loadOptions()
	a, err := initApp(o)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 && os.Args[1] == "credentials" {
		return
	}
	if _, err := exec.LookPath(o.Binary); err != nil {
		log.Fatal("Xray not found. Set XRAY_BIN")
	}
	if !o.Web && a.settings.Link == "" {
		log.Fatal("SUB_URL required when web panel disabled")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	for _, port := range []int{o.HTTP, o.SOCKS} {
		l, err := net.Listen("tcp", net.JoinHostPort(o.Host, strconv.Itoa(port)))
		if err != nil {
			log.Fatal(err)
		}
		defer l.Close()
		go a.relay(l, port == o.SOCKS)
	}
	if o.Web {
		go a.serve()
	}
	go a.notify()
	a.record("Gateway started", true)
	go a.run(ctx)
	<-ctx.Done()
	a.mu.Lock()
	a.core.stop()
	a.mu.Unlock()
	log.Print("Gateway stopped")
}

func post(address string, v any) bool {
	b, _ := json.Marshal(v)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: noRedirect}
	res, err := client.Post(address, "application/json", strings.NewReader(string(b)))
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode >= 200 && res.StatusCode < 300
}
func (a *app) notify() {
	for e := range a.alerts {
		a.mu.RLock()
		s := a.settings
		a.mu.RUnlock()
		if s.Webhook != "" && !post(s.Webhook, e) {
			a.record("Webhook delivery failed", false)
		}
		if s.TelegramToken != "" && !post("https://api.telegram.org/bot"+s.TelegramToken+"/sendMessage", object{"chat_id": s.ChatID, "text": "Matsurify · " + e.Message}) {
			a.record("Telegram delivery failed", false)
		}
	}
}
func (a *app) record(msg string, alert bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.recordLocked(msg, alert)
}
func (a *app) recordLocked(msg string, alert bool) {
	log.Print(msg)
	e := event{time.Now(), msg}
	a.state.Events = append([]event{e}, a.state.Events[:min(99, len(a.state.Events))]...)
	if alert {
		select {
		case a.alerts <- e:
		default:
			log.Print("Notification queue full")
		}
	}
}

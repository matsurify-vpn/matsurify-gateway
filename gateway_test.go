package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSubscription(t *testing.T) {
	for _, s := range []string{"http://sub.matsurify.com/id", "https://", "https://user:pass@example.com/sub", "https://example.com/sub#fragment", " https://example.com/sub", "https://example.com/sub\n"} {
		if validSubscriptionURL(s) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"https://sub.matsurify.com/abc_XY-1", "https://provider.example.com/a/b?token=abc", "https://example.net"} {
		if !validSubscriptionURL(s) {
			t.Fatal("valid URL rejected:", s)
		}
	}
	if validSubscriptionURL("https://example.com/" + strings.Repeat("a", 4097)) {
		t.Fatal("oversized URL accepted")
	}
	q := parseQuota("upload= 25; download=123;total=500 ;expire=1000")
	if q != (quota{Upload: 25, Download: 123, Total: 500, Expire: 1000, UsageKnown: true}) {
		t.Fatal(q)
	}
	for _, tc := range []struct {
		header string
		want   quota
	}{
		{"", quota{}},
		{"upload=bad", quota{}},
		{"upload=25", quota{Upload: 25}},
		{"expire=1700000000", quota{Expire: 1700000000}},
		{"upload=25;total=0", quota{Upload: 25}},
	} {
		if got := parseQuota(tc.header); got != tc.want {
			t.Fatalf("optional quota %q: got %#v want %#v", tc.header, got, tc.want)
		}
	}
	uri := "vless://test@example.org:443?security=tls&type=ws&path=%2Fa#🇩🇪%20Berlin"
	f := parseFeed(base64.StdEncoding.EncodeToString([]byte(uri + "\n" + uri + "\nno")))
	if len(f.Nodes) != 1 || f.Nodes[0].Location != "DE" || f.Skipped != 1 {
		t.Fatal(f)
	}
	f = parseFeed("proxies:\n  - {name: NL 1, type: trojan, server: example.org, port: 443, password: a}\n")
	if len(f.Nodes) != 1 || f.Nodes[0].Location != "NL" {
		t.Fatal(f)
	}
}
func TestPolicy(t *testing.T) {
	ns := []node{{ID: "a", Location: "NL", Latency: 60}, {ID: "b", Location: "DE", Latency: 32}, {ID: "c", Location: "FR"}}
	for _, tc := range []struct{ mode, loc, want string }{
		{"first", "", "a"}, {"fastest", "", "b"}, {"prefer", "NL", "a"}, {"prefer", "FR", "b"}, {"only", "FR", ""}, {"only", "NL", "a"}, {"pin", "", ""},
	} {
		got := policy{tc.mode, []string{tc.loc}, "c"}.choose(ns, "a")
		if got.ID != tc.want {
			t.Fatal(tc, got)
		}
	}
	ns[0].Latency = 40
	if (policy{Mode: "fastest"}).choose(ns, "a").ID != "a" {
		t.Fatal("flapping")
	}
}
func TestPanel(t *testing.T) {
	t.Setenv("SUB_URL", "https://sub.matsurify.com/secret")
	a, err := initApp(options{Dir: t.TempDir(), Host: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	h := a.handler()
	a.sessions["test"] = time.Now().Add(time.Hour)
	request := func(path, body string, auth bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		if auth {
			r.AddCookie(&http.Cookie{Name: "msf", Value: "test"})
		}
		r.Header.Set("X-Matsurify", "1")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, r)
		return res
	}
	if request("/", "", false).Code != 404 || request(a.creds.Path+"status", "", false).Code != 401 {
		t.Fatal("missing auth")
	}
	res := request(a.creds.Path+"status", "", true)
	if res.Code != 200 || strings.Contains(res.Body.String(), "secret") {
		t.Fatal("leak")
	}
	if request(a.creds.Path+"settings", `{"Link":"http://example.com/a"}`, true).Code != 400 {
		t.Fatal("accepted invalid link")
	}
	if res := request(a.creds.Path+"settings", `{"Policy":{"Mode":"first"}}`, true); res.Code != 200 {
		t.Fatalf("save: %d %s", res.Code, res.Body.String())
	}
	if res := request(a.creds.Path+"settings", `{"Link":"https://provider.example.com/a?token=demo"}`, true); res.Code != 200 {
		t.Fatalf("rejected provider link: %d %s", res.Code, res.Body.String())
	}
	b, err := initApp(a.opts)
	if err != nil || b.creds != a.creds || b.settings.Policy.Mode != "first" || b.settings.Link != "https://provider.example.com/a?token=demo" {
		t.Fatal("persistence")
	}
}
func TestXray(t *testing.T) {
	binary := os.Getenv("TEST_XRAY")
	if binary == "" {
		t.Skip("set TEST_XRAY to run integration")
	}
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(bytes.Repeat([]byte("X"), 65536)) }))
	defer target.Close()
	o := options{Binary: binary, User: "user", Pass: "test", Probe: target.URL, Speed: target.URL, Timeout: 3 * time.Second, Workers: 2}
	listen := func() net.Listener {
		l, err := net.Listen("tcp", local(0))
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	l := listen()
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	const uuid = "50cb6404-ea18-4c54-9087-3fb776805a75"
	server := fmt.Sprintf(`{"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"clients":[{"id":"%s"}],"decryption":"none"}}],"outbounds":[{"protocol":"freedom","settings":{"finalRules":[{"action":"allow","ip":["127.0.0.1"]}]}}]}`, port, uuid)
	cmd := command(o, []byte(server))
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	time.Sleep(250 * time.Millisecond)
	f := parseFeed(fmt.Sprintf("vless://%s@127.0.0.1:%d#DE\nvless://%s@127.0.0.1:1#NL", uuid, port, uuid))
	c, err := launch(o, f.Nodes)
	if err != nil {
		t.Fatal(err)
	}
	defer c.stop()
	o.check(c.nodes)
	if c.nodes[0].Latency == 0 || c.nodes[1].Latency != 0 {
		t.Fatal("tunnel health")
	}
	if _, rate := o.probe(c.nodes[0], true); rate == 0 {
		t.Fatal("speed")
	}
	a := app{active: c.nodes[0], clients: make(map[net.Conn]struct{})}
	for _, kind := range []string{"http", "socks5"} {
		l := listen()
		defer l.Close()
		go a.relay(l, kind == "socks5")
		for _, auth := range []bool{false, true} {
			u := &url.URL{Scheme: kind, Host: l.Addr().String()}
			if auth {
				u.User = url.UserPassword(o.User, o.Pass)
			}
			client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true}}
			res, err := client.Get(target.URL)
			ok := false
			if err == nil {
				b, _ := io.ReadAll(res.Body)
				res.Body.Close()
				ok = res.StatusCode == 200 && len(b) == 65536
			}
			if ok != auth {
				t.Fatalf("%s auth=%v: %v", kind, auth, err)
			}
		}
	}
	b, _ := json.Marshal(c.nodes)
	if bytes.Contains(b, []byte(uuid)) {
		t.Fatal("credential leak")
	}
}

func TestTransports(t *testing.T) {
	binary := os.Getenv("TEST_XRAY")
	if binary == "" {
		t.Skip("set TEST_XRAY")
	}
	const id = "50cb6404-ea18-4c54-9087-3fb776805a75"
	vm := base64.StdEncoding.EncodeToString([]byte(`{"add":"example.com","port":443,"id":"` + id + `","tls":"tls","net":"ws","host":"www.example.com","path":"/"}`))
	ss := base64.RawStdEncoding.EncodeToString([]byte("aes-256-gcm:example"))
	feed := parseFeed(strings.Join([]string{
		"vless://" + id + "@example.com:443?type=xhttp&security=tls",
		"vless://" + id + "@example.com:443?type=grpc&security=tls&serviceName=t",
		"vless://" + id + "@example.com:443?type=ws&security=tls&path=/ws",
		"vless://" + id + "@example.com:443?type=httpupgrade&security=tls",
		"trojan://fake@example.com:443",
		"vmess://" + vm,
		"ss://" + ss + "@example.com:443",
	}, "\n"))
	if len(feed.Nodes) != 7 {
		t.Fatalf("parsed %d", len(feed.Nodes))
	}
	if ns := compatible(options{Binary: binary}, feed.Nodes); len(ns) != 7 {
		for _, n := range ns {
			t.Log(n.Protocol, n.outbound["streamSettings"])
		}
		t.Fatalf("Xray accepted %d", len(ns))
	}
}
func TestLoginLogout(t *testing.T) {
	a, err := initApp(options{Dir: t.TempDir(), Host: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	h := a.handler()
	request := func(action string, cookie *http.Cookie) *httptest.ResponseRecorder {
		body, _ := json.Marshal(object{"Username": a.creds.Username, "Password": a.creds.Password})
		r := httptest.NewRequest("POST", a.creds.Path+action, bytes.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("X-Matsurify", "1")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, r)
		return res
	}
	res := request("login", nil)
	if res.Code != 200 || len(res.Result().Cookies()) != 1 {
		t.Fatal("login")
	}
	c := res.Result().Cookies()[0]
	if !c.HttpOnly || request("status", c).Code != 200 || request("logout", c).Code != 200 || request("status", c).Code != 401 {
		t.Fatal("session invalidation")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestFetchRedirectAndHeader(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	redirected := false
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		h := make(http.Header)
		code := 200
		switch r.URL.Path {
		case "/redirect":
			code = 302
			h.Set("Location", "https://example.com/secret")
		case "/valid":
			h.Set("Subscription-Userinfo", "download=256;total=512;expire=1770000000")
		default:
			redirected = true
		}
		return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader("trojan://fake@example.com:443#TR"))}, nil
	})
	if _, err := fetch("https://sub.matsurify.com/redirect"); err == nil || redirected {
		t.Fatal("followed redirect")
	}
	f, err := fetch("https://sub.matsurify.com/valid")
	if err != nil || len(f.Nodes) != 1 || f.Quota.Total-f.Quota.Download != 256 {
		t.Fatal("unexpected subscription")
	}
}

func TestOfflineLink(t *testing.T) {
	o := options{Dir: t.TempDir()}
	t.Setenv("SUB_URL", "https://sub.matsurify.com/seed")
	t.Setenv("MODE", "only")
	t.Setenv("LOCATIONS", "DE,NL")
	t.Setenv("WEBHOOK_URL", "https://example.com/events")
	const link = "https://sub.matsurify.com/new"
	if err := o.editLink(strings.NewReader(link+"\n"), false); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "http://other.invalid/new", "https://provider.example.com/new#fragment", link + "\n" + link, link + strings.Repeat("x", 4500)} {
		if o.editLink(strings.NewReader(bad), false) == nil {
			t.Error("accepted invalid link")
		}
	}
	s, first, err := o.loadSettings()
	if err != nil || first || s.Link != link || len(s.Policy.Locations) != 2 || s.Webhook == "" {
		t.Fatal("lost saved settings")
	}
	if err := o.editLink(nil, true); err != nil {
		t.Fatal(err)
	}
	s, _, err = o.loadSettings()
	if err != nil || s.Link != "" || s.Policy.Mode != "only" || s.Webhook == "" {
		t.Fatal("subscription survived or other settings lost")
	}
}
func TestEmbeddedFont(t *testing.T) {
	a := app{creds: credentials{Path: "/example/"}}
	r := httptest.NewRequest("GET", "/example/vazirmatn.woff2", nil)
	res := httptest.NewRecorder()
	a.handler().ServeHTTP(res, r)
	if res.Code != 200 || !bytes.HasPrefix(res.Body.Bytes(), []byte("wOF2")) {
		t.Fatal("missing web font")
	}
}

package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type object = map[string]any
type node struct {
	ID                  string
	Name                string
	Location            string
	Protocol            string
	Latency             int64
	Mbps                float64
	outbound            object
	httpPort, socksPort int
}
type quota struct {
	Upload, Download, Total, Expire int64
	UsageKnown                      bool
}
type feed struct {
	Nodes   []node
	Quota   quota
	Skipped int
}

const maxSubscriptionURL = 4096

func validSubscriptionURL(link string) bool {
	if len(link) > maxSubscriptionURL || strings.ContainsAny(link, " #") {
		return false
	}
	u, err := url.Parse(link)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	return true
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

func fetch(link string) (feed, error) {
	var f feed
	if !validSubscriptionURL(link) {
		return f, errors.New("invalid HTTPS subscription URL")
	}
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: noRedirect}
	req, err := http.NewRequest("GET", link, nil)
	if err != nil {
		return f, errors.New("invalid HTTPS subscription URL")
	}
	req.Header.Set("User-Agent", "v2rayNG/1.10.0 MatsurifyGateway")
	res, err := client.Do(req)
	if err != nil {
		return f, errors.New("subscription unreachable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return f, fmt.Errorf("subscription HTTP %d", res.StatusCode)
	}
	const max = 4 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil || len(body) > max {
		return f, errors.New("invalid subscription size")
	}
	f = parseFeed(string(body))
	if len(f.Nodes) == 0 {
		return f, errors.New("no supported nodes in subscription")
	}
	f.Quota = parseQuota(res.Header.Get("Subscription-Userinfo"))
	return f, nil
}
func parseQuota(s string) (q quota) {
	// A missing counter cannot be treated as zero when calculating remaining data.
	var upload, download bool
	for _, field := range strings.Split(s, ";") {
		k, v, _ := strings.Cut(strings.TrimSpace(field), "=")
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil || n < 0 {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upload":
			q.Upload, upload = n, true
		case "download":
			q.Download, download = n, true
		case "total":
			q.Total = n
		case "expire":
			if n <= 253402300799 { // Last Unix second in year 9999.
				q.Expire = n
			}
		}
	}
	q.UsageKnown = upload && download
	return
}
func decode(s string) string {
	raw := strings.TrimRight(strings.Join(strings.Fields(s), ""), "=")
	raw = strings.NewReplacer("-", "+", "_", "/").Replace(raw)
	b, err := base64.RawStdEncoding.DecodeString(raw)
	if err != nil {
		return ""
	}
	return string(b)
}
func val(m object, k string) string {
	if m[k] == nil {
		return ""
	}
	return fmt.Sprint(m[k])
}
func sub(m object, k string) object { v, _ := m[k].(object); return v }
func fallback(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func parseFeed(body string) (f feed) {
	body = strings.TrimSpace(body)
	if plain := decode(body); plain != "" {
		body = plain
	}
	seen := map[string]bool{}
	add := func(n node) {
		if n.outbound == nil || len(f.Nodes) >= 128 {
			f.Skipped++
			return
		}
		b, _ := json.Marshal(n.outbound)
		hash := sha256.Sum256(b)
		n.ID = fmt.Sprintf("%x", hash[:8])
		if seen[n.ID] {
			return
		}
		seen[n.ID] = true
		n.Name = fallback(strings.TrimSpace(n.Name), n.Protocol+" "+n.ID[:5])
		if r := []rune(n.Name); len(r) > 100 {
			n.Name = string(r[:100])
		}
		n.Location = location(n.Name)
		f.Nodes = append(f.Nodes, n)
	}
	if strings.Contains(body, "proxies:") {
		var list struct {
			Proxies []object `yaml:"proxies"`
		}
		if yaml.Unmarshal([]byte(body), &list) == nil {
			for _, p := range list.Proxies {
				add(clash(p))
			}
		}
	} else {
		for _, s := range strings.Split(body, "\n") {
			if s = strings.TrimSpace(s); s != "" {
				add(share(s))
			}
		}
	}
	return
}

var iso = regexp.MustCompile(`(?:^|[^A-Za-z])([A-Z]{2})(?:[^A-Za-z]|$)`)

func location(name string) string {
	var prev rune
	for _, c := range name {
		if c >= 0x1f1e6 && c <= 0x1f1ff {
			if prev != 0 {
				return string([]rune{prev - 0x1f1e6 + 'A', c - 0x1f1e6 + 'A'})
			}
			prev = c
		} else {
			prev = 0
		}
	}
	if m := iso.FindStringSubmatch(name); len(m) > 0 {
		return m[1]
	}
	return "OTHER"
}

func clash(p object) node {
	get := func(k string) string { return val(p, k) }
	proto := get("type")
	network := fallback(get("network"), "tcp")
	opts := sub(p, network+"-opts")
	if network == "httpupgrade" && opts == nil {
		opts = sub(p, "http-upgrade-opts")
	}
	headers := sub(opts, "headers")
	q := url.Values{}
	q.Set("type", network)
	q.Set("path", val(opts, "path"))
	q.Set("host", fallback(val(opts, "host"), fallback(val(headers, "Host"), val(headers, "host"))))
	q.Set("serviceName", val(opts, "grpc-service-name"))
	q.Set("flow", get("flow"))
	q.Set("encryption", get("encryption"))
	q.Set("sni", fallback(get("servername"), get("sni")))
	q.Set("fp", get("client-fingerprint"))
	if get("tls") == "true" || proto == "trojan" {
		q.Set("security", "tls")
	}
	if r := sub(p, "reality-opts"); r != nil {
		q.Set("security", "reality")
		q.Set("pbk", val(r, "public-key"))
		q.Set("sid", val(r, "short-id"))
	}
	if list, ok := p["alpn"].([]any); ok {
		for _, s := range list {
			q.Add("alpn", fmt.Sprint(s))
		}
	}
	if get("plugin") != "" {
		return node{}
	}
	q.Set("cipher", get("cipher"))
	return makeNode(proto, get("name"), get("server"), get("port"), fallback(get("uuid"), get("password")), q)
}

func share(line string) node {
	if vm, ok := strings.CutPrefix(line, "vmess://"); ok {
		var m object
		if json.Unmarshal([]byte(decode(vm)), &m) != nil {
			return node{}
		}
		q := url.Values{}
		for k, key := range map[string]string{"type": "net", "path": "path", "host": "host", "security": "tls", "sni": "sni", "fp": "fp", "cipher": "scy", "serviceName": "path", "alpn": "alpn"} {
			q.Set(k, val(m, key))
		}
		return makeNode("vmess", val(m, "ps"), val(m, "add"), val(m, "port"), val(m, "id"), q)
	}
	u, err := url.Parse(line)
	if err != nil || u.User == nil {
		return node{}
	}
	q := u.Query()
	id := u.User.Username()
	if u.Scheme == "ss" {
		if q.Get("plugin") != "" {
			return node{}
		}
		method, pass, ok := strings.Cut(decode(id), ":")
		if !ok {
			method = id
			pass, _ = u.User.Password()
		}
		q.Set("cipher", method)
		id = pass
	}
	if u.Scheme == "trojan" && q.Get("security") == "" {
		q.Set("security", "tls")
	}
	return makeNode(u.Scheme, u.Fragment, u.Hostname(), u.Port(), id, q)
}

func makeNode(proto, name, host, port, id string, q url.Values) node {
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || host == "" || id == "" {
		return node{}
	}
	server := object{"address": host, "port": n}
	settings := object{"servers": []object{server}}
	switch proto {
	case "vless", "vmess":
		user := object{"id": id}
		if proto == "vless" {
			user["encryption"] = fallback(q.Get("encryption"), "none")
			user["flow"] = q.Get("flow")
		} else {
			user["security"] = fallback(q.Get("cipher"), "auto")
		}
		server["users"] = []object{user}
		settings = object{"vnext": []object{server}}
	case "trojan":
		server["password"] = id
	case "ss":
		if q.Get("cipher") == "" {
			return node{}
		}
		proto = "shadowsocks"
		server["password"] = id
		server["method"] = q.Get("cipher")
	default:
		return node{}
	}
	network := fallback(q.Get("type"), "tcp")
	security := fallback(q.Get("security"), "none")
	stream := object{"network": network, "security": security}
	switch network {
	case "tcp", "raw":
	case "ws", "httpupgrade", "xhttp":
		opts := object{"path": fallback(q.Get("path"), "/"), "host": q.Get("host")}
		if network == "xhttp" {
			opts["mode"] = fallback(q.Get("mode"), "auto")
		}
		stream[network+"Settings"] = opts
	case "grpc":
		stream["grpcSettings"] = object{"serviceName": q.Get("serviceName"), "authority": q.Get("authority"), "multiMode": q.Get("mode") == "multi"}
	default:
		return node{}
	}
	switch security {
	case "tls":
		tls := object{"serverName": fallback(q.Get("sni"), host), "fingerprint": q.Get("fp")}
		if q.Get("alpn") != "" {
			tls["alpn"] = strings.Split(strings.Join(q["alpn"], ","), ",")
		}
		stream["tlsSettings"] = tls
	case "reality":
		if q.Get("pbk") == "" {
			return node{}
		}
		stream["realitySettings"] = object{"serverName": q.Get("sni"), "fingerprint": fallback(q.Get("fp"), "chrome"), "publicKey": q.Get("pbk"), "shortId": q.Get("sid"), "spiderX": q.Get("spx")}
	case "none":
	default:
		return node{}
	}
	return node{Name: name, Protocol: proto, outbound: object{"protocol": proto, "settings": settings, "streamSettings": stream}}
}

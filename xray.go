package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

// Each pair of loopback listeners has a fixed outbound. Switching only changes
// the destination of new TCP connections at the two public listeners.
type core struct {
	cmd       *exec.Cmd
	done      chan struct{}
	nodes     []node
	signature string
}

func (c *core) stop() {
	if c != nil {
		c.cmd.Process.Kill()
		<-c.done
	}
}
func (c *core) alive() bool {
	if c == nil {
		return false
	}
	select {
	case <-c.done:
		return false
	default:
		return true
	}
}
func local(port int) string { return "127.0.0.1:" + strconv.Itoa(port) }
func config(nodes []node, opts options) ([]byte, error) {
	var ins, outs, rules []object
	var reserved []net.Listener
	defer func() {
		for _, l := range reserved {
			l.Close()
		}
	}()
	for i, n := range nodes {
		tag := fmt.Sprintf("out-%d", i)
		out := object{"tag": tag}
		for k, v := range n.outbound {
			out[k] = v
		}
		outs = append(outs, out)
		for _, kind := range []string{"http", "socks"} {
			l, err := net.Listen("tcp4", local(0))
			if err != nil {
				return nil, err
			}
			reserved = append(reserved, l)
			port := l.Addr().(*net.TCPAddr).Port
			if kind == "http" {
				nodes[i].httpPort = port
			} else {
				nodes[i].socksPort = port
			}
			settings := object{}
			if opts.User != "" {
				settings["accounts"] = []object{{"user": opts.User, "pass": opts.Pass}}
				if kind == "socks" {
					settings["auth"] = "password"
				}
			}
			in := kind + tag
			ins = append(ins, object{"listen": "127.0.0.1", "port": port, "protocol": kind, "settings": settings, "tag": in})
			rules = append(rules, object{"type": "field", "inboundTag": []string{in}, "outboundTag": tag})
		}
	}
	return json.Marshal(object{"log": object{"loglevel": "none"}, "inbounds": ins, "outbounds": outs, "routing": object{"rules": rules}})
}
func command(opts options, b []byte, flags ...string) *exec.Cmd {
	args := append([]string{"run", "-format", "json", "-c", "stdin:"}, flags...)
	cmd := exec.Command(opts.Binary, args...)
	cmd.Stdin = bytes.NewReader(b)
	cmd.Env = []string{"GOMEMLIMIT=" + env("XRAY_MEMORY", "48MiB")}
	return cmd
}
func launch(opts options, nodes []node) (*core, error) {
	b, err := config(nodes, opts)
	if err != nil {
		return nil, err
	}
	cmd := command(opts, b)
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	c := &core{cmd: cmd, done: make(chan struct{}), nodes: nodes}
	go func() { cmd.Wait(); close(c.done) }()
	for range 100 {
		if !c.alive() {
			break
		}
		conn, err := net.DialTimeout("tcp", local(nodes[len(nodes)-1].socksPort), 50*time.Millisecond)
		if err == nil {
			conn.Close()
			return c, nil
		}
		time.Sleep(30 * time.Millisecond)
	}
	c.stop()
	return nil, errors.New("Xray failed to initialize")
}

// A single obsolete or invalid profile must not prevent use of the others.
func compatible(opts options, nodes []node) []node {
	b, err := config(nodes, opts)
	if err != nil {
		return nil
	}
	if command(opts, b, "-test").Run() == nil {
		return nodes
	}
	if len(nodes) == 1 {
		return nil
	}
	mid := len(nodes) / 2
	return append(compatible(opts, nodes[:mid]), compatible(opts, nodes[mid:])...)
}

func (o options) probe(n node, speed bool) (int64, float64) {
	proxy := &url.URL{Scheme: "socks5", Host: local(n.socksPort)}
	if o.User != "" {
		proxy.User = url.UserPassword(o.User, o.Pass)
	}
	tr := &http.Transport{Proxy: http.ProxyURL(proxy), DisableKeepAlives: true, DisableCompression: true}
	client := http.Client{Transport: tr, Timeout: o.Timeout, CheckRedirect: noRedirect}
	target := o.Probe
	if speed {
		target = o.Speed
		client.Timeout = 30 * time.Second
	}
	start := time.Now()
	res, err := client.Get(target)
	if err != nil {
		return 0, 0
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return 0, 0
	}
	if speed {
		size, err := io.Copy(io.Discard, io.LimitReader(res.Body, 4<<20))
		if err != nil || size < 32768 {
			return 0, 0
		}
		return 0, float64(size) * 8 / time.Since(start).Seconds() / 1e6
	}
	return max(1, time.Since(start).Milliseconds()), 0
}
func (o options) check(nodes []node) {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(len(nodes), o.Workers) {
		wg.Go(func() {
			for i := range jobs {
				nodes[i].Latency, _ = o.probe(nodes[i], false)
			}
		})
	}
	for i := range nodes {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func (a *app) relay(l net.Listener, socks bool) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		a.mu.Lock()
		dst := a.active
		if dst.ID != "" {
			a.clients[conn] = struct{}{}
		}
		a.mu.Unlock()
		port := dst.httpPort
		if socks {
			port = dst.socksPort
		}
		if port == 0 {
			conn.Close()
			continue
		}
		go func() {
			forward(conn, port)
			a.mu.Lock()
			delete(a.clients, conn)
			a.mu.Unlock()
		}()
	}
}
func forward(client net.Conn, port int) {
	defer client.Close()
	upstream, err := net.DialTimeout("tcp", local(port), 2*time.Second)
	if err != nil {
		return
	}
	defer upstream.Close()
	done := make(chan struct{})
	go func() {
		io.Copy(upstream, client)
		upstream.(*net.TCPConn).CloseWrite()
		upstream.SetReadDeadline(time.Now().Add(30 * time.Second))
		close(done)
	}()
	io.Copy(client, upstream)
	client.Close()
	<-done
}

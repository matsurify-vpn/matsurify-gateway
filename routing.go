package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

func (p policy) choose(nodes []node, current string) node {
	var best, previous node
	rank := func(n node) int {
		if p.Mode != "prefer" && p.Mode != "only" {
			return 0
		}
		i := slices.Index(p.Locations, n.Location)
		if i < 0 {
			return len(p.Locations)
		}
		return i
	}
	for _, n := range nodes {
		if n.Latency == 0 {
			continue
		}
		switch p.Mode {
		case "pin":
			if n.ID == p.Pinned {
				return n
			}
			continue
		case "only":
			if rank(n) == len(p.Locations) {
				continue
			}
		case "first":
			return n
		}
		if n.ID == current {
			previous = n
		}
		if best.ID == "" || rank(n) < rank(best) || rank(n) == rank(best) && n.Latency < best.Latency {
			best = n
		}
	}
	// Avoid switching repeatedly between two nearly identical paths.
	if previous.ID != "" && rank(previous) == rank(best) && previous.Latency <= best.Latency+max(15, best.Latency/10) {
		return previous
	}
	return best
}
func (a *app) selectLocked() {
	old := a.active
	n := a.settings.Policy.choose(a.state.Nodes, old.ID)
	a.active = n
	a.state.Active = n.ID
	if n.ID == old.ID {
		return
	}
	msg := "Disconnected"
	if n.ID != "" {
		msg = fmt.Sprintf("Connected via %s · %s · %d ms", n.Location, n.ID[:5], n.Latency)
		if old.ID != "" {
			msg = "Switched from " + old.Location + " · " + msg
		}
	}
	a.recordLocked(msg, true)
}
func (a *app) run(ctx context.Context) {
	a.execute("refresh")
	check := time.NewTicker(a.opts.Interval)
	defer check.Stop()
	refresh := time.NewTicker(a.opts.Refresh)
	defer refresh.Stop()
	watch := time.NewTicker(2 * time.Second)
	defer watch.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-a.wake:
			a.execute(job)
		case <-check.C:
			a.execute("check")
		case <-refresh.C:
			a.execute("refresh")
		case <-watch.C:
			a.mu.Lock()
			dead := a.core != nil && !a.core.alive()
			if dead {
				a.core = nil
				a.state.Nodes = nil
				a.selectLocked()
				a.recordLocked("Xray stopped unexpectedly", true)
			}
			a.mu.Unlock()
			if dead {
				a.execute("refresh")
			}
		}
	}
}
func (a *app) execute(job string) {
	a.mu.Lock()
	if len(a.wake) > 0 || (a.state.Busy != "" && a.state.Busy != "queued") {
		a.mu.Unlock()
		return
	}
	a.state.Busy = job
	link := a.settings.Link
	c := a.core
	nodes := slices.Clone(a.state.Nodes)
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.state.Busy = ""; a.mu.Unlock() }()
	if link == "" {
		return
	}
	if id, ok := strings.CutPrefix(job, "speed/"); ok {
		for i, n := range nodes {
			if n.ID != id {
				continue
			}
			_, mbps := a.opts.probe(n, true)
			a.mu.Lock()
			a.state.Nodes[i].Mbps = mbps
			msg := fmt.Sprintf("Download %s · %.2f Mbps", n.Location, mbps)
			if mbps == 0 {
				msg = "Download test failed"
			}
			a.recordLocked(msg, false)
			a.mu.Unlock()
			break
		}
		return
	}
	var f feed
	var next *core
	var fetched bool
	if job == "refresh" || c == nil {
		var err error
		f, err = fetch(link)
		if err != nil {
			a.record(err.Error(), true)
			if c == nil {
				return
			}
		} else {
			fetched = true
			var sig strings.Builder
			for _, n := range f.Nodes {
				sig.WriteString(n.ID)
				sig.WriteString(n.Name)
				sig.WriteByte(0)
			}
			if !c.alive() || c.signature != sig.String() {
				next, err = launch(a.opts, f.Nodes)
				if err != nil {
					valid := compatible(a.opts, slices.Clone(f.Nodes))
					f.Skipped += len(f.Nodes) - len(valid)
					if len(valid) > 0 {
						next, err = launch(a.opts, valid)
					}
				}
				if err != nil {
					a.record("Cannot start Xray with these profiles", true)
					return
				}
				next.signature = sig.String()
				nodes = slices.Clone(next.nodes)
			}
		}
	}
	a.opts.check(nodes)
	a.mu.Lock()
	if next != nil {
		a.core = next
	}
	if fetched {
		a.state.Fetched = time.Now()
		a.state.Quota = f.Quota
		a.state.Skipped = f.Skipped
		a.recordLocked(fmt.Sprintf("Subscription refreshed · %d nodes", len(nodes)), false)
	}
	a.state.Nodes = nodes
	a.state.Checked = time.Now()
	a.selectLocked()
	a.mu.Unlock()
	if next != nil {
		c.stop()
	}
}

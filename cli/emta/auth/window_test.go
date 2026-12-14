package auth

import (
	"bytes"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestWindowRotatesAndCloses(t *testing.T) {
	var address string
	opens := 0
	w := &qrWindow{open: func(a string) error { address = a; opens++; return nil }}
	t.Cleanup(w.close)
	if err := w.render("synthetic-one"); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() != "127.0.0.1" || u.RawQuery != "" || len(u.Fragment) != 64 {
		t.Fatal("expected private viewer address")
	}
	get := func(path, key, host, origin string, want int) []byte {
		t.Helper()
		req, _ := http.NewRequest("GET", "http://"+u.Host+path, nil)
		if host != "" {
			req.Host = host
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		req.Header.Set("X-Viewer", key)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected status or caching: %d", resp.StatusCode)
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	for _, p := range []string{"/", "/viewer.js"} {
		src := string(get(p, "", "", "", 200))
		if strings.Contains(src, u.Fragment) || strings.Contains(src, "synthetic-one") {
			t.Fatal("secret in public viewer response")
		}
	}
	get("/frame", "", "", "", 403)
	get("/frame", "wrong", "", "", 403)
	get("/frame", u.Fragment, "wrong.test", "", 403)
	get("/frame", u.Fragment, "", "https://wrong.test", 403)
	first := get("/frame", u.Fragment, "", "", 200)
	if _, err := png.Decode(bytes.NewReader(first)); err != nil {
		t.Fatal(err)
	}
	if err := w.render("synthetic-two"); err != nil {
		t.Fatal(err)
	}
	if opens != 1 || bytes.Equal(first, get("/frame", u.Fragment, "", "", 200)) {
		t.Fatal("expected a new image in the same window")
	}
	w.current.Store(&frame{png: first, expires: time.Now().Add(-time.Second)})
	get("/frame", u.Fragment, "", "", 204)
	w.close()
	if w.current.Load() != nil {
		t.Fatal("frame retained")
	}
	if resp, err := http.Get("http://" + u.Host + "/"); err == nil {
		resp.Body.Close()
		t.Fatal("viewer still available")
	}
}

// Exercise the actual browser script without a browser or a real login.
func TestViewerDisplaysCurrentImage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node.js is required for the viewer DOM test")
	}
	const mock = `
const assert = require("node:assert/strict");
const vm = require("node:vm");
const image = {hidden:true, removeAttribute(name) {delete this[name]}};
const label = {}, revoked = [];
let next, status = 200, frame = 0;
const context = {
  location: {hash:"#test"},
  history: {replaceState() {}},
  document: {querySelector: s => s === "img" ? image : label},
  window: {addEventListener() {}},
  AbortSignal: {timeout() {}},
  URL: {
    createObjectURL: () => "blob:" + (++frame),
    revokeObjectURL: url => revoked.push(url)
  },
  fetch: async (path, opts) => {
    assert.equal(path, "/frame");
    assert.equal(opts.headers["X-Viewer"], "test");
    return {ok:status < 400, status, blob:async () => ({})};
  },
  setTimeout(fn) {if (fn.name === "refresh") next = fn;},
  clearTimeout() {}
};
(async () => {
  await vm.runInNewContext(require("node:fs").readFileSync(0,"utf8"), context);
  assert.equal(image.src, "blob:1");
  assert.equal(image.hidden, false);
  await next();
  assert.equal(image.src, "blob:2");
  assert.deepEqual(revoked, ["blob:1"]);
  status = 204;
  await next();
  assert.equal(image.hidden, true);
  assert.equal(image.src, undefined);
  assert.deepEqual(revoked, ["blob:1","blob:2"]);
  status = 403;
  await next();
  assert.ok(label.textContent);
})().catch(err => {console.error(err); process.exitCode = 1;});
`
	cmd := exec.Command(node, "-e", mock)
	cmd.Stdin = strings.NewReader(viewerJS)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("viewer DOM: %v\n%s", err, out)
	}
}

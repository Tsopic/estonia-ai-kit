package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"sync/atomic"
	"time"

	"rsc.io/qr"
)

// LoginWindow opens a private loopback viewer on the first Smart-ID challenge.
// The viewer gets only the rotating image, never cookies or a device link.
func LoginWindow() (*Session, error) {
	return LoginWindowWithOpener(openBrowser)
}

// LoginWindowWithOpener hands the private viewer URL to open once, on the first
// challenge. It does not launch a browser or print the URL. The viewer closes
// when login finishes, including when the handoff fails.
func LoginWindowWithOpener(open func(string) error) (*Session, error) {
	if open == nil {
		return nil, errors.New("QR viewer opener is required")
	}
	w := &qrWindow{open: open}
	defer w.close()
	return Login(w.render)
}

type qrWindow struct {
	open      func(string) error
	host, key string
	server    *http.Server
	current   atomic.Pointer[frame]
}
type frame struct {
	png     []byte
	expires time.Time
}

func openBrowser(address string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", address)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	default:
		cmd = exec.Command("xdg-open", address)
	}
	// Some desktop launchers run for the entire browser lifetime.
	if err := cmd.Start(); err != nil {
		return errors.New("cannot open the default browser. Use emta login in a terminal")
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (w *qrWindow) render(link string) error {
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		return errors.New("cannot encode Smart-ID QR")
	}
	code.Scale = 7
	w.current.Store(&frame{png: code.PNG(), expires: time.Now().Add(4 * time.Second)})
	if w.server != nil {
		return nil
	}
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return err
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return errors.New("cannot open local QR viewer")
	}
	w.key = hex.EncodeToString(secret[:])
	w.host = l.Addr().String()
	w.server = &http.Server{Handler: w, ReadHeaderTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 5 * time.Second}
	go func() { _ = w.server.Serve(l) }()
	// A fragment never appears in an HTTP request, including the first one.
	return w.open("http://" + w.host + "/#" + w.key)
}
func (w *qrWindow) close() {
	w.current.Store(nil)
	if w.server != nil {
		_ = w.server.Close()
	}
}

func (w *qrWindow) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	h := rw.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'unsafe-inline'; connect-src 'self'; img-src blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != w.host || r.Method != "GET" || r.URL.RawQuery != "" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+w.host) {
		rw.WriteHeader(403)
		return
	}
	switch r.URL.Path {
	case "/":
		h.Set("Content-Type", "text/html; charset=utf-8")
		rw.Write([]byte(viewerPage))
	case "/viewer.js":
		h.Set("Content-Type", "application/javascript")
		rw.Write([]byte(viewerJS))
	case "/frame":
		if w.key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Viewer")), []byte(w.key)) != 1 {
			rw.WriteHeader(403)
			return
		}
		f := w.current.Load()
		if f == nil || time.Now().After(f.expires) {
			rw.WriteHeader(204)
			return
		}
		h.Set("Content-Type", "image/png")
		rw.Write(f.png)
	default:
		rw.WriteHeader(404)
	}
}

const viewerPage = `<!doctype html><html lang="et"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>e-MTA · Smart-ID</title>
<style>body{margin:0;display:grid;place-items:center;min-height:100vh;background:#f0f5f6;color:#102e36;font:17px/1.5 system-ui}main{text-align:center;padding:1rem}h1{font-size:1.55rem}img{width:min(80vw,54vh,430px);image-rendering:pixelated;background:white}p{max-width:28rem;margin:1rem auto}</style>
<main><h1>e-MTA · Smart-ID</h1><img hidden alt="Smart-ID QR-kood"><p role="status">Skanni kood Smart-ID rakendusega. Kontrolli telefonis teenuse nime ja kinnita ainult enda algatatud sisselogimine.</p></main>
<script src="/viewer.js"></script></html>`

const viewerJS = `const key=location.hash.slice(1), img=document.querySelector('img'), label=document.querySelector('p');
history.replaceState(null,'','/');
let url, expiry;
function clearFrame(){
 img.hidden=true;
 img.removeAttribute('src');
 if(url)URL.revokeObjectURL(url);
 url=null;
}
async function refresh(){
 try{
  if(!key)throw Error();
  const response=await fetch('/frame',{headers:{'X-Viewer':key},cache:'no-store',redirect:'error',signal:AbortSignal.timeout(2500)});
  if(!response.ok)throw Error();
  clearTimeout(expiry);
  if(response.status===204)clearFrame();
  else{
   const next=URL.createObjectURL(await response.blob());
   if(url)URL.revokeObjectURL(url);
   img.src=next;url=next;img.hidden=false;
   expiry=setTimeout(clearFrame,3000);
  }
  setTimeout(refresh,450);
 }catch{
  clearFrame();
  label.textContent='QR-koodi kuvamine lõppes. Vaata tulemust terminalist.';
 }
}
window.addEventListener('pagehide',clearFrame);
refresh();`

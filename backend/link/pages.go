package link

import (
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// page is rendered for visitors hitting /{code} when they can't be redirected
// straight away (not found, inactive, expired, password-protected) or asked
// for a preview.
type page struct {
	Title    string
	Message  string
	Form     bool
	Error    string
	Dest     string // preview: destination URL ("" when hidden)
	Continue string // preview: path that performs the real redirect
	Token    string // review after a password: Continue POSTs this instead of following the path
}

var pageTmpl = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex">
<title>{{.Title}} · pendekin</title>
<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;700&family=Instrument+Serif:ital@0;1&display=swap" rel="stylesheet">
<style>
:root{--ac:#d4ff3f;--ln:#262626;--mono:"Geist Mono",ui-monospace,Consolas,monospace;--serif:"Instrument Serif",Georgia,serif}
*{box-sizing:border-box}
html{color-scheme:dark}
body{margin:0;min-height:100vh;display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);position:relative;overflow-x:hidden;background:#080808;color:#ededed;font-family:Geist,Inter,"Segoe UI",system-ui,sans-serif;-webkit-font-smoothing:antialiased}
.ghostword{position:fixed;left:50%;bottom:-.24em;transform:translateX(-50%);margin:0;font:italic 27vw/1 var(--serif);white-space:nowrap;color:transparent;-webkit-text-stroke:1px rgba(255,255,255,.07);pointer-events:none;user-select:none}
.art{position:relative;display:flex;flex-direction:column;justify-content:space-between;gap:16px;padding:32px 40px;border-right:1px solid var(--ln);overflow:hidden;
background-image:radial-gradient(closest-side at 50% 50%,rgba(212,255,63,.09),transparent),radial-gradient(rgba(255,255,255,.1) 1px,transparent 1px);background-size:100% 100%,26px 26px}
.brand{position:relative;font:700 13px var(--mono);letter-spacing:.35em;color:#fff;text-decoration:none}
.illo{flex:1;min-height:0;display:flex;align-items:center;justify-content:center;animation:rise .9s cubic-bezier(.16,1,.3,1) both}
.illo svg{width:100%;max-width:520px;max-height:68vh;overflow:visible}
.cap{position:relative;margin:0;font:12px var(--mono);color:#737373}
.main{position:relative;display:flex;flex-direction:column;justify-content:center;padding:40px clamp(24px,5vw,72px)}
.in{width:100%;max-width:460px;animation:rise .9s .1s cubic-bezier(.16,1,.3,1) both}
.kick{display:flex;align-items:center;gap:10px;margin:0 0 18px;font:12px var(--mono);letter-spacing:.14em;text-transform:uppercase;color:var(--ac)}
.kick::before{content:"";width:28px;height:1px;background:var(--ac)}
h1{margin:0 0 14px;font:400 clamp(52px,6.4vw,92px)/.95 var(--serif);letter-spacing:-.02em;color:#fff}
h1 em{display:block;color:var(--ac)}
p.m{color:#8f8f8f;font-size:16px;margin:0 0 26px}
.k{font:12px var(--mono);letter-spacing:.1em;text-transform:uppercase;color:#8f8f8f;display:block;margin:0 0 8px 4px}
input{width:100%;border:1px solid #333;background:#121212;color:#f5f5f5;border-radius:999px;padding:15px 20px;font:inherit;font-size:15px;outline:none;transition:border-color .2s,box-shadow .2s}
input:focus{border-color:var(--ac);box-shadow:0 0 0 4px rgba(212,255,63,.13)}
button,a.b{display:flex;align-items:center;justify-content:space-between;gap:8px;width:100%;margin-top:20px;border:0;border-radius:999px;background:var(--ac);color:#000;padding:16px 24px;font:inherit;font-size:15px;font-weight:600;cursor:pointer;text-decoration:none;transition:transform .2s,box-shadow .2s}
button:hover,a.b:hover{box-shadow:0 0 40px rgba(212,255,63,.35);transform:translateY(-2px)}
button:active,a.b:active{transform:none}
button:focus-visible,a.b:focus-visible,.brand:focus-visible{outline:2px solid #fff;outline-offset:3px}
.ar{transition:transform .2s;font-size:18px;line-height:1}
button:hover .ar,a.b:hover .ar{transform:translateX(5px)}
.d{word-break:break-all;border:1px solid #333;background:#121212;border-radius:18px;padding:14px 16px;font-size:13px;color:#d4d4d4;margin:0}
.dest{display:flex;gap:14px;align-items:center;border:1px solid #333;background:#101010;border-radius:20px;padding:16px}
.av{flex:none;width:52px;height:52px;border-radius:15px;display:flex;align-items:center;justify-content:center;background:#fff;color:#000;font:italic 30px var(--serif)}
.di{min-width:0;flex:1}
.host{margin:0;font-size:18px;font-weight:500;color:#fff;word-break:break-all}
.url{margin:3px 0 0;font:12px/1.45 var(--mono);color:#737373;word-break:break-all;display:-webkit-box;-webkit-line-clamp:3;-webkit-box-orient:vertical;overflow:hidden}
.chip{display:inline-flex;align-items:center;gap:7px;margin-top:12px;font:12px var(--mono);color:#a3a3a3}
.chip i{width:7px;height:7px;border-radius:50%;background:var(--ac);box-shadow:0 0 8px var(--ac)}
.chip.w{color:#fbbf24}.chip.w i{background:#fbbf24;box-shadow:0 0 8px #fbbf24}
.e{margin:12px 0 0;border:1px solid rgba(127,29,29,.6);background:rgba(69,10,10,.4);color:#fca5a5;border-radius:16px;padding:10px 14px;font-size:14px}
.ln{stroke:#fff;stroke-width:3}.ln.dim{stroke:#3a3a3a}.thick{stroke-width:5;stroke-linecap:round}
.ac{stroke:var(--ac)}.ac-f{fill:var(--ac)}.sf{fill:#111}
.glow{filter:drop-shadow(0 0 14px rgba(212,255,63,.65))}
.lb{font:11px var(--mono);letter-spacing:.14em;fill:#737373}
.big{font:italic 64px var(--serif);fill:#fff}
.ghost{font:italic 250px var(--serif);fill:none;stroke:#333;stroke-width:1.5}
.travel{offset-path:path("M14 330C70 90 150 470 186 280S70 110 170 150 262 400 120 372 190 170 262 260L440 260");animation:travel 6s cubic-bezier(.45,0,.55,1) infinite}
.tw{animation:tw 3s ease-in-out infinite}.t2{animation-delay:1s}.t3{animation-delay:2s}
.orbit{transform-origin:260px 260px;animation:spin 40s linear infinite}
.pulse{animation:pulse 2.4s ease-in-out infinite}
.dash{animation:fall 1s linear infinite}
@keyframes rise{from{opacity:0;transform:translateY(18px)}to{opacity:1;transform:none}}
@keyframes travel{from{offset-distance:0%}to{offset-distance:100%}}
@keyframes tw{0%,100%{opacity:.25}50%{opacity:1}}
@keyframes spin{to{transform:rotate(360deg)}}
@keyframes pulse{0%,100%{opacity:.65}50%{opacity:1}}
@keyframes fall{to{stroke-dashoffset:-13}}
@media (max-width:860px){body{display:block}.art{border-right:0;border-bottom:1px solid var(--ln);padding:20px 20px 12px}.illo svg{max-height:230px}.cap{display:none}.main{padding:28px 20px 56px}h1{font-size:clamp(46px,14vw,64px)}}
@media (prefers-reduced-motion:reduce){*,*::before,*::after{animation:none!important;transition:none!important}.travel{offset-distance:100%}}
</style></head><body>
{{$s := .Scene}}<p class="ghostword" aria-hidden="true">pendekin</p>
<aside class="art"><a class="brand" href="/">PENDEKIN</a><div class="illo">{{$s.Art}}</div><p class="cap">{{$s.Caption}}</p></aside>
<main class="main"><div class="in">
<p class="kick">{{$s.Kicker}}</p>
<h1>{{.TitleStart}} <em>{{.TitleEnd}}</em></h1>
<p class="m">{{.Message}}</p>
{{define "dest"}}{{if .Dest}}<div class="dest"><div class="av" aria-hidden="true">{{.DestInitial}}</div><div class="di"><p class="host">{{.DestHost}}</p><p class="url">{{.Dest}}</p></div></div>
{{if .DestSecure}}<span class="chip"><i></i>Encrypted connection (HTTPS)</span>{{else}}<span class="chip w"><i></i>Not encrypted (no HTTPS)</span>{{end}}{{else}}<p class="d">A password-protected destination</p>{{end}}{{end}}{{if .Form}}<form method="post" autocomplete="off">
<label class="k" for="pw">Password</label>
<input id="pw" name="password" type="password" required autofocus maxlength="128">
{{if .Error}}<p class="e">{{.Error}}</p>{{end}}
<button type="submit">Continue <span class="ar" aria-hidden="true">→</span></button>
</form>{{else if .Token}}{{template "dest" .}}
<form method="post" autocomplete="off"><input type="hidden" name="token" value="{{.Token}}"><button type="submit">Continue <span class="ar" aria-hidden="true">→</span></button></form>{{else if .Continue}}{{template "dest" .}}
<a class="b" href="{{.Continue}}" rel="noreferrer">Continue <span class="ar" aria-hidden="true">→</span></a>{{else}}<a class="b" href="/">Create your own short link <span class="ar" aria-hidden="true">→</span></a>{{end}}
</div></main></body></html>`))

// TitleStart and TitleEnd split the headline so its last word can be styled.
func (p page) TitleStart() string {
	if i := strings.LastIndex(p.Title, " "); i >= 0 {
		return p.Title[:i]
	}
	return ""
}

func (p page) TitleEnd() string {
	return p.Title[strings.LastIndex(p.Title, " ")+1:]
}

// DestHost is the hostname the visitor will land on. Hostname ignores userinfo,
// so "https://google.com@evil.com" shows evil.com.
func (p page) DestHost() string {
	if u, err := url.Parse(p.Dest); err == nil && u.Hostname() != "" {
		return strings.TrimPrefix(u.Hostname(), "www.")
	}
	return p.Dest
}

// DestInitial is the letter shown in the destination's badge.
func (p page) DestInitial() string {
	for _, r := range p.DestHost() {
		return strings.ToUpper(string(r))
	}
	return "?"
}

// DestSecure reports whether the destination uses HTTPS.
func (p page) DestSecure() bool {
	return strings.HasPrefix(strings.ToLower(p.Dest), "https://")
}

func renderPage(w http.ResponseWriter, status int, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	if err := pageTmpl.Execute(w, p); err != nil {
		log.Printf("[WARN] render page: %v", err)
	}
}

func (l *Link) hasOG() bool {
	return l.OgTitle != nil || l.OgDescription != nil || l.OgImage != nil
}

// ogTmpl is served only to social crawlers so shares show the owner's custom
// preview; real visitors are redirected before this is reached.
var ogTmpl = template.Must(template.New("og").Parse(`<!doctype html>
<html><head><meta charset="utf-8">
<title>{{.Title}}</title>
<meta property="og:type" content="website">
<meta property="og:url" content="{{.URL}}">
<meta property="og:title" content="{{.Title}}">
{{if .Description}}<meta property="og:description" content="{{.Description}}"><meta name="description" content="{{.Description}}">{{end}}
{{if .Image}}<meta property="og:image" content="{{.Image}}"><meta name="twitter:image" content="{{.Image}}">{{end}}
<meta name="twitter:card" content="{{if .Image}}summary_large_image{{else}}summary{{end}}">
<meta name="twitter:title" content="{{.Title}}">
</head><body></body></html>`))

func renderOG(w http.ResponseWriter, l *Link) {
	d := struct{ URL, Title, Description, Image string }{URL: l.Short, Title: l.Short}
	if l.OgTitle != nil {
		d.Title = *l.OgTitle
	} else if l.Title != nil {
		d.Title = *l.Title
	}
	if l.OgDescription != nil {
		d.Description = *l.OgDescription
	}
	if l.OgImage != nil {
		d.Image = *l.OgImage
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := ogTmpl.Execute(w, d); err != nil {
		log.Printf("[WARN] render og: %v", err)
	}
}

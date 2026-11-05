package link

import "html/template"

// scene is the illustration and small print shown beside a visitor page.
type scene struct {
	Kicker  string
	Caption string
	Art     template.HTML
}

const sparkle = `M0-13C1.5-3 3-1.5 13 0 3 1.5 1.5 3 0 13-1.5 3-3 1.5-13 0-3-1.5-1.5-3 0-13Z`

const artOpen = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<circle cx="440" cy="260" r="70" class="sf"/><circle cx="440" cy="260" r="46" class="ln dim"/><circle cx="440" cy="260" r="24" class="ac-f glow"/>
<path d="M430 260h20m-8-8 8 8-8 8" stroke="#0a0a0a" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>
<path class="ln thick" d="M14 330C70 90 150 470 186 280S70 110 170 150 262 400 120 372 190 170 262 260"/>
<path class="ac thick" d="M292 260H372"/>
<rect x="258" y="226" width="38" height="68" rx="13" class="sf ln"/><path class="ln dim" d="M270 244v32m14-32v32"/>
<circle r="7" class="ac-f glow travel"/>
<g class="tw" transform="translate(420 96)"><path d="` + sparkle + `" fill="#fff"/></g>
<g class="tw t2" transform="translate(312 150) scale(.55)"><path d="` + sparkle + `" class="ac-f"/></g>
<g class="tw t3" transform="translate(350 420) scale(.8)"><path d="` + sparkle + `" fill="#fff"/></g>
<text x="14" y="470" class="lb">LONG &amp; TANGLED</text><text x="506" y="360" text-anchor="end" class="lb">SHORT &amp; STRAIGHT</text>
</svg>`

const artLock = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<g class="orbit"><circle cx="260" cy="260" r="232" class="ln dim" stroke-dasharray="3 11"/><circle cx="260" cy="28" r="7" class="ac-f glow"/><circle cx="60" cy="376" r="4" fill="#fff"/></g>
<g class="ln dim" stroke-width="10"><rect x="-6" y="330" width="96" height="46" rx="23" transform="rotate(-24 42 353)"/><rect x="72" y="306" width="96" height="46" rx="23" transform="rotate(-24 120 329)"/><rect x="352" y="306" width="96" height="46" rx="23" transform="rotate(24 400 329)"/><rect x="430" y="330" width="96" height="46" rx="23" transform="rotate(24 478 353)"/></g>
<path d="M186 240v-72a74 74 0 0 1 148 0v72" stroke="#fff" stroke-width="26"/>
<path d="M186 240v-72a74 74 0 0 1 148 0v72" stroke="#0a0a0a" stroke-width="18"/>
<rect x="136" y="228" width="248" height="200" rx="44" fill="#111" stroke="#fff" stroke-width="4"/>
<path class="ln dim" d="M168 262h184"/>
<circle cx="260" cy="316" r="24" class="ac-f glow pulse"/><path d="M251 330h18l7 46h-32Z" class="ac-f"/>
<g class="tw" transform="translate(418 130)"><path d="` + sparkle + `" fill="#fff"/></g>
<g class="tw t2" transform="translate(96 150) scale(.7)"><path d="` + sparkle + `" class="ac-f"/></g>
</svg>`

const artHourglass = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<g class="orbit"><circle cx="260" cy="260" r="232" class="ln dim" stroke-width="10" stroke-dasharray="2 34"/></g>
<path d="M172 96h176M172 424h176" stroke="#fff" stroke-width="16" stroke-linecap="round"/>
<path class="ln" stroke-width="4" d="M192 96v50c0 50 56 72 56 114s-56 64-56 114v50m136-328v50c0 50-56 72-56 114s56 64 56 114v50"/>
<path d="M218 176h84c-8 26-34 44-42 62-8-18-34-36-42-62Z" fill="#fff" opacity=".85"/>
<path class="ac dash" stroke-width="4" stroke-dasharray="3 10" stroke-linecap="round" d="M260 240v130"/>
<path d="M200 416c6-34 38-58 60-60 22 2 54 26 60 60Z" class="ac-f glow"/>
<g class="tw" transform="translate(410 150)"><path d="` + sparkle + `" fill="#fff"/></g>
<g class="tw t2" transform="translate(100 340) scale(.7)"><path d="` + sparkle + `" class="ac-f"/></g>
</svg>`

const artGauge = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<path d="M70 340a190 190 0 0 1 380 0" class="ln dim" stroke-width="30"/>
<path d="M70 340a190 190 0 0 1 380 0" class="ac glow" stroke-width="30" stroke-dasharray="20 9"/>
<path d="M260 340 424 322" stroke="#fff" stroke-width="8" stroke-linecap="round"/>
<circle cx="260" cy="340" r="26" fill="#111" stroke="#fff" stroke-width="4"/><circle cx="260" cy="340" r="8" class="ac-f"/>
<text x="260" y="432" text-anchor="middle" class="big">MAX</text>
<text x="70" y="392" text-anchor="middle" class="lb">0</text><text x="450" y="392" text-anchor="middle" class="lb">LIMIT</text>
<g class="tw" transform="translate(446 110)"><path d="` + sparkle + `" fill="#fff"/></g>
<g class="tw t2" transform="translate(84 112) scale(.7)"><path d="` + sparkle + `" class="ac-f"/></g>
</svg>`

const artOff = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<rect x="90" y="120" width="340" height="170" rx="85" fill="#111" stroke="#fff" stroke-width="4"/>
<circle cx="175" cy="205" r="62" fill="#262626" stroke="#fff" stroke-width="4"/><path class="ln" stroke-width="6" stroke-linecap="round" d="M175 176v26m-20-14a28 28 0 1 0 40 0"/>
<text x="330" y="222" text-anchor="middle" class="big">OFF</text>
<path class="ln" stroke-width="6" stroke-linecap="round" d="M260 290c0 60-130 30-130 90v22"/>
<rect x="104" y="402" width="52" height="42" rx="10" fill="#111" stroke="#fff" stroke-width="4"/><path stroke="#fff" stroke-width="6" stroke-linecap="round" d="M118 444v22m24-22v22"/>
<rect x="320" y="440" width="96" height="50" rx="12" class="ln dim"/><path class="ac" stroke-width="6" stroke-linecap="round" d="M352 456v18m32-18v18"/>
<g class="tw" transform="translate(246 454)"><path d="` + sparkle + `" class="ac-f"/></g>
</svg>`

const artSnapped = `<svg viewBox="0 0 520 520" fill="none" aria-hidden="true">
<text x="260" y="330" text-anchor="middle" class="ghost">404</text>
<g stroke="#fff" stroke-width="16"><rect x="-30" y="286" width="130" height="62" rx="31" transform="rotate(-22 35 317)"/><path stroke-linecap="round" d="M108 232a31 31 0 0 1 40-17l58 24"/><path stroke-linecap="round" d="M148 306l52-21"/></g>
<g stroke="#fff" stroke-width="16"><rect x="420" y="172" width="130" height="62" rx="31" transform="rotate(-22 485 203)"/><path stroke-linecap="round" d="M412 288a31 31 0 0 1-40 17l-58-24"/><path stroke-linecap="round" d="M372 214l-52 21"/></g>
<g class="ac" stroke-width="6" stroke-linecap="round"><path class="pulse" d="M262 196v44M226 214l18 30M298 214l-18 30M262 324v-44M226 306l18-30M298 306l-18-30"/></g>
<g class="tw" transform="translate(120 120)"><path d="` + sparkle + `" fill="#fff"/></g>
<g class="tw t2" transform="translate(410 400) scale(.8)"><path d="` + sparkle + `" class="ac-f"/></g>
</svg>`

var scenes = map[string]scene{
	"Before you continue": {"Destination check", "Look before you leap.", artOpen},
	"Link preview":        {"Link preview", "No click counted. Just looking.", artOpen},
	"Protected link":      {"Locked", "Only people with the password get through.", artLock},
	"Link expired":        {"Time's up", "Every link has its hour. This one's passed.", artHourglass},
	"Link used up":        {"Limit reached", "This link gave all the clicks it had.", artGauge},
	"Link inactive":       {"Switched off", "The owner pulled the plug on this one.", artOff},
	"Unavailable":         {"Back soon", "We're having a moment. Try again shortly.", artOff},
	"Link not found":      {"Error 404", "This chain doesn't lead anywhere.", artSnapped},
}

// Scene returns the illustration for this page; unknown titles get the 404 art.
func (p page) Scene() scene {
	if s, ok := scenes[p.Title]; ok {
		return s
	}
	return scenes["Link not found"]
}

package setup

import (
	_ "embed"
	"fmt"
	"strings"
)

// The Dcore look and its Vietnamese/English interface. The dictionary is generated from the page's
// own strings and embedded; the page's English is what the Go code serves, and the browser swaps in
// the Vietnamese when the interface is set to it.
//
//go:embed dcore.js
var dcoreJS string

const dcoreCSS = `
/* Dcore */
html{scroll-behavior:smooth}
body{background:
 radial-gradient(1100px 560px at 8% -12%,color-mix(in srgb,var(--accent) 24%,transparent),transparent 62%),
 radial-gradient(900px 520px at 105% -5%,color-mix(in srgb,var(--accent) 12%,transparent),transparent 58%),
 var(--bg);
 background-attachment:fixed;
 -webkit-font-smoothing:antialiased;text-rendering:optimizeLegibility}
.wrap{max-width:80rem;padding-top:1.7rem}
h1{font-size:clamp(1.65rem,3vw,2.15rem);font-weight:750;letter-spacing:-.03em}
h2{letter-spacing:-.015em}
p.sub{margin-bottom:1.1rem}
.dcore-brand{display:flex;align-items:center;gap:.8rem;margin:0 0 1.25rem;padding:.7rem .85rem;border:1px solid color-mix(in srgb,var(--text) 12%,var(--line));border-radius:16px;background:color-mix(in srgb,var(--bg) 62%,transparent);backdrop-filter:blur(16px);box-shadow:0 10px 30px color-mix(in srgb,#000 18%,transparent)}
.dcore-mark{flex:none;display:grid;place-items:center;width:2.35rem;height:2.35rem;border-radius:12px;background:linear-gradient(135deg,var(--accent),color-mix(in srgb,var(--accent) 45%,var(--text)));color:var(--bg);font-weight:800;font-size:1.2rem;box-shadow:0 6px 18px color-mix(in srgb,var(--accent) 35%,transparent)}
.dcore-name{display:flex;flex-direction:column;line-height:1.1}
.dcore-name strong{font-size:1.05rem;letter-spacing:.12em}
.dcore-name small{color:var(--dimtext);font-size:.72rem;letter-spacing:.04em;text-transform:uppercase}
.dcore-lang{margin-left:auto;min-height:2.1rem;padding:.35rem .8rem;border-radius:999px;background:color-mix(in srgb,var(--text) 7%,transparent);color:var(--text);border:1px solid color-mix(in srgb,var(--text) 16%,var(--line));font-size:.8rem;font-weight:700;letter-spacing:.05em;box-shadow:none}
.dcore-lang:hover{background:color-mix(in srgb,var(--accent) 16%,transparent);border-color:color-mix(in srgb,var(--accent) 45%,var(--line));transform:none}
nav.rail{background:color-mix(in srgb,var(--bg) 72%,transparent);backdrop-filter:blur(16px);border:1px solid color-mix(in srgb,var(--text) 11%,var(--line));border-radius:18px;padding:.55rem;box-shadow:0 12px 32px color-mix(in srgb,#000 16%,transparent)}
nav.rail a{border-radius:12px;transition:background .18s ease,color .18s ease,border-color .18s ease,transform .18s ease}
nav.rail a:hover{transform:translateX(2px)}
nav.rail a.on{background:linear-gradient(135deg,var(--accent),color-mix(in srgb,var(--accent) 62%,var(--text)));color:var(--bg);border-color:transparent;box-shadow:0 6px 18px color-mix(in srgb,var(--accent) 28%,transparent)}
nav.rail a.on small{color:color-mix(in srgb,var(--bg) 82%,transparent)}
details.card{background:color-mix(in srgb,var(--text) 4.5%,var(--bg));backdrop-filter:blur(14px);border-color:color-mix(in srgb,var(--text) 12%,var(--line));box-shadow:0 10px 28px color-mix(in srgb,#000 14%,transparent);transition:transform .18s ease,border-color .18s ease,box-shadow .18s ease}
details.card:hover{transform:translateY(-2px);border-color:color-mix(in srgb,var(--accent) 35%,var(--line));box-shadow:0 14px 34px color-mix(in srgb,#000 20%,transparent)}
details.card[open]{transform:none;border-color:color-mix(in srgb,var(--accent) 28%,var(--line))}
details.card>summary{padding:.85rem 1rem}
details.card>.in{padding:1rem 1.1rem 1.15rem}
button{background:linear-gradient(135deg,var(--accent),color-mix(in srgb,var(--accent) 65%,var(--text)));box-shadow:0 6px 18px color-mix(in srgb,var(--accent) 22%,transparent);transition:transform .15s ease,filter .15s ease,box-shadow .15s ease}
button:hover{transform:translateY(-1px);filter:brightness(1.06);box-shadow:0 9px 22px color-mix(in srgb,var(--accent) 28%,transparent)}
button.quiet{background:color-mix(in srgb,var(--text) 7%,transparent);box-shadow:none;border-color:color-mix(in srgb,var(--text) 16%,var(--line))}
button.quiet:hover{background:color-mix(in srgb,var(--accent) 12%,transparent);filter:none}
button.danger{background:transparent;box-shadow:none;border-color:color-mix(in srgb,var(--bad) 70%,transparent)}
button.danger:hover{background:color-mix(in srgb,var(--bad) 12%,transparent);filter:none}
input,select,textarea{background:color-mix(in srgb,var(--text) 5%,transparent);border-color:color-mix(in srgb,var(--text) 18%,var(--line));transition:border-color .15s ease,box-shadow .15s ease,background .15s ease}
input:focus,select:focus,textarea:focus{border-color:color-mix(in srgb,var(--accent) 70%,var(--line));box-shadow:0 0 0 3px color-mix(in srgb,var(--accent) 18%,transparent);outline:none}
.banner{backdrop-filter:blur(10px)}
details>summary::after{transition:transform .18s ease}
@media (max-width:44rem){
 .wrap{padding-top:1rem}
 .dcore-brand{margin-bottom:.8rem}
 nav.rail{top:0;border-radius:14px}
}
@media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important;scroll-behavior:auto!important}}
`

func dcoreHead() string {
	return fmt.Sprintf(`<style>%s</style><script>%s</script>`, dcoreCSS,
		strings.ReplaceAll(dcoreJS, "</script>", `<\/script>`))
}

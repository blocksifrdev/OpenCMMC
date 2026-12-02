package main

// Public visual tokens mirrored from docs/assets/theme.css. The local workbench
// embeds them so no remote styles, scripts or relaxed CSP are required.
const openCMMCTheme = `:root{color-scheme:light;--ink:#171915;--cream:#f6f2e9;--white:#fffdf8;--muted:#575a51;--line:#d8d0bf;--gold:#b99a60;--gold-light:#e6d4ad;--gold-dark:#73541f;--link:#365244;--focus:#a17b36;--radius:14px;--font:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;--display:Georgia,"Times New Roman",serif}
*{box-sizing:border-box}html{background:var(--cream);color:var(--ink)}body{font-family:var(--font);color:var(--ink);background:var(--cream);line-height:1.65}h1,h2,h3{line-height:1.16;letter-spacing:-.025em}h1,h2{font-family:var(--display);font-weight:400}a{text-underline-offset:4px}a:focus-visible,button:focus-visible,input:focus-visible,select:focus-visible,textarea:focus-visible,summary:focus-visible{outline:3px solid var(--focus);outline-offset:4px}button,.button,.btn{font-family:var(--font);font-weight:650;min-height:48px;border-radius:5px}header{background:var(--ink);color:var(--cream)}header a{color:inherit}header .brand-shell{max-width:1160px;margin:auto;display:flex;align-items:center;justify-content:space-between;gap:18px;flex-wrap:wrap}header .brand-name{font-size:1.25rem;font-weight:700;letter-spacing:-.035em;text-decoration:none}header .brand-nav{display:flex;flex-wrap:wrap;gap:16px;font-size:.9rem}header .brand-nav a{text-decoration:none}.muted,.small,small{color:var(--muted)}code{overflow-wrap:anywhere}summary{cursor:pointer}@media print{header,.brand-nav,.no-print{display:none}html,body{background:white;color:#171915}}

/* Local workbench layout keeps the public visual identity, with offline controls. */
body{margin:0;max-width:none;padding:0}
header,.top{background:var(--ink);color:var(--cream);padding:20px 24px;border-bottom:1px solid #b99a6050}
header .brand-shell{max-width:1160px}
header .brand-nav a{color:var(--cream)}header .brand-nav a:hover{color:var(--gold-light)}header .brand-name{display:inline-flex;align-items:center;gap:10px}.brand-monogram{display:grid;place-items:center;width:36px;height:36px;border-radius:50%;border:1px solid var(--gold);font:19px var(--display);color:var(--gold-light);letter-spacing:-.12em;padding-right:2px}.brand-sub{display:block;font:9px/1.5 var(--font);letter-spacing:.2em;color:#cbbb9d;text-transform:uppercase}
main{margin:0 auto;padding:30px 22px}
.intro,.panel,.item,.service-card,.choice,article,main>section{border-color:var(--line);border-radius:var(--radius)}.intro,.panel,main>section{background:var(--white);box-shadow:0 8px 26px #17191506}.intro{border-top:2px solid var(--gold)}.choice:hover{border-color:var(--gold-dark)}.choice:has(input:checked){border-color:var(--gold-dark);background:#f2eddf}
.guide,.notice{background:#ede8dc;border-color:var(--line);border-radius:var(--radius)}
a{color:var(--link)}header a{color:inherit}
input:not([type=checkbox]),select,textarea{border-color:#a8a59b;border-radius:6px}
input[type=checkbox]{width:20px;height:20px;max-width:20px;vertical-align:middle}
button,.button,.btn{background:var(--ink);color:white;border:1px solid var(--ink);min-height:48px}button:hover,.button:hover,.btn:hover{background:#344034}input[type=checkbox]{accent-color:var(--gold-dark)}
small,.muted{color:var(--muted)}
h1{font-size:clamp(2.3rem,4vw,3.4rem)}h2{font-size:clamp(1.6rem,2.6vw,2.25rem)}.guide h3,.service-card h3{font-family:var(--font)}.guide{border-left:3px solid var(--gold-dark)}.recovery-page h1{font-size:clamp(2rem,4vw,2.8rem)}
.recovery-page{max-width:720px;margin:24px auto;background:var(--white);border:1px solid var(--line);border-top:2px solid var(--gold);border-radius:var(--radius);padding:30px}
@media(max-width:760px){header,.top{padding:16px 18px}main{padding:16px}.recovery-page{margin:16px;padding:18px}.brand-nav{gap:12px}}
@media print{header,.top,.brand-nav{display:none}main{padding:0}article,section{break-inside:auto}}
`
const openCMMCBrandHeader = `<header class="top"><div class="brand-shell"><a href="/" class="brand-name"><span class="brand-monogram" aria-hidden="true">OC</span><span>OpenCMMC<span class="brand-sub">by BlockSiFr</span></span></a><nav class="brand-nav" aria-label="Workspace navigation"><a href="/">CMMC workspace</a><a href="/compliance">Choose frameworks</a><a href="/universal">Universal workspace</a></nav></div></header>`
const openCMMCRecoveryHeader = `<header class="top"><div class="brand-shell"><span class="brand-name"><span class="brand-monogram" aria-hidden="true">OC</span><span>OpenCMMC<span class="brand-sub">by BlockSiFr</span></span></span><span>Private local workspace</span></div></header>`

package main

// Public visual tokens mirrored from docs/assets/theme.css. The local workbench
// embeds them so no remote styles, scripts or relaxed CSP are required.
const openCMMCTheme = `:root{color-scheme:light;--ink:#181916;--cream:#f7f4ed;--white:#fff;--muted:#55564e;--line:#ded8cc;--gold:#bba173;--link:#254d78;--focus:#92692e;--radius:9px;--font:system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif}
*{box-sizing:border-box}html{background:var(--cream);color:var(--ink)}body{font-family:var(--font);color:var(--ink);background:var(--cream);line-height:1.6}
h1,h2,h3{line-height:1.2;letter-spacing:-.035em}a{text-underline-offset:3px}a:focus-visible,button:focus-visible,input:focus-visible,select:focus-visible,textarea:focus-visible,summary:focus-visible{outline:3px solid var(--focus);outline-offset:3px}
button,.button,.btn{font-family:var(--font);font-weight:650;min-height:44px;border-radius:6px}header{background:var(--ink);color:var(--cream)}header a{color:inherit}
header .brand-shell{max-width:1160px;margin:auto;display:flex;align-items:center;justify-content:space-between;gap:18px;flex-wrap:wrap}header .brand-name{font-size:1.2rem;font-weight:750;letter-spacing:-.04em;text-decoration:none}header .brand-nav{display:flex;flex-wrap:wrap;gap:16px;font-size:.9rem}header .brand-nav a{text-decoration:none}
.muted,.small,small{color:var(--muted)}code{overflow-wrap:anywhere}summary{cursor:pointer}
@media print{header,.brand-nav,.no-print{display:none}html,body{background:white;color:#181916}}

/* Local workbench layout keeps the public visual identity, with offline controls. */
body{margin:0;max-width:none;padding:0}
header,.top{background:var(--ink);color:var(--cream);padding:18px 24px}
header .brand-shell{max-width:1160px}
header .brand-nav a{color:var(--cream)}
main{margin:0 auto;padding:24px 18px}
.intro,.panel,.item,.service-card,.choice,article,main>section{border-color:var(--line);border-radius:var(--radius)}
.guide,.notice{background:#ede8dc;border-color:var(--line);border-radius:var(--radius)}
a{color:var(--link)}header a{color:inherit}
input:not([type=checkbox]),select,textarea{border-color:#a8a59b;border-radius:6px}
input[type=checkbox]{width:20px;height:20px;max-width:20px;vertical-align:middle}
button,.button,.btn{background:var(--ink);color:white;border:1px solid var(--ink)}
small,.muted{color:var(--muted)}
h1{font-size:clamp(1.8rem,4vw,2.5rem)}h2{font-size:clamp(1.25rem,2.5vw,1.8rem)}
.recovery-page{max-width:720px;margin:24px auto;background:white;border:1px solid var(--line);border-radius:var(--radius);padding:24px}
@media(max-width:760px){header,.top{padding:16px 18px}main{padding:16px}.recovery-page{margin:16px;padding:18px}.brand-nav{gap:12px}}
@media print{header,.top,.brand-nav{display:none}main{padding:0}article,section{break-inside:auto}}
`
const openCMMCBrandHeader = `<header class="top"><div class="brand-shell"><a href="/" class="brand-name">OpenCMMC</a><nav class="brand-nav" aria-label="Workspace navigation"><a href="/">CMMC workspace</a><a href="/compliance">Choose frameworks</a><a href="/universal">Universal workspace</a></nav></div></header>`
const openCMMCRecoveryHeader = `<header class="top"><div class="brand-shell"><span class="brand-name">OpenCMMC</span><span>Private local workspace</span></div></header>`

// Real Chromium acceptance test for the entirely local OpenCMMC workbench.
// Synthetic assessment only. Never print private access URLs or cookies.
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import http from "node:http";
import { readFile, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { chromium } from "playwright";

function startWorkbench(port, directory, concierge = false) {
    return new Promise((resolve, reject) => {
        const app = spawn(process.env.OPENCMMC_BIN || "./opencmmc", [
            "cmmc", "ui", "--data-dir", directory, "--port", String(port), ...(concierge ? ["--concierge"] : [])
        ], { stdio: ["ignore", "pipe", "pipe"] });
        let output = "";
        let stderr = "";
        let settled = false;
        const timeout = setTimeout(() => {
            fail(new Error("OpenCMMC local UI startup timed out"));
        }, 20000);
        function fail(error) {
            if (settled) return;
            settled = true;
            clearTimeout(timeout);
            app.kill("SIGTERM");
            reject(error);
        }
        app.once("error", fail);
        app.once("exit", code => {
            if (!settled) fail(new Error("OpenCMMC stopped before startup, code " + code + ": " + stderr.slice(-300)));
        });
        app.stderr.on("data", part => { stderr = (stderr + String(part)).slice(-1000); });
        app.stdout.on("data", part => {
            if (settled) return;
            output += String(part);
            const pattern = new RegExp("http://127\\.0\\.0\\.1:" + port + "/\\?access=[0-9a-f]{64}" + (concierge ? "&view=concierge" : ""));
            const matched = output.match(pattern);
            if (matched) {
                settled = true;
                clearTimeout(timeout);
                resolve({app, privateUrl: matched[0]});
            }
        });
    });
}

async function listenProxy(port) {
    // ChromeOS can preserve an IPv6 local browser Origin while forwarding
    // requests to an IPv4 loopback listener with a rewritten Host header.
    const proxy = http.createServer((incoming, outgoing) => {
        const upstream = http.request({
            hostname: "127.0.0.1",
            port,
            method: incoming.method,
            path: incoming.url,
            headers: { ...incoming.headers, host: "127.0.0.1:" + port }
        }, response => {
            outgoing.writeHead(response.statusCode || 502, response.headers);
            response.pipe(outgoing);
        });
        upstream.on("error", () => {
            if (!outgoing.headersSent) outgoing.writeHead(502);
            outgoing.end();
        });
        incoming.pipe(upstream);
    });
    await new Promise((resolve, reject) => {
        proxy.once("error", reject);
        proxy.listen({host: "::1", port, ipv6Only: true}, resolve);
    });
    return proxy;
}

async function createAssessment(page, level, scope) {
    await page.getByRole("heading", {name: "Create an offline assessment"}).waitFor();
    const form = page.locator('form[action="/create"]');
    await form.locator('select[name="level"]').selectOption(level);
    await form.locator('input[name="scope"]').fill(scope);
    await form.getByRole("button", {name: "Create assessment"}).click();
    await page.waitForLoadState("domcontentloaded");
    if (await page.getByRole("heading", {name: /^Requirement /}).count() === 0) {
        // CI uses synthetic data only. Do not print cookies, private URLs,
        // form values, or raw request headers.
        const safeText = (await page.locator("body").innerText())
            .replace(/access=[^\\s&]*/g, "access=[REDACTED]")
            .slice(0, 800);
        throw new Error("Local assessment form did not open workspace. Safe synthetic page: " + safeText);
    }
}

async function recordGap(page) {
    const form = page.locator('form[action="/decide"]').first();
    await form.locator('select[name="decision"]').selectOption("GAP");
    await form.locator('input[name="reviewer"]').fill("Synthetic QA reviewer");
    await form.locator('textarea[name="rationale"]').fill("Browser acceptance test, not an assertion of compliance");
    await form.getByRole("button", {name: "Save requirement review"}).click();
}

async function exportJSON(page) {
    const awaiting = page.waitForEvent("download");
    await page.getByRole("link", {name: "Export local JSON findings"}).click();
    const download = await awaiting;
    const localPath = await download.path();
    const raw = await readFile(localPath, "utf8");
    assert.ok(raw.length > 100, "readiness download is empty");
    const parsed = JSON.parse(raw);
    assert.equal(typeof parsed, "object");
    return parsed;
}

const root = await mkdtemp(join(tmpdir(), "opencmmc-chromium-"));
const processes = [];
let browser;
let proxy;
try {
    const port = 18765;
    const first = await startWorkbench(port, join(root, "level1"), true);
    processes.push(first.app);
    browser = await chromium.launch({headless: true});
    const context = await browser.newContext({acceptDownloads: true});
    const page = await context.newPage();
    await page.goto(first.privateUrl, {waitUntil: "domcontentloaded"});
    await page.getByRole("heading", {name: "Universal Compliance Concierge"}).waitFor();
    assert.ok(!page.url().includes("access="), "private access code was retained in the browser URL");
    await page.getByRole("link", {name: "Open workspace"}).click();
    await page.getByRole("heading", {name: "Choose obligations to review"}).waitFor();
    await page.getByRole("link", {name: "Discover", exact: true}).click();
    await page.getByLabel("Work with health or patient information",{exact:true}).check();
    await page.getByLabel("Accept or process card payments",{exact:true}).check();
    await page.getByRole("button",{name:"Show me what to consider"}).click();
    await page.getByRole("heading",{name:"Review possible obligations"}).waitFor();
    await page.getByRole("button",{name:"Make my action plan"}).click();
    await page.getByRole("heading",{name:"Your starting plan"}).waitFor();
    await page.getByRole("link",{name:"PCI DSS",exact:true}).waitFor();
    await page.getByRole("link",{name:"HIPAA / HITECH",exact:true}).waitFor();
    await page.getByRole("button",{name:"Create or update my free workspace"}).click();
    await page.getByRole("heading",{name:"Your compliance work, together."}).waitFor();
    await page.locator('.grid a[href="/universal?framework=pci"]').click();
    async function addUniversalCriterion(title) {
        const form=page.locator('form[action="/universal/requirement"]');
        if (!(await form.isVisible())) await page.getByText("Add a source-linked requirement",{exact:true}).click();
        await form.locator('input[name="edition"]').fill("Synthetic test edition");
        await form.locator('input[name="reference"]').fill("TEST-ACCESS");
        await form.locator('input[name="title"]').fill(title);
        await form.locator('input[name="source_url"]').fill("https://example.com/criteria#access");
        await form.locator('select[name="topic"]').selectOption("access");
        await form.getByRole("button",{name:"Save requirement"}).click();
        await page.getByRole("heading",{name:title,exact:true}).waitFor();
    }
    await addUniversalCriterion("Synthetic payment access criterion");
    await page.getByText("Add approved local evidence",{exact:true}).click();
    const sharedForm=page.locator('form[action="/universal/evidence"]');
    await sharedForm.locator('input[name="label"]').fill("One synthetic shared file");
    await sharedForm.locator('select[name="topic"]').selectOption("access");
    await sharedForm.locator('input[name="file"]').setInputFiles({name:"synthetic.txt",mimeType:"text/plain",buffer:Buffer.from("Synthetic shared evidence only")});
    await sharedForm.locator('input[name="approved"]').check();
    await sharedForm.getByRole("button",{name:"Attach once, reuse when relevant"}).click();
    async function universalReview(decision) {
        await page.getByText("Record or update your review",{exact:true}).click();
        const form=page.locator('form[action="/universal/review"]');
        await form.locator('select[name="decision"]').selectOption(decision);
        await form.locator('input[name="reviewer"]').fill("Synthetic role");
        await form.locator('textarea[name="rationale"]').fill("Synthetic evidence review, not compliance");
        await form.locator('input[name="evidence"]').check();
        await form.getByRole("button",{name:"Save this review"}).click();
        await page.getByRole("status").filter({hasText:"Your framework-specific review was saved."}).waitFor();
    }
    await universalReview("REVIEWED_SUPPORTING");
    await page.locator('.grid a[href="/universal?framework=hipaa"]').click();
    await addUniversalCriterion("Synthetic healthcare access criterion");
    await page.getByText(/Recorded decision: NOT_REVIEWED/).waitFor();
    await universalReview("GAP");
    await page.getByText(/1 evidence files reused across reviews/).waitFor();
    await page.getByRole("link", {name: "Consolidated readiness report"}).click();
    await page.getByRole("heading", {name: "Consolidated readiness"}).waitFor();
    await page.getByRole("link", {name: "PCI DSS", exact: true}).waitFor();
    await page.getByRole("link", {name: "HIPAA / HITECH", exact: true}).waitFor();
    const reportDownload = page.waitForEvent("download");
    await page.getByRole("link", {name: "Download consolidated findings"}).click();
    const consolidated = JSON.parse(await readFile(await (await reportDownload).path(), "utf8"));
    assert.equal(consolidated.Coverage, "UNKNOWN");
    assert.equal(consolidated.Obligations.find(item => item.ID === "pci").Supporting, 1);
    assert.equal(consolidated.Obligations.find(item => item.ID === "hipaa").Gaps, 1);
    await page.goBack();
    await page.getByRole("heading",{name:"Consolidated action plan"}).waitFor();
    const graph=page.locator("#graph");
    await graph.getByText(/1 topics span multiple selected frameworks/).waitFor();
    await graph.getByText("Address recorded gaps",{exact:true}).waitFor();
    await graph.locator('form[action="/universal/impact"] select').selectOption("HIGH");
    await graph.getByRole("button",{name:"Save priority preference"}).click();
    await page.getByRole("status").filter({hasText:"Your business impact preference was saved."}).waitFor();
    await graph.getByText("Optional: ask for help implementing a change",{exact:true}).click();
    const draftForm=graph.locator('form[action="/universal/execution-request"]');
    await draftForm.locator('input[name="consent"]').check();
    const pendingDraft=page.waitForEvent("download");
    await draftForm.getByRole("button",{name:"Download optional implementation request"}).click();
    const draft=JSON.parse(await readFile(await (await pendingDraft).path(),"utf8"));
    assert.equal(draft.State,"LOCAL_DRAFT_NOT_SUBMITTED");
    assert.equal(draft.ExecutionAuthorized,false);
    assert.equal(draft.Transferred,false);
    assert.equal(draft.PaymentAuthorized,false);
    await page.getByRole("link",{name:"Read and print this framework's report"}).click();
    await page.getByRole("heading",{name:"HIPAA / HITECH",exact:true}).waitFor();
    await page.getByText("Coverage is unknown.",{exact:true}).waitFor();
    await page.getByRole("link", {name: "Requirement source"}).waitFor();
    await page.getByRole("link", {name: "Workspace", exact: true}).click();
    await page.getByLabel("Organizational policies", {exact: true}).check();
    await page.getByLabel("Contractual obligations", {exact: true}).check();
    await page.getByRole("button", {name: "Save my framework choices"}).click();
    await page.locator('.grid a[href="/universal?framework=internal-policy"]').click();
    await addUniversalCriterion("Synthetic policy review");
    await page.locator('.grid a[href="/universal?framework=contract-obligation"]').click();
    await addUniversalCriterion("Synthetic contract review");
    await page.getByRole("link",{name:"CMMC workbench",exact:true}).click();
    await page.getByText("Not sure which level to choose?", {exact: true}).click();
    await page.getByText(/Your actual obligation comes from your contract/).waitFor();

    await createAssessment(page, "1", "Synthetic Chromium Level 1");
    await page.getByRole("heading", {name: "Welcome back. Work at your own pace."}).waitFor();
    await page.getByRole("heading", {name: "What should I do next?"}).waitFor();
    await page.getByText("What could I use as evidence?", {exact: true}).click();
    await page.getByText(/For practice, use a made-up text file/).waitFor();
    await recordGap(page);
    await page.getByText(/Gaps: 1/).waitFor();
    const evidenceForm = page.locator('form[action="/evidence"]').first();
    await evidenceForm.locator('input[name="label"]').fill("Practice access review");
    await evidenceForm.locator('input[name="file"]').setInputFiles({
        name: "synthetic-proof.txt",
        mimeType: "text/plain",
        buffer: Buffer.from("synthetic browser regression evidence only\n")
    });
    await evidenceForm.getByRole("button", {name: "Attach evidence locally"}).click();
    await page.getByText(/1 local evidence reference/).waitFor();
    await page.getByRole("status").filter({hasText:"Your evidence was attached locally."}).waitFor();
    await page.getByRole("heading",{name:"Your evidence library"}).waitFor();
    await page.locator("#evidence-library").getByText("Practice access review",{exact:true}).waitFor();
    await page.getByRole("heading",{name:"Who is allowed to use your systems?"}).waitFor();
    await page.locator(".control").nth(1).click();
    await page.getByText("Reuse existing evidence",{exact:true}).click();
    await page.locator('form[action="/reuse"] select').selectOption({index:1});
    await page.getByRole("button",{name:"Link existing evidence"}).click();
    await page.getByRole("status").filter({hasText:"Your existing evidence was linked."}).waitFor();
    await page.getByText(/2 relationship\(s\)/).waitFor();
    await page.getByRole("link",{name:"Read your readiness report"}).click();
    await page.getByRole("heading",{name:"Your readiness report"}).waitFor();
    assert.equal(await page.locator("tbody tr").count(),15);
    await page.getByText("Readiness, not certification.",{exact:true}).waitFor();
    await page.getByRole("link",{name:"Return to your workspace"}).click();
    const findForm=page.locator('form:has(input[name="find"])');
    await findForm.locator('input[name="find"]').fill("visitors");
    await findForm.getByRole("button",{name:"Find",exact:true}).click();
    assert.equal(await page.locator(".control").count(),1);
    await page.getByRole("link",{name:"Show all",exact:true}).click();
    assert.equal(await page.locator(".control").count(),15);
    await page.getByText("Download a backup of your work",{exact:true}).click();
    await page.locator('form[action="/backup"] input[name="approved"]').check();
    const pendingBackup=page.waitForEvent("download");
    await page.getByRole("button",{name:"Download verified local backup"}).click();
    const backup=await pendingBackup;
    const backupBytes=await readFile(await backup.path());
    assert.equal(backupBytes.subarray(0,4).toString("hex"),"504b0304");
    await exportJSON(page);

    // Isolate hostile API-style requests from the browser navigation setup.
    // The forged cross-site POST must be rejected without modifying findings.
    const forged = await context.request.post("http://127.0.0.1:" + port + "/decide", {
        headers: {
            "Origin": "https://untrusted.invalid",
            "Sec-Fetch-Site": "cross-site",
            "Content-Type": "application/x-www-form-urlencoded"
        },
        data: "control=3.1.1&decision=IMPLEMENTED&csrf=bogus",
        failOnStatusCode: false
    });
    assert.equal(forged.status(), 403, "forged cross-site POST was not forbidden");
    await page.reload();
    await page.getByText(/Gaps: 1/).waitFor();

    proxy = await listenProxy(port);
    const forwarded = await browser.newContext({acceptDownloads: true});
    const forwardedPage = await forwarded.newPage();
    await forwardedPage.goto(first.privateUrl.replace("127.0.0.1", "[::1]"), {
        waitUntil: "domcontentloaded"
    });
    await forwardedPage.getByRole("link", {name: "CMMC workbench", exact: true}).click();
    await forwardedPage.getByRole("heading", {name: /^Requirement /}).waitFor();
    await forwardedPage.locator(".control").nth(1).click();
    await recordGap(forwardedPage);
    await forwardedPage.getByText(/Gaps: 2/).waitFor();
    await exportJSON(forwardedPage);

    const second = await startWorkbench(port + 1, join(root, "level2"));
    processes.push(second.app);
    const level2 = await browser.newContext({acceptDownloads: true});
    const level2Page = await level2.newPage();
    await level2Page.goto(second.privateUrl, {waitUntil: "domcontentloaded"});
    await createAssessment(level2Page, "2", "Synthetic Chromium Level 2");
    await exportJSON(level2Page);
    console.log("PASS: Chromium local sessions, cross-site rejection, Level 1 review/evidence/export, forwarded IPv6 origin and Level 2 export");
} finally {
    if (browser) await browser.close();
    if (proxy) await new Promise(resolve => proxy.close(resolve));
    for (const app of processes) app.kill("SIGTERM");
    await rm(root, {recursive: true, force: true});
}

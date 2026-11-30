// Real Chromium acceptance test for the entirely local OpenCMMC workbench.
// Synthetic assessment only. Never print private access URLs or cookies.
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import http from "node:http";
import { readFile, mkdir, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { chromium } from "playwright";

const desktopViewport = {width: 1280, height: 900};

async function captureUI(page, name) {
    const directory = process.env.OPENCMMC_SCREENSHOT_DIR;
    if (!directory) return;
    // Capture only these synthetic page contents, after private URL bootstrap.
    // Do not record browser traces, cookies, request headers or access URLs.
    assert.ok(!page.url().includes("access="), "cannot capture a private bootstrap page");
    await mkdir(directory, {recursive: true});
    await page.screenshot({path: join(directory, name + ".png"), fullPage: true});
}

function startWorkbench(port, directory) {
    return new Promise((resolve, reject) => {
        const app = spawn(process.env.OPENCMMC_BIN || "./opencmmc", [
            "cmmc", "ui", "--data-dir", directory, "--port", String(port)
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
            const pattern = new RegExp("http://127\\.0\\.0\\.1:" + port + "/\\?access=[0-9a-f]{64}");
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
    await page.getByRole("heading", {name: "Start an assessment"}).waitFor();
    const form = page.locator('form[action="/create"]');
    const choice = form.getByRole("radio", {name: new RegExp("^Level " + level + "\\b")});
    await choice.focus();
    await page.keyboard.press("Space");
    assert.ok(await choice.isChecked(), "the level cannot be selected with the keyboard");
    await form.getByRole("textbox", {name: "What are you reviewing?"}).fill(scope);
    await form.getByRole("button", {name: "Start assessment"}).click();
    await page.waitForLoadState("domcontentloaded");
    if (await page.locator('[data-assessment-level="' + level + '"]').count() === 0) {
        // CI uses synthetic data only. Do not print cookies, private URLs,
        // form values, or raw request headers.
        const safeText = (await page.locator("body").innerText())
            .replace(/access=[^\\s&]*/g, "access=[REDACTED]")
            .slice(0, 800);
        throw new Error("Local assessment form did not open workspace. Safe synthetic page: " + safeText);
    }
    await page.locator('[data-assessment-level="' + level + '"]').waitFor();
    if (level === "1") {
        assert.equal(await page.locator('.control[aria-current="page"]').count(), 1,
            "the selected requirement must be identified for assistive technology");
    }
}

async function recordGap(page) {
    const form = page.locator('form[action="/decide"]').first();
    await form.locator('select[name="decision"]').selectOption("GAP");
    await form.locator('input[name="reviewer"]').fill("Synthetic QA reviewer");
    await form.locator('textarea[name="rationale"]').fill("Browser acceptance test, not an assertion of compliance");
    await form.getByRole("button", {name: "Save review", exact: true}).click();
}

async function exportJSON(page) {
    const awaiting = page.waitForEvent("download");
    await page.getByRole("link", {name: "Download report", exact: true}).click();
    const download = await awaiting;
    const localPath = await download.path();
    const raw = await readFile(localPath, "utf8");
    assert.ok(raw.length > 100, "readiness download is empty");
    const parsed = JSON.parse(raw);
    assert.equal(typeof parsed, "object");
    return parsed;
}

async function expectNeedsWork(page, count) {
    const card = page.getByTestId("summary-needs-work");
    await card.waitFor();
    assert.equal((await card.innerText()).replace(/\s+/g, " ").trim(), count + " Needs work");
}

async function checkNarrowLayoutAndLabels(page) {
    const previous = page.viewportSize();
    await page.setViewportSize({width: 390, height: 844});
    const overflow = await page.evaluate(() =>
        Math.max(document.documentElement.scrollWidth, document.body.scrollWidth) >
        document.documentElement.clientWidth + 1);
    assert.equal(overflow, false, "workbench overflows a narrow viewport");
    await captureUI(page, "03-level1-narrow-390");
    for (const field of await page.locator('form[action="/decide"] select, form[action="/decide"] input:not([type="hidden"]), form[action="/decide"] textarea, form[action="/evidence"] input[type="file"]').all()) {
        assert.ok(await field.evaluate(element => Array.from(element.labels || [])
            .some(label => label.textContent.trim().length > 0)), "a review or evidence field lacks an accessible label");
    }
    const save = page.getByRole("button", {name: "Save review", exact: true}).first();
    await save.focus();
    assert.ok(await save.evaluate(element => element === document.activeElement),
        "save action is not keyboard-focusable");
    if (previous) await page.setViewportSize(previous);
}

const root = await mkdtemp(join(tmpdir(), "opencmmc-chromium-"));
const processes = [];
let browser;
let proxy;
try {
    const port = 18765;
    const first = await startWorkbench(port, join(root, "level1"));
    processes.push(first.app);
    browser = await chromium.launch({
        headless: true,
        ...(process.env.CHROMIUM_EXECUTABLE_PATH ? {executablePath: process.env.CHROMIUM_EXECUTABLE_PATH} : {})
    });
    const context = await browser.newContext({acceptDownloads: true, viewport: desktopViewport});
    const page = await context.newPage();
    await page.goto(first.privateUrl, {waitUntil: "domcontentloaded"});
    await page.getByRole("heading", {name: "Start an assessment"}).waitFor();
    assert.ok(!page.url().includes("access="), "private access code was retained in the browser URL");
    await captureUI(page, "01-start-assessment");

    // The previous default silently led a first-time user into an empty
    // Level 2 workspace. Require a deliberate, accessible level choice.
    const createForm = page.locator('form[action="/create"]');
    assert.equal(await createForm.locator('input[name="level"]:checked').count(), 0,
        "a new assessment must not silently preselect a level");
    await createForm.getByRole("textbox", {name: "What are you reviewing?"}).fill("Synthetic choice validation");
    assert.equal(await createForm.evaluate(form => form.checkValidity()), false,
        "the form accepted a missing level choice");
    await createForm.getByRole("button", {name: "Start assessment"}).click();
    await page.getByRole("heading", {name: "Start an assessment"}).waitFor();
    const prematureExport = await context.request.get("http://127.0.0.1:" + port + "/export", {
        failOnStatusCode: false
    });
    assert.equal(prematureExport.status(), 400, "a missing level choice created an assessment");

    await createAssessment(page, "1", "Synthetic Chromium Level 1");
    await page.getByText("Level 1 · 15 requirements", {exact: true}).waitFor();
    assert.equal(await page.locator('#optional-services').getAttribute("open"), null,
        "optional services must be collapsed by default");
    await page.locator('#data-details').waitFor();
    await captureUI(page, "02-level1-desktop");
    await checkNarrowLayoutAndLabels(page);
    await recordGap(page);
    await expectNeedsWork(page, 1);
    const evidenceForm = page.locator('form[action="/evidence"]').first();
    await evidenceForm.locator('input[name="file"]').setInputFiles({
        name: "synthetic-proof.txt",
        mimeType: "text/plain",
        buffer: Buffer.from("synthetic browser regression evidence only\n")
    });
    await evidenceForm.getByRole("button", {name: "Attach file", exact: true}).click();
    await page.getByText("1 file attached", {exact: true}).waitFor();
    await captureUI(page, "04-level1-review-and-file");
    const report = await exportJSON(page);
    assert.equal(report.level, 1);
    assert.equal(report.summary.total, 15);
    assert.equal(report.summary.gaps, 1);
    assert.equal(report.summary.unassessed, 14);
    assert.equal(report.official_submission, "NOT_PERFORMED");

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
    await expectNeedsWork(page, 1);

    proxy = await listenProxy(port);
    const forwarded = await browser.newContext({acceptDownloads: true, viewport: desktopViewport});
    const forwardedPage = await forwarded.newPage();
    await forwardedPage.goto(first.privateUrl.replace("127.0.0.1", "[::1]"), {
        waitUntil: "domcontentloaded"
    });
    await forwardedPage.locator('#requirement-title').waitFor();
    await forwardedPage.locator(".control").nth(1).click();
    await recordGap(forwardedPage);
    await expectNeedsWork(forwardedPage, 2);
    const forwardedReport = await exportJSON(forwardedPage);
    assert.equal(forwardedReport.summary.gaps, 2);

    const second = await startWorkbench(port + 1, join(root, "level2"));
    processes.push(second.app);
    const level2 = await browser.newContext({acceptDownloads: true, viewport: desktopViewport});
    const level2Page = await level2.newPage();
    await level2Page.goto(second.privateUrl, {waitUntil: "domcontentloaded"});
    await createAssessment(level2Page, "2", "Synthetic Chromium Level 2");
    await level2Page.getByRole("heading", {name: "Add the Level 2 checklist", exact: true}).waitFor();
    assert.equal(await level2Page.locator('form[action="/decide"]').count(), 0,
        "empty Level 2 objectives must not offer a review that cannot be saved");
    assert.equal(await level2Page.locator('.pending-checklist li').count(), 110,
        "the setup view must retain the requirement references");
    assert.equal(await level2Page.locator('.control').count(), 0,
        "requirements without a checklist must not link to an unavailable review");
    await captureUI(level2Page, "05-level2-setup");
    const level2Report = await exportJSON(level2Page);
    assert.equal(level2Report.summary.total_controls, 110);
    assert.equal(level2Report.summary.missing_objective_lists, 110);
    assert.equal(level2Report.summary.review_ready, 0);
    assert.equal(level2Report.summary.unresolved, 110);
    assert.equal(level2Report.government_submission, "NOT_PERFORMED");
    console.log("PASS: explicit level selection, narrow layout, local sessions, cross-site rejection, Level 1 review/evidence/export, forwarded IPv6 origin and honest Level 2 checklist setup");
} finally {
    if (browser) await browser.close();
    if (proxy) await new Promise(resolve => proxy.close(resolve));
    for (const app of processes) app.kill("SIGTERM");
    await rm(root, {recursive: true, force: true});
}

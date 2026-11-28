// Optional integration check: PLAYWRIGHT_MODULE points to an installed Playwright package.
// Uses a new temporary home, loopback-only networking, and a private headless browser.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const root = path.resolve(__dirname, '..');
const exe = path.join(root, process.env.STARLIT_BINARY || 'starlit-sync.exe');
const home = fs.mkdtempSync(path.join(os.tmpdir(), 'starlit-sync-ui-'));
const outDir = path.join(root, 'qa-artifacts');
fs.mkdirSync(outDir, { recursive: true });
const result = { checks: [], errors: [] };
const generated = spawnSync(exe, ['generate', '--home', home, '--no-port-probing'], { encoding: 'utf8', windowsHide: true });
if (generated.status !== 0) throw new Error('Test profile generation failed: ' + generated.stderr);
const cfgPath = path.join(home, 'config.xml');
let xml = fs.readFileSync(cfgPath, 'utf8');
const apiKey = xml.match(/<apikey>([^<]+)<\/apikey>/)[1];
for (const tag of ['globalAnnounceEnabled', 'localAnnounceEnabled', 'relaysEnabled', 'natEnabled', 'startBrowser', 'crashReportingEnabled']) {
    xml = xml.replace(new RegExp('<' + tag + '>.*?</' + tag + '>', 'g'), '<' + tag + '>false</' + tag + '>');
}
xml = xml.replace(/<listenAddress>.*?<\/listenAddress>/g, '<listenAddress>tcp://127.0.0.1:0</listenAddress>')
    .replace(/<urAccepted>.*?<\/urAccepted>/, '<urAccepted>-1</urAccepted>')
    .replace(/<unackedNotificationID>.*?<\/unackedNotificationID>/g, '');
fs.writeFileSync(cfgPath, xml);
const port = 18385;
const base = 'http://127.0.0.1:' + port;
const args = ['serve', '--home', home, '--no-browser', '--no-restart', '--no-upgrade', '--gui-address', base];
if (process.env.STARLIT_LIVE_GUI) args.push('--debug-gui-assets-dir', path.join(root, 'gui'));
const child = spawn(exe, args, { windowsHide: true, stdio: ['ignore', 'pipe', 'pipe'] });
const log = fs.createWriteStream(path.join(outDir, 'engine.log'));
child.stdout.pipe(log); child.stderr.pipe(log);
const api = async (endpoint, method = 'GET', data) => {
    const response = await fetch(base + '/rest/' + endpoint, { method, headers: { 'X-API-Key': apiKey, 'Content-Type': 'application/json' }, body: data === undefined ? undefined : JSON.stringify(data) });
    if (!response.ok) throw new Error(endpoint + ': ' + response.status + ' ' + await response.text());
    return response.status === 204 ? null : response.json().catch(() => null);
};
const check = async (name, run) => {
    try { await run(); result.checks.push({ name, passed: true }); }
    catch (error) { result.checks.push({ name, passed: false, error: error.message }); }
};
const delay = ms => new Promise(resolve => setTimeout(resolve, ms));
let browser;
(async () => {
    try {
        for (let n = 0; n < 100; n++) {
            try { await api('system/ping'); break; } catch { if (n === 99) throw new Error('Test server unavailable'); await delay(200); }
        }
        const initial = await api('config');
        assert.equal(initial.gui.theme, 'starlit');
        assert.equal(initial.folders.length, 0);
        const configBefore = JSON.stringify(initial);
        browser = await chromium.launch({ headless: true, executablePath: process.env.CHROME_PATH || 'C:/Program Files/Google/Chrome/Application/chrome.exe' });
        const context = await browser.newContext({ locale: 'tr-TR', viewport: { width: 1440, height: 1000 }, reducedMotion: 'reduce' });
        await context.addInitScript(() => localStorage.setItem('SYN_LANG', 'tr'));
        const page = await context.newPage();
        page.setDefaultTimeout(10000);
        page.on('pageerror', e => result.errors.push(e.message));
        page.on('console', m => { if (m.type() === 'error' && !m.text().startsWith('Failed to load resource:')) result.errors.push(m.text().split('\n')[0]); });
        await page.goto(base);
        await page.locator('.starlit-toolbar').waitFor();
        await page.locator('starlit-bandwidth button').first().waitFor({ state: 'attached' });
        await check('startup has no JavaScript errors', async () => { assert.deepEqual([...new Set(result.errors)], []); });
        await check('Starlit theme and live status favicon load', async () => {
            assert.match(await page.title(), /Starlit Sync/);
            assert.equal(await page.evaluate(() => getComputedStyle(document.body).backgroundColor), 'rgb(9, 9, 11)');
            assert.equal(await page.locator('html').getAttribute('lang'), 'tr');
            const href = await page.locator('link[rel="shortcut icon"]').getAttribute('href');
            assert.match(href, /starlit-(default|notify|pause|sync)\.svg/);
            assert.equal((await page.request.get(base + '/' + href)).status(), 200);
        });
        const openSettings = async () => { await page.locator('.starlit-toolbar [ng-click="showSettings()"]').click(); await page.locator('#settings-starlit.active').waitFor({ state: 'visible' }); };
        const save = page.locator('#settings [ng-click="saveSettings()"]');
        const balanced = page.locator('#settings [ng-click="apply(\'balanced\')"]');
        const closeSettings = async () => {
            await page.locator('#settings .modal-footer [data-dismiss="modal"]').click();
            const discard = page.locator('#discard-changes-confirmation [ng-click="discardChangedSettings()"]');
            await discard.waitFor({ state: 'visible' }); await discard.click();
            await page.locator('#settings').waitFor({ state: 'hidden' });
        };
        await openSettings();
        await check('preset edits only the working copy and Cancel discards it', async () => {
            await balanced.click();
            assert.equal(await page.locator('#StarlitRecv').inputValue(), '2048');
            assert.equal(await page.locator('#StarlitSend').inputValue(), '512');
            assert.equal(JSON.stringify(await api('config')), configBefore);
            await closeSettings();
            assert.equal(JSON.stringify(await api('config')), configBefore);
        });
        await openSettings();
        await check('hidden legacy address validation does not block easy settings', async () => {
            await page.evaluate(() => { const s = angular.element(document.querySelector('#settings form')).scope(); s.$apply(() => { s.tmpGUI.address = '127.0.0.1:443'; }); });
            await balanced.click();
            assert.equal(await save.isEnabled(), true);
            await page.evaluate(() => { const s = angular.element(document.querySelector('#settings form')).scope(); s.$apply(() => { s.tmpGUI.address = s.config.gui.address; }); });
        });
        await check('fractions and negative limits block Save; whole custom limits are accepted', async () => {
            await page.locator('#StarlitRecv').fill('1.5');
            assert.equal(await save.isDisabled(), true);
            await page.locator('#StarlitRecv').fill('-1');
            assert.equal(await save.isDisabled(), true);
            await page.locator('#StarlitRecv').fill('123');
            assert.equal(await save.isEnabled(), true);
            assert.equal(await page.locator('starlit-bandwidth [aria-pressed="true"]').count(), 0);
        });
        await balanced.click();
        await check('Save persists preset without changing discovery, auth or LAN settings', async () => {
            await save.click(); await page.locator('#settings').waitFor({ state: 'hidden' });
            const saved = await api('config');
            assert.equal(saved.options.maxRecvKbps, 2048); assert.equal(saved.options.maxSendKbps, 512);
            assert.equal(saved.options.globalAnnounceEnabled, initial.options.globalAnnounceEnabled);
            assert.equal(saved.options.localAnnounceEnabled, initial.options.localAnnounceEnabled);
            assert.equal(saved.options.limitBandwidthInLan, initial.options.limitBandwidthInLan);
            assert.equal(saved.gui.apiKey, initial.gui.apiKey);
        });
        await openSettings();
        await page.screenshot({ path: path.join(outDir, 'settings.png'), fullPage: true });
        await page.locator('#settings .modal-footer [data-dismiss="modal"]').click();
        await page.locator('#settings').waitFor({ state: 'hidden' });
        await check('folder quick direction and versioning persist through native save', async () => {
            await page.locator('.starlit-toolbar [ng-click="addFolder()"]').click();
            await page.locator('#editFolder').waitFor({ state: 'visible' });
            await page.locator('#folderLabel').fill('Test projesi');
            await page.locator('#folderPath').fill(path.join(home, 'shared'));
            await page.locator('starlit-folder-mode input[value="receiveonly"]').check();
            await page.locator('#starlitVersioning').selectOption('simple');
            await page.screenshot({ path: path.join(outDir, 'folder.png'), fullPage: true });
            await page.locator('#editFolder [ng-click="saveFolder()"]:visible').click();
            await page.locator('#editFolder').waitFor({ state: 'hidden' });
            const saved = await api('config');
            assert.equal(saved.folders.length, 1); assert.equal(saved.folders[0].type, 'receiveonly');
            assert.equal(saved.folders[0].versioning.type, 'simple');
            assert.equal(saved.folders[0].versioning.params.keep, '5');
            assert.equal(saved.folders[0].devices.length, 1);
        });
        await check('encrypted existing folder cannot be switched by quick controls', async () => {
            const cfg = await api('config');
            const enc = await api('config/defaults/folder');
            enc.id = 'encrypted-qa'; enc.label = 'Şifreli test'; enc.path = path.join(home, 'encrypted');
            enc.type = 'receiveencrypted'; enc.fsWatcherEnabled = false; enc.ignorePerms = true;
            cfg.folders.push(enc); await api('config', 'PUT', cfg);
            await page.reload(); await page.locator('.starlit-toolbar').waitFor();
            await page.waitForFunction(() => { const s = angular.element(document.documentElement).scope(); return s.folders && s.folders['encrypted-qa']; });
            await page.evaluate(() => { const s = angular.element(document.documentElement).scope(); s.$apply(() => s.editFolderExisting(s.folders['encrypted-qa'])); });
            await page.locator('#editFolder').waitFor({ state: 'visible' });
            assert.equal(await page.locator('starlit-folder-mode input').count(), 0);
            assert.equal(await page.locator('#folder-advanced select[ng-model="currentFolder.type"]').isDisabled(), true);
            await page.evaluate(() => $('#editFolder').modal('hide'));
            await page.locator('#editFolder').waitFor({ state: 'hidden' });
        });
        await check('overview follows the existing transfer-unit preference', async () => {
            const toggle = page.locator('.starlit-local-section button[data-target="#device-this"]');
            await toggle.click();
            const units = page.locator('#device-this [ng-click="toggleUnits()"]').first();
            await units.click();
            assert.match(await page.locator('.starlit-transfer-strip').innerText(), /bps/);
            await units.click();
            assert.match(await page.locator('.starlit-transfer-strip').innerText(), /B\/s/);
            await toggle.click();
            await page.locator('#device-this').waitFor({ state: 'hidden' });
        });
        await check('desktop folder and device sections share a row in the correct order', async () => {
            const positions = await page.evaluate(() => {
                const folder = document.querySelector('.starlit-folders').getBoundingClientRect();
                const device = document.querySelector('.starlit-devices').getBoundingClientRect();
                return { folderTop: folder.top, deviceTop: device.top, folderLeft: folder.left, deviceLeft: device.left };
            });
            assert.ok(Math.abs(positions.folderTop - positions.deviceTop) < 2);
            assert.ok(positions.folderLeft < positions.deviceLeft);
        });
        await page.screenshot({ path: path.join(outDir, 'dashboard.png'), fullPage: true });
        await check('mobile dashboard and quick settings have no horizontal overflow', async () => {
            await page.setViewportSize({ width: 390, height: 844 });
            assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
            await openSettings();
            assert.equal(await page.evaluate(() => document.querySelector('#settings .modal-dialog').getBoundingClientRect().right <= innerWidth), true);
            await page.locator('#settings [ng-click="saveSettings()"]').scrollIntoViewIfNeeded();
            assert.equal(await page.locator('#settings [ng-click="saveSettings()"]').isVisible(), true);
            await page.screenshot({ path: path.join(outDir, 'mobile.png'), fullPage: false });
        });
        result.errors = [...new Set(result.errors)];
    } finally {
        if (browser) await browser.close();
        try { await api('system/shutdown', 'POST'); } catch {}
        await Promise.race([new Promise(r => child.once('exit', r)), delay(3000)]);
        if (child.exitCode === null) child.kill();
        result.errors = [...new Set(result.errors)];
        result.passed = result.checks.every(c => c.passed) && !result.errors.length;
        fs.writeFileSync(path.join(outDir, 'ui-report.json'), JSON.stringify(result, null, 2));
        console.log(JSON.stringify(result, null, 2));
        if (!result.passed) process.exitCode = 1;
    }
})().catch(error => { console.error(error.message); process.exitCode = 1; });

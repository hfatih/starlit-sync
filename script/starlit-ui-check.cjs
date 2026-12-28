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
const bounded = async (promise, message, ms=10000) => {
    let timer;
    try { return await Promise.race([promise,new Promise((_,reject)=>{timer=setTimeout(()=>reject(new Error(message)),ms);})]); }
    finally { clearTimeout(timer); }
};
let debugPage;
const check = async (name, run) => {
    try { await run(); result.checks.push({ name, passed: true }); console.log('PASS '+name); }
    catch (error) {
        if(debugPage){
            const diagnostic=await debugPage.evaluate(()=>({active:[...document.querySelectorAll('#editFolder .tab-pane.active')].map(x=>x.id),modal:document.querySelector('#editFolder')?.className,shown:$('#editFolder').data('bs.modal')?.isShown,files:[...document.querySelectorAll('starlit-files')].map(x=>({display:getComputedStyle(x).display,parent:getComputedStyle(x.parentElement).display,entries:angular.element(x).isolateScope()?.entries,source:angular.element(x).isolateScope()?.source}))})).catch(()=>null);
            console.log('DIAGNOSTIC',JSON.stringify(diagnostic));
            await debugPage.screenshot({path:path.join(outDir,'failure-'+result.checks.length+'.png'),fullPage:false}).catch(()=>{});
        }
        result.checks.push({ name, passed: false, error: error.message }); console.log('FAIL '+name+': '+error.message.split('\n')[0]); }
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
        await context.addInitScript(() => { try { localStorage.setItem('SYN_LANG', 'tr'); } catch {} });
        const page = await context.newPage(); debugPage=page;
        page.setDefaultTimeout(10000);
        page.on('pageerror', e => result.errors.push(e.message));
        page.on('console', m => { if (m.type() === 'error' && !m.text().startsWith('Failed to load resource:')) result.errors.push(m.text().split('\n')[0]); });
        await page.goto(base);
        await page.locator('.starlit-toolbar').waitFor();
        await page.locator('starlit-bandwidth button').first().waitFor({ state: 'attached' });
        await check('startup has no JavaScript errors', async () => { assert.deepEqual([...new Set(result.errors)], []); });
        await check('local Git reviews, approval, selective publish, persistence and revert', async () => {
            const originalCfg = 'sv_hostname "Canlı"\r\nsv_maxclients 32\r\nport 3010\r\nset locale tr\r\nset debug 0\r\n';
            const testCfg = 'sv_hostname "Test"\r\nsv_maxclients 128\r\nport 3020\r\nset locale en\r\nset debug 1\r\n';
            const proposedCfg = originalCfg.replace('3010', '3020');
            const folders = [];
            for (const id of ['test-folder', 'release-folder']) {
                const f = await api('config/defaults/folder');
                f.id = id;
                f.label = id === 'test-folder' ? 'Test' : 'Canlı';
                f.path = path.join(home, id);
                f.type = id === 'test-folder' ? 'sendreceive' : 'sendonly';
                fs.mkdirSync(f.path);
                fs.writeFileSync(path.join(f.path, 'server.cfg'), id === 'test-folder' ? testCfg : originalCfg);
                folders.push(f);
            }
            fs.writeFileSync(path.join(folders[0].path, 'bekle.lua'), 'local test = true');
            const url = 'starlit/review', pair = {test: folders[0].id, live: folders[1].id};
            const out = name => path.join(folders[1].path, name);
            const modal = page.locator('#localReview');
            const button = action => modal.locator('[ng-click="git.act(\'' + action + '\')"]');
            const open = async () => {
                await page.reload();
                await page.locator('[data-target="#localReview"]').click();
                await modal.waitFor({state:'visible'});
                await modal.locator('#review-test').selectOption({label:'Test'});
                await modal.locator('#review-live').selectOption({label:'Canlı'});
                await modal.locator('fieldset:not([disabled])').waitFor();
            };
            const publish = async () => {
                await button('approve').waitFor();
                await button('approve').click();
                assert.equal(await button('publish').isDisabled(), true);
                await modal.locator('#review-confirm').fill(pair.live);
                await button('publish').click();
                await button('rollback').waitFor();
            };
            try {
                await api('config','PUT', {...initial, folders});
                for (const f of folders) await api('db/scan?folder=' + f.id, 'POST');
                const anonymous = await fetch(base + '/rest/' + url, {
                    method: 'POST', headers: {'Content-Type':'application/json'},
                    body: JSON.stringify({...pair,action:'compare'})
                });
                assert.ok([401,403].includes(anonymous.status), 'review endpoint requires authorization');
                const link = path.join(folders[0].path, 'directory-link');
                const outside = path.join(home, 'not-shared');
                fs.mkdirSync(outside);
                fs.symlinkSync(outside, link, process.platform === 'win32' ? 'junction' : 'dir');
                try {
                    await assert.rejects(api(url, 'POST', {...pair, action:'compare', prefix:'directory-link'}), /409/);
                } finally {
                    fs.unlinkSync(link);
                }
                await open();
                await modal.locator('.review-tabs button').nth(2).click();
                await modal.locator('#review-title').fill('Port kontrolü');
                await modal.locator('.review-form [type=submit]').click();
                await modal.locator('[ng-model="git.comment"]').fill('Test tamam');
                await button('comment').click();
                await modal.locator('.review-history').getByText('Test tamam').waitFor();
                await modal.locator('.review-tabs button').first().click();
                await modal.locator('form.review-line [type=submit]').click();
                const file = modal.locator('.review-file').filter({hasText:'server.cfg'});
                await file.locator('.review-path').click();
                await modal.locator('.line-option').first().waitFor();
                const lines = modal.locator('.line-option input');
                assert.equal(await lines.count(), 5);
                await file.locator('input').check();
                assert.equal(await modal.locator('.line-option input:checked').count(), 5);
                await file.locator('input').uncheck();
                await lines.nth(2).check();
                assert.equal(await modal.locator('.line-option input:checked').count(), 1);
                await modal.locator('.review-file').filter({hasText:'bekle.lua'}).locator('.review-path').click();
                await modal.locator('.line-after').getByText('local test = true').waitFor();
                await file.locator('.review-path').click();
                await lines.nth(2).waitFor();
                assert.equal(await lines.nth(2).isChecked(),true);
                await page.screenshot({path:path.join(outDir,'local-git.png')});
                await page.setViewportSize({width:375,height:740});
                assert.ok(await modal.locator('.modal-body').evaluate(el => el.scrollWidth <= el.clientWidth + 1));
                await page.setViewportSize({width:1440,height:1000});
                await modal.locator('.line-preview').click();
                await modal.locator('pre .plus').waitFor();
                assert.match(await modal.locator('pre').textContent(), /-port 3010\s+\+port 3020/);
                assert.doesNotMatch(await modal.locator('pre').textContent(), /debug 1|128|"Test"/);
                await modal.locator('#review-title').fill('Port değişikliği');
                await modal.locator('.review-form select').selectOption({index:1});
                await modal.locator('.review-form [type=submit]').click();
                await button('approve').waitFor();
                assert.equal(fs.readFileSync(out('server.cfg'),'utf8'), originalCfg);
                await open();
                await modal.locator('.review-tabs button').nth(1).click();
                await modal.locator('.review-entry').first().click();
                await modal.locator('.review-path').click();
                await modal.locator('pre .plus').waitFor();
                assert.doesNotMatch(await modal.locator('pre').textContent(), /debug 1|128|"Test"/);
                await publish();
                assert.equal(fs.readFileSync(out('server.cfg'),'utf8'), proposedCfg);
                assert.equal(fs.readFileSync(path.join(folders[0].path,'server.cfg'),'utf8'),testCfg);
                assert.equal(fs.existsSync(out('bekle.lua')),false);
                await api('db/scan?folder=' + pair.live,'POST');
                await button('rollback').click();
                await publish();
                assert.equal(fs.readFileSync(out('server.cfg'),'utf8'), originalCfg);
                const state = await api(url,'POST',{...pair, action:'list'});
                assert.equal(state.items[1].issue,1);
                assert.equal(state.items[2].undo,2);
                await page.setViewportSize({width:375,height:740});
                assert.ok(await modal.locator('.modal-body').evaluate(el => el.scrollWidth <= el.clientWidth + 1));
                await page.screenshot({path:path.join(outDir,'local-git-mobile.png')});
            } finally {
                await page.setViewportSize({width:1440,height:1000});
                if (await modal.isVisible()) {
                    const problem=await modal.locator('[role=alert]').allTextContents();
                    if (problem.length) console.log('REVIEW',problem);
                    await page.screenshot({path:path.join(outDir,'review-last.png')});
                }
                await api('config','PUT',initial);
                await page.reload();
                await page.locator('.starlit-toolbar').waitFor();
            }
        });
        if (process.platform !== 'win32' || fs.existsSync('K:\\FivemYedek')) {
            await check('automatic local Git backups without a release or PR, file history and line restore', async () => {
                const test = await api('config/defaults/folder');
                test.id = 'test-history';
                test.label = 'Test';
                test.path = fs.mkdtempSync(path.join(os.tmpdir(), 'starlit-history-'));
                test.type = 'sendreceive';
                const cfg = path.join(test.path,'server.cfg');
                const original = 'sv_hostname "Test"\r\nsv_maxclients 32\r\nport 3010\r\nset locale tr\r\nset debug 0\r\n';
                const updated = 'sv_hostname "Test 2"\r\nsv_maxclients 128\r\nport 3020\r\nset locale en\r\nset debug 1\r\n';
                fs.writeFileSync(cfg,original);
                const endpoint = 'starlit/history';
                const history = () => api(endpoint,'POST',{test:test.id,action:'history'});
                const modal = page.locator('#localReview');
                const openHistory = async () => {
                    await page.reload();
                    await page.locator('[data-target="#localReview"]').click();
                    await modal.locator('#review-test').selectOption({label:'Test'});
                    await modal.locator('.history-tab').click();
                };
                try {
                    await api('config','PUT',{...initial,folders:[test]});
                    await api('db/scan?folder='+test.id,'POST');
                    await openHistory();
                    await modal.locator('.backup-enable').click();
                    await modal.locator('.backup-revision').first().waitFor();
                    const first=(await history()).revisions[0].commit;
                    // Leave the review screen before editing. Only the engine is monitoring.
                    await page.reload();
                    fs.writeFileSync(cfg,updated);
                    await api('db/scan?folder='+test.id,'POST');
                    for(let i=0;i<40 && (await history()).revisions.length<2;i++) await delay(250);
                    const board=await history();
                    assert.equal(board.revisions.length,2);
                    assert.equal(board.revisions[0].title,'Automatic backup');
                    assert.equal(board.revisions[1].commit,first);
                    await openHistory();
                    await modal.locator('.backup-revision').first().click();
                    await modal.locator('.file-history').click();
                    await modal.locator('.backup-revision').nth(1).click();
                    await modal.locator('.line-option input').nth(2).check();
                    await modal.locator('.line-preview').click();
                    await modal.locator('pre .plus').waitFor();
                    assert.match(await modal.locator('pre').textContent(),/-port 3020\s+\+port 3010/);
                    assert.doesNotMatch(await modal.locator('pre').textContent(),/\+set debug 0/);
                    assert.equal(await modal.locator('.backup-restore').isDisabled(),true);
                    await page.setViewportSize({width:1440,height:1600});
                    await modal.locator('.modal-body').evaluate(el=>el.scrollTop=0);
                    await page.screenshot({path:path.join(outDir,'git-backups.png')});
                    await page.setViewportSize({width:375,height:740});
                    assert.ok(await modal.locator('.modal-body').evaluate(el=>el.scrollWidth<=el.clientWidth+1));
                    await page.setViewportSize({width:1440,height:1000});
                    const restore = async () => {
                        await modal.locator('#restore-confirm').fill(test.id);
                        await modal.locator('.backup-restore').click();
                        await modal.locator('.alert-info').waitFor();
                    };
                    await restore();
                    assert.equal(fs.readFileSync(cfg,'utf8'),updated.replace('3020','3010'));
                    await modal.locator('.backup-panel .btn-default').click();
                    await modal.locator('.backup-revision').filter({hasText:first.slice(0,8)}).click();
                    await modal.locator('.review-path').click();
                    await modal.locator('.restore-whole').check();
                    await restore();
                    assert.equal(fs.readFileSync(cfg,'utf8'),original);
                    assert.equal(fs.existsSync(path.join(test.path,'.git')),false);
                    await modal.locator('.history-tab').click();
                    await modal.locator('.backup-disable').click();
                    await modal.locator('.backup-enable').waitFor();
                    assert.equal((await history()).enabled,false);
                } finally {
                    await page.setViewportSize({width:1440,height:1000});
                    await api('config','PUT',initial);
                    await page.reload();
                    await page.locator('.starlit-toolbar').waitFor();
                }
            });
        }
        if (process.env.STARLIT_REVIEW_ONLY) return;
        await check('Starlit theme and live status favicon load', async () => {
            assert.match(await page.title(), /Starlit Sync/);
            assert.equal(await page.evaluate(() => getComputedStyle(document.body).backgroundColor), 'rgb(16, 13, 19)');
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

        const browserConfig = await api('config');
        const sharedFolder = browserConfig.folders[0];
        const originalFolderType=sharedFolder.type;
        sharedFolder.type='sendreceive'; await api('config','PUT',browserConfig);
        fs.mkdirSync(path.join(sharedFolder.path, 'nested'), {recursive:true});
        fs.writeFileSync(path.join(sharedFolder.path, 'nested', 'özel [1].txt'), 'private test data');
        fs.writeFileSync(path.join(sharedFolder.path, 'keep.txt'), 'local test only');
        await api('db/scan?folder='+encodeURIComponent(sharedFolder.id), 'POST');
        const ignoresEndpoint = 'db/ignores?folder='+encodeURIComponent(sharedFolder.id);
        await api(ignoresEndpoint,'POST',{ignore:['!keep.txt','*.tmp']});
        const openFileEditor = async id => {
            await page.locator('#editFolder .modal-content').waitFor({state:'attached'});
            await page.waitForFunction(id=>{const scope=angular.element(document.documentElement).scope();return !!(scope.folders?.[id] && scope.folderEditor && !scope.currentFolder.id && !$('#editFolder').data('bs.modal')?.isShown);},id);
            await page.evaluate(id=>{
                const modal=$('#editFolder');modal.removeAttr('data-test-shown').off('.starlitTest').one('shown.bs.modal.starlitTest',()=>modal.attr('data-test-shown','yes'));
                const scope=angular.element(document.documentElement).scope();scope.$apply(()=>scope.editFolderExisting(scope.folders[id],'#folder-files'));
            },id);
            await page.waitForFunction(()=>$('#editFolder').attr('data-test-shown')==='yes');
        };
        const openFiles = async () => {
            await openFileEditor(sharedFolder.id);
            await page.locator('#folder-files.active .starlit-file-table').waitFor({state:'visible'});
            await page.waitForFunction(()=>!angular.element(document.documentElement).scope().ignores.disabled);
        };
        const fileRow = name => page.locator('starlit-files tbody tr').filter({has:page.locator('.starlit-file-name', {hasText:name})});
        const closeFiles = async () => {
            await page.evaluate(()=>{const modal=$('#editFolder');modal.removeAttr('data-test-hidden').one('hidden.bs.modal.starlitTest',()=>modal.attr('data-test-hidden','yes'));});
            await page.locator('#editFolder .modal-footer [data-dismiss="modal"]').click();
            await page.waitForFunction(()=>$('#editFolder').attr('data-test-hidden')==='yes' && !angular.element(document.documentElement).scope().currentFolder.id);
        };
        await check('local file API confines paths to configured folders and returns names only',async()=>{
            const data=await api('starlit/files?folder='+encodeURIComponent(sharedFolder.id));
            assert.ok(data.entries.some(e=>e.name==='nested' && e.type==='directory'));
            assert.ok(!JSON.stringify(data).includes('private test data'));
            const headers={'X-API-Key':apiKey};
            for(const prefix of ['../','/','nested/../../']) assert.equal((await fetch(base+'/rest/starlit/files?folder='+encodeURIComponent(sharedFolder.id)+'&prefix='+encodeURIComponent(prefix),{headers})).status,400);
            assert.equal((await fetch(base+'/rest/starlit/files?folder=nonexistent',{headers})).status,404);
        });
        await check('nested file selection is staged and Cancel preserves advanced rules',async()=>{
            const before=(await api(ignoresEndpoint)).ignore;
            await openFiles();
            await fileRow('nested').locator('button').click();
            await fileRow('özel [1].txt').waitFor();
            await fileRow('özel [1].txt').locator('input').check();
            assert.deepEqual((await api(ignoresEndpoint)).ignore,before);
            await closeFiles();
            assert.deepEqual((await api(ignoresEndpoint)).ignore,before);
        });
        if(process.env.STARLIT_FILES_ONLY && result.checks.some(c=>!c.passed))return;
        await check('shared file index uses the real shared-folder tree',async()=>{
            await openFiles();await page.locator('starlit-files [ng-click="choose(\'shared\')"]').click();
            await fileRow('nested').waitFor();await fileRow('nested').locator('button').click();await fileRow('özel [1].txt').waitFor();
            assert.ok(await page.locator('starlit-files').innerText());await closeFiles();
        });
        await check('older simple versioning settings keep defaults and save fractional MiB exactly', async () => {
            const url = 'config/folders/' + encodeURIComponent(sharedFolder.id);
            const original = await api(url);
            const legacy = structuredClone(original);
            legacy.versioning.params = { keep: '3' };
            try {
                await api(url, 'PUT', legacy);
                await page.waitForFunction(id => angular.element(document.documentElement).scope().folders[id]?.versioning.params.keep === '3', sharedFolder.id);
                await openFiles();
                await page.locator('#editFolder a[href="#folder-versioning"]').click();
                const size = page.locator('#trashcanMaxSize');
                const saveFolder = page.locator('#editFolder [ng-click="saveFolder()"]');
                assert.equal(await size.inputValue(), '0');
                assert.equal(await page.locator('#trashcanClean').inputValue(), '0');
                await size.fill('-1');
                assert.equal(await saveFolder.isDisabled(), true);
                await size.fill('1.25');
                assert.equal(await saveFolder.isEnabled(), true);
                await saveFolder.click();
                await page.locator('#editFolder').waitFor({ state: 'hidden' });
                const { versioning } = await api(url);
                assert.equal(versioning.params.maxSize, '1310720');
                assert.equal(versioning.params.keep, '3');
                assert.equal(versioning.params.cleanoutDays, '0');
            } finally {
                if (await page.locator('#editFolder').isVisible()) await closeFiles();
                await api(url, 'PUT', original);
                await page.waitForFunction(id => angular.element(document.documentElement).scope().folders[id]?.versioning.params.keep === '5', sharedFolder.id);
            }
        });
        await check('failed exclusion save keeps the selection and does not submit folder changes', async () => {
            const target = '**/rest/db/ignores?folder=' + encodeURIComponent(sharedFolder.id);
            let configWrites = 0;
            const countWrites = request => {
                if (request.method() === 'PUT' && new URL(request.url()).pathname.startsWith('/rest/config')) configWrites++;
            };
            await openFiles();
            await fileRow('keep.txt').locator('input').check();
            const saveFolder = page.locator('#editFolder [ng-click="saveFolder()"]');
            page.on('request', countWrites);
            await page.route(target, route => route.request().method() === 'POST'
                ? route.fulfill({ status: 500, body: 'Write failed' }) : route.continue());
            try {
                await saveFolder.click();
                await page.locator('#editFolder .starlit-save-error').waitFor({ timeout: 3000 });
                assert.equal(configWrites, 0);
                assert.equal(await fileRow('keep.txt').locator('input').isChecked(), true);
                assert.equal(await saveFolder.isEnabled(), true);
            } finally {
                page.off('request', countWrites);
                await page.unroute(target);
                if (await saveFolder.isVisible()) await closeFiles();
            }
            assert.deepEqual((await api(ignoresEndpoint)).ignore, ['!keep.txt', '*.tmp']);
        });
        await check('retry after a folder settings failure does not rewrite saved exclusions', async () => {
            const url = 'config/folders/' + encodeURIComponent(sharedFolder.id);
            const target = '**/rest/' + url;
            const original = await api(url);
            let ignoreWrites = 0;
            const countIgnores = request => {
                if (request.method() === 'POST' && new URL(request.url()).pathname.endsWith('/rest/db/ignores')) ignoreWrites++;
            };
            await openFiles();
            await fileRow('keep.txt').locator('input').check();
            await page.locator('#editFolder a[href="#folder-general"]').click();
            await page.locator('#folderLabel').fill('Retry test');
            const saveFolder = page.locator('#editFolder [ng-click="saveFolder()"]');
            page.on('request', countIgnores);
            await page.route(target, route => route.request().method() === 'PUT'
                ? route.fulfill({ status: 500, body: 'Write failed' }) : route.continue());
            try {
                await saveFolder.click();
                await page.locator('#editFolder .starlit-save-error').waitFor({ timeout: 3000 });
                assert.equal((await api(url)).label, original.label);
                assert.ok((await api(ignoresEndpoint)).ignore.includes('/keep.txt'));
                await page.unroute(target);
                await saveFolder.click();
                await page.locator('#editFolder').waitFor({ state: 'hidden' });
                const saved = await api(url);
                assert.equal(saved.label, 'Retry test');
                assert.deepEqual(saved.devices, original.devices);
                assert.equal(ignoreWrites, 1);
            } finally {
                page.off('request', countIgnores);
                await page.unroute(target);
                if (await saveFolder.isVisible()) await closeFiles();
                await api(ignoresEndpoint, 'POST', { ignore: ['!keep.txt', '*.tmp'] });
                await api(url, 'PUT', original);
            }
        });
        await check('Save persists literal exclusions and keeps existing advanced rules',async()=>{
            await openFiles();await fileRow('keep.txt').locator('input').check();
            await fileRow('nested').locator('button').click();await fileRow('özel [1].txt').locator('input').check();
            await page.screenshot({path:path.join(outDir,'files.png'),fullPage:false});
            await page.locator('#editFolder [ng-click="saveFolder()"]:visible').click();await page.locator('#editFolder').waitFor({state:'hidden'});
            const lines=(await api(ignoresEndpoint)).ignore;
            assert.ok(lines.includes('/keep.txt'));assert.ok(lines.some(line=>line.includes('özel') && line.includes('[1')));
            assert.deepEqual(lines.slice(-2),['!keep.txt','*.tmp']);
        });
        await check('parent exclusions cover children and selection remains usable on mobile',async()=>{
            await page.setViewportSize({width:375,height:812});await openFiles();await fileRow('nested').locator('input').check();
            await fileRow('nested').locator('button').click();await fileRow('özel [1].txt').locator('input').waitFor();
            // Both directly selected and unselected children inherit the parent until it is restored.
            fs.writeFileSync(path.join(sharedFolder.path,'nested','another.txt'),'test');
            await page.locator('starlit-files .starlit-file-refresh').click();
            assert.equal(await fileRow('özel [1].txt').locator('input').isDisabled(),true);
            assert.equal(await fileRow('another.txt').locator('input').isChecked(),true);assert.equal(await fileRow('another.txt').locator('input').isDisabled(),true);
            assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
            await page.screenshot({path:path.join(outDir,'files-mobile.png'),fullPage:false});
            await closeFiles();await page.setViewportSize({width:1440,height:1000});
        });
        await check('removing selected exclusions restores original ordered rules',async()=>{
            await openFiles();await fileRow('keep.txt').locator('input').uncheck();await fileRow('nested').locator('button').click();await fileRow('özel [1].txt').locator('input').uncheck();
            await page.locator('#editFolder [ng-click="saveFolder()"]:visible').click();await page.locator('#editFolder').waitFor({state:'hidden'});
            assert.deepEqual((await api(ignoresEndpoint)).ignore,['!keep.txt','*.tmp']);
        });

        await check('late ignore successes and failures cannot overwrite a different folder editor',async()=>{
            const config=await api('config'),other=await api('config/defaults/folder');
            other.id='file-editor-qa';other.label='Other folder';other.path=path.join(home,'other-files');
            fs.mkdirSync(other.path,{recursive:true});fs.writeFileSync(path.join(other.path,'other.txt'),'other');
            config.folders.push(other);await api('config','PUT',config);
            await api('db/ignores?folder='+other.id,'POST',{ignore:['other-rule']});
            try {
                await page.reload();await page.locator('.starlit-toolbar').waitFor();
                for(const status of [200,500]){
                    let release,entered,completed,routeStarted=false;
                    const gate=new Promise(r=>release=r),started=new Promise(r=>entered=r),done=new Promise(r=>completed=r);
                    const target=url=>url.pathname.endsWith('/rest/db/ignores') && url.searchParams.get('folder')===sharedFolder.id;
                    await page.route(target,async route=>{
                        routeStarted=true;entered();
                        try {
                            const response=await route.fetch({timeout:5000});await gate;
                            await route.fulfill(status===200?{response}:{status:500,body:'delayed test error'});
                        } finally { completed(); }
                    });
                    try {
                        await openFileEditor(sharedFolder.id);
                        await bounded(started,'Ignore request was not intercepted');await closeFiles();
                        await openFileEditor(other.id);
                        await page.waitForFunction(()=>angular.element(document.documentElement).scope().ignores.text==='other-rule');
                        release();await bounded(done,'Delayed ignore response was not released');
                        await page.waitForFunction(id=>!angular.element(document.documentElement).injector().get('$http').pendingRequests.some(request=>{const url=new URL(request.url,document.baseURI);return url.pathname.endsWith('/db/ignores') && url.searchParams.get('folder')===id;}),sharedFolder.id);
                        await bounded(page.evaluate(()=>new Promise(resolve=>{const scope=angular.element(document.documentElement).scope();scope.$evalAsync(()=>scope.$$postDigest(()=>resolve()));})),'Angular digest did not finish');
                        assert.equal(await page.evaluate(()=>angular.element(document.documentElement).scope().ignores.text),'other-rule');
                        await closeFiles();
                    } finally { release();if(routeStarted)await bounded(done,'Ignore route cleanup failed');await page.unroute(target); }
                }
            } finally {
                const cleaned=await api('config');cleaned.folders=cleaned.folders.filter(f=>f.id!==other.id);await api('config','PUT',cleaned);
                await page.reload();await page.locator('.starlit-toolbar').waitFor();
            }
        });
        await check('a new folder stays paused until its ignore rules are saved successfully', async () => {
            const folderPath = path.join(home, 'pending-ignores');
            const saveFolder = page.locator('#editFolder [ng-click="saveFolder()"]');
            const editor = page.locator('#editFolder textarea[name="ignoresText"]');
            await page.locator('.starlit-toolbar [ng-click="addFolder()"]').click();
            await page.locator('#folderLabel').fill('Pending rules');
            await page.locator('#folderPath').fill(folderPath);
            await page.locator('#editFolder a[href="#folder-ignores"]').click();
            await page.locator('#editFolder [ng-model="currentFolder._addIgnores"]').check();
            await saveFolder.click();
            await editor.fill('!');
            const pending = (await api('config')).folders.find(f => f.label === 'Pending rules');
            const url = 'config/folders/' + encodeURIComponent(pending.id);
            assert.equal(pending.paused, true);
            try {
                await saveFolder.click();
                await page.locator('#editFolder .starlit-save-error').waitFor({ timeout: 3000 });
                assert.equal((await api(url)).paused, true);
                assert.equal(await editor.inputValue(), '!');
                assert.equal(fs.existsSync(path.join(folderPath, '.stignore')), false);
                await editor.fill('/secrets.cfg');
                await saveFolder.click();
                await page.locator('#editFolder').waitFor({ state: 'hidden' });
                assert.equal((await api(url)).paused, false);
                assert.deepEqual((await api('db/ignores?folder=' + encodeURIComponent(pending.id))).ignore, ['/secrets.cfg']);
            } finally {
                if (await saveFolder.isVisible()) await closeFiles();
                await api(url, 'DELETE');
            }
        });
        await check('file browser works behind a reverse proxy mounted at a subpath',async()=>{
            const http=require('node:http'),target=new URL(base);
            const server=http.createServer((request,response)=>{
                if(!request.url.startsWith('/mounted/')){response.writeHead(404);response.end('Use mounted path');return;}
                const upstream=http.request({hostname:target.hostname,port:target.port,path:request.url.slice('/mounted'.length),method:request.method,headers:{...request.headers,host:target.host}},remote=>{response.writeHead(remote.statusCode,remote.headers);remote.pipe(response);});
                upstream.on('error',()=>{if(!response.headersSent)response.writeHead(502);response.end();});
                response.on('close',()=>upstream.destroy());request.pipe(upstream);
            });
            await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));
            const proxyBase='http://127.0.0.1:'+server.address().port;
            const proxyContext=await browser.newContext({viewport:{width:1280,height:900},reducedMotion:'reduce'});
            try{
                const proxy=await proxyContext.newPage();
                await proxy.goto(proxyBase+'/mounted/');await proxy.locator('.starlit-toolbar').waitFor();
                await proxy.locator('#editFolder .modal-content').waitFor({state:'attached'});
                await proxy.waitForFunction(id=>{const scope=angular.element(document.documentElement).scope();return !!(scope.folders?.[id] && scope.folderEditor);},sharedFolder.id);
                await proxy.evaluate(id=>{const scope=angular.element(document.documentElement).scope();scope.$apply(()=>scope.editFolderExisting(scope.folders[id],'#folder-files'));},sharedFolder.id);
                await proxy.locator('starlit-files .starlit-file-name').filter({hasText:'nested'}).waitFor();
                await proxy.locator('starlit-files [ng-click="choose(\'shared\')"]').click();
                await proxy.locator('starlit-files .starlit-file-name').filter({hasText:'nested'}).waitFor();
            }finally{await proxyContext.close();server.closeAllConnections();await new Promise(resolve=>server.close(resolve));}
        });
        const restoredConfig=await api('config');restoredConfig.folders.find(folder=>folder.id===sharedFolder.id).type=originalFolderType;await api('config','PUT',restoredConfig);
        if(process.env.STARLIT_FILES_ONLY)return;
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
            // Wait for the Bootstrap backdrop and folder editor to finish closing
            // before the next check clicks the dashboard behind the dialog.
            await closeFiles();
        });
        await check('overview follows the existing transfer-unit preference', async () => {
            const toggle = page.locator('.starlit-local-section button[data-target="#device-this"]');
            await page.waitForFunction(() => !!angular.element(document.documentElement).scope().thisDevice());
            await toggle.click();
            await page.locator('#device-this.collapse.in').waitFor();
            // Configuration refreshes replace the object for the same device.
            await page.evaluate(() => {
                const s = angular.element(document.documentElement).scope();
                s.$apply(() => { s.devices[s.myID] = angular.copy(s.devices[s.myID]); });
            });
            assert.ok(await page.locator('#device-this.collapse.in').isVisible(), 'local panel closed after refreshing the same device');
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

        await page.locator('#settings .modal-footer [data-dismiss="modal"]').click();
        await page.locator('#settings').waitFor({ state: 'hidden' });
        await page.reload(); await page.locator('.starlit-toolbar').waitFor();
        await page.setViewportSize({ width: 1440, height: 900 });
        await check('desktop navigation has labeled core actions', async () => {
            await page.locator('.starlit-sidebar').waitFor({state:'visible'});
            assert.equal(await page.locator('.starlit-sidebar').isVisible(), true);
            for (const action of ['showSettings()', 'addFolder()', 'addDevice()', 'logging.show()']) {
                assert.equal(await page.locator('.starlit-sidebar [ng-click="' + action + '"]').isVisible(), true);
            }
        });
        const openSurface = async mode => {
            await page.evaluate(mode => {
                const s = angular.element(document.documentElement).scope();
                s.$apply(() => {
                    const folder = s.folderList().find(f => f.type !== 'receiveencrypted');
                    switch(mode) {
                        case 'settings': s.showSettings(); break;
                        case 'editFolder': s.editFolderExisting(folder); break;
                        case 'editDevice': s.addDevice(); break;
                        case 'idqr': s.showDeviceIdentification(s.thisDevice()); break;
                        case 'about': s.about.show(); break;
                        case 'advanced': s.advanced(); break;
                        case 'logViewer': s.logging.show(); break;
                        case 'globalChanges': s.globalChanges(); break;
                        case 'restoreVersions': s.restoreVersions.show(folder.id); break;
                        case 'needed': s.showNeed(folder.id); break;
                        case 'failed': s.showFailed(folder.id); break;
                        case 'localChanged': s.showLocalChanged(folder.id, folder.type); break;
                        case 'connectivity-status': s.showListenerStatus(); break;
                        case 'share-device-id-dialog': s.currentDevice = s.thisDevice(); s.shareDeviceIdDialog('email'); break;
                        case 'remove-folder-confirmation': s.currentFolder = folder; $('#remove-folder-confirmation').modal('show'); break;
                        case 'remove-device-confirmation': s.currentDevice = s.thisDevice(); $('#remove-device-confirmation').modal('show'); break;
                        case 'restore-versions-confirmation': $('#restore-versions-confirmation').modal('show'); break;
                        case 'remoteNeed':
                            s.remoteNeedDevice = s.thisDevice(); s.remoteNeedFolders = [folder.id];
                            s.remoteNeed = {}; s.remoteNeed[folder.id] = { files: [{name:'long-path/'+'a'.repeat(90)+'.txt',size:1024,modified:'2026-11-28T00:00:00Z'}],perpage:10,page:1 };
                            $('#remoteNeed').modal('show'); break;

                        case 'urPreview': s.reportDataPreview = { example: 'local visual fixture' }; $('#urPreview').modal('show'); break;
                    }
                });
            }, mode);
            const modal = page.locator('#' + mode);
            await modal.waitFor({ state: 'visible' });
            return modal;
        };
        const closeSurface = async modal => {
            const close = modal.locator('.modal-header [data-dismiss="modal"]');
            if (await close.count()) await close.click();
            else await modal.locator('.modal-footer [data-dismiss="modal"]').last().click();
            await modal.waitFor({ state: 'hidden' });
        };
        const modes = ['settings','editFolder','editDevice','idqr','about','advanced','logViewer','globalChanges','restoreVersions','needed','urPreview','failed','localChanged','connectivity-status','share-device-id-dialog','remove-folder-confirmation','remove-device-confirmation','restore-versions-confirmation','remoteNeed'];
        for (const mode of modes) {
            await check(mode + ' dialog has a name, header close and bounded desktop/mobile layout', async () => {
                let modal;
                try {
                    modal = await openSurface(mode);
                    assert.equal(await modal.getAttribute('role'), 'dialog');
                    assert.ok((await modal.getAttribute('aria-label')) || (await modal.getAttribute('aria-labelledby')));
                    assert.equal(await modal.locator('.modal-header [data-dismiss="modal"]').count(), 1);
                    for (const width of [1440, 1024, 768, 375]) {
                        await page.setViewportSize({ width, height: width === 768 ? 540 : 800 });
                        const dimensions = await modal.evaluate(el => {
                            const content = el.querySelector('.modal-content').getBoundingClientRect();
                            const footer = el.querySelector('.modal-footer').getBoundingClientRect();
                            const body = el.querySelector('.modal-body');
                            return { left: content.left, right: content.right, top: content.top, bottom: footer.bottom, width: innerWidth, height: innerHeight, overflow: body.scrollWidth - body.clientWidth, details: [...body.querySelectorAll('*')].filter(n=>n.getBoundingClientRect().right>body.getBoundingClientRect().right).map(n=>n.tagName+'.'+n.className).slice(0,8) };
                        });
                        assert.ok(dimensions.left >= 0 && dimensions.right <= dimensions.width + 1, mode + ' horizontally overflows at ' + width);
                        assert.ok(dimensions.top >= 0 && dimensions.bottom <= dimensions.height, mode + ' footer leaves viewport at ' + width);
                        assert.ok(dimensions.overflow < 2, mode + ' body horizontally overflows at ' + width + ': '+JSON.stringify(dimensions));
                    }
                    await page.setViewportSize({ width:1440,height:1000 });
                    await page.screenshot({ path:path.join(outDir,'surface-'+mode+'.png'),fullPage:false });
                } finally { if (modal && await modal.isVisible()) await closeSurface(modal); }
            });
        }
        await page.setViewportSize({ width:1440,height:900 });
        await check('advanced sections support Enter and Space using native buttons', async () => {
            const modal = await openSurface('advanced');
            try {
                const trigger = page.locator('#guiHeading button');
                await trigger.focus(); await trigger.press('Enter');
                await page.locator('#guiConfig.collapse.in').waitFor({state:'visible'});
                assert.equal(await trigger.getAttribute('aria-expanded'),'true');
                await trigger.press('Space');
                await page.locator('#guiConfig').waitFor({state:'hidden'});
            } finally { await closeSurface(modal); }
        });
        await check('settings, folder and device tabs retain named form fields', async () => {
            const missing=[];
            for(const mode of ['settings','editFolder','editDevice','logViewer','urPreview']) {
                const modal=await openSurface(mode);
                try {
                    const tabs=modal.locator('.nav-tabs a[data-toggle="tab"]');
                    const count=await tabs.count();
                    for(let i=0;i<Math.max(1,count);i++) {
                        if(count)await tabs.nth(i).click();
                        const names=await modal.locator('input:visible:not([type="hidden"]), select:visible, textarea:visible').evaluateAll(inputs=>inputs.filter(el=>!el.labels?.length && !el.getAttribute('aria-label') && !el.getAttribute('aria-labelledby')).map(el=>el.id||el.getAttribute('ng-model')||el.tagName));
                        missing.push(...names.map(name=>mode+': '+name));
                    }
                } finally { await closeSurface(modal); }
            }
            assert.deepEqual(missing,[]);
        });

        await check('sharing password visibility is keyboard accessible and preserves its value',async()=>{
            const modal=await openSurface('editDevice');
            try {
                await modal.locator('a[href="#device-sharing"]').click();
                const folderID=await page.evaluate(()=>angular.element(document.documentElement).scope().folderList().find(folder=>folder.type==='receiveonly').id);
                const checkbox=modal.locator('#sharedwith-'+folderID);
                await checkbox.check();
                const template=checkbox.locator('xpath=ancestor::share-template');
                const password=template.locator('input[ng-model="encryptionPasswords[id]"]:visible');
                await password.fill('temporary-ui-password');
                const group=password.locator('xpath=ancestor::div[contains(@class,"input-group")]');
                const toggle=group.locator('.starlit-password-toggle:not([disabled])');
                await toggle.focus();await toggle.press('Enter');
                assert.equal(await password.getAttribute('type'),'text');
                assert.equal(await password.inputValue(),'temporary-ui-password');
                await toggle.press('Space');
                assert.equal(await password.getAttribute('type'),'password');
                assert.equal(await password.inputValue(),'temporary-ui-password');
            }finally{await closeSurface(modal);}
        });
        await check('every editor and settings tab fits narrow and wide screens', async () => {
            for(const mode of ['settings','editFolder','editDevice','about','logViewer']) {
                const modal=await openSurface(mode);
                try {
                    const tabs=modal.locator('.nav-tabs a[data-toggle="tab"]');
                    for(const width of [1440,375]) {
                        await page.setViewportSize({width,height:800});
                        for(let i=0;i<await tabs.count();i++) {
                            await tabs.nth(i).click();
                            const data=await modal.evaluate(el=>{
                                const body=el.querySelector('.modal-body'),footer=el.querySelector('.modal-footer').getBoundingClientRect();
                                return {overflow:body.scrollWidth-body.clientWidth,footer:footer.bottom,height:innerHeight};
                            });
                            assert.ok(data.overflow < 2, mode+' tab '+i+' overflow at '+width);
                            assert.ok(data.footer <= data.height, mode+' tab '+i+' footer at '+width);
                        }
                    }
                } finally { await closeSurface(modal); }
            }
        });
        await page.setViewportSize({width:1440,height:900});
        await check('remote files accordion starts expanded consistently with one folder', async()=>{
            const modal=await openSurface('remoteNeed');
            try {
                const trigger=modal.locator('button[data-toggle="collapse"]');
                assert.equal(await trigger.getAttribute('aria-expanded'),'true');
                assert.equal(await modal.locator('.panel-collapse').isVisible(),true);
                await trigger.click();await modal.locator('.panel-collapse').waitFor({state:'hidden'});
            } finally { await closeSurface(modal); }
        });
        await check('header Close still asks to discard unsaved settings',async()=>{
            const modal=await openSurface('settings');
            await modal.locator('#StarlitDeviceName').fill('unsaved-local-name');
            await modal.locator('.modal-header [data-dismiss="modal"]').click();
            await page.locator('#discard-changes-confirmation').waitFor({state:'visible'});
            assert.equal(await modal.isVisible(),true);
            await page.locator('#discard-changes-confirmation [ng-click="discardChangedSettings()"]').click();
            await modal.waitFor({state:'hidden'});
            assert.notEqual((await api('config')).devices.find(d=>d.deviceID===initial.devices[0].deviceID).name,'unsaved-local-name');
        });
        const navigateAfterRestart = async target => {
            for(let attempt=0;attempt<30;attempt++) {
                try { await target.goto(base); await target.locator('.starlit-toolbar, .starlit-login').first().waitFor({state:'visible',timeout:1500}); return; }
                catch(error) { if(attempt===29)throw error;await delay(100); }
            }
        };
        await check('alternate themes do not show an unstyled sidebar',async()=>{
            const config=await api('config');config.gui.theme='light';await api('config','PUT',config);
            await navigateAfterRestart(page);
            assert.equal(await page.locator('.starlit-sidebar').count(),0);
            for(const icon of await page.locator('svg.starlit-icon:visible').all()){const box=await icon.boundingBox();assert.ok(box.width<=24 && box.height<=24);}
            config.gui.theme='starlit';await api('config','PUT',config);
            await navigateAfterRestart(page);await page.locator('.starlit-sidebar').waitFor({state:'visible'});
            await page.waitForFunction(()=>getComputedStyle(document.body).backgroundColor==='rgb(16, 13, 19)');
        });
        await check('short desktop sidebar keeps its last action reachable',async()=>{
            await page.setViewportSize({width:1280,height:540});
            const last=page.locator('.starlit-sidebar-bottom button');
            await last.scrollIntoViewIfNeeded();await last.focus();
            const box=await last.boundingBox();assert.ok(box.y>=0 && box.y+box.height<=540);
            await page.setViewportSize({width:1440,height:900});
        });
        await check('mobile menu actions keep accessible names',async()=>{
            await page.setViewportSize({width:375,height:800});
            for(const link of await page.locator('.navbar .dropdown-toggle:visible').all()) {
                const name=(await link.getAttribute('aria-label')) || (await link.innerText()).trim();
                assert.ok(name);
            }
            await page.screenshot({path:path.join(outDir,'dashboard-mobile.png'),fullPage:true});
        });
        await check('authentication page stays usable and login keeps the real workflow',async()=>{
            await page.goto('about:blank');
            const config=await api('config'); config.gui.user='starlit-ui-test';config.gui.password='local-ui-test-password';
            await api('config','PUT',config);
            const authContext=await browser.newContext({locale:'tr-TR',viewport:{width:375,height:800}});
            try {
                const authPage=await authContext.newPage();
                const metadataStatuses=[];
                authPage.on('response',response=>{if(response.url()===base+'/meta.js')metadataStatuses.push(response.status());});
                authPage.on('pageerror',error=>result.errors.push(error.message));
                authPage.on('console',message=>{
                    if(message.type()!=='error' || message.text().startsWith('Failed to load resource:'))return;
                    // Upstream intentionally denies metadata before login; verify its HTTP status below.
                    if(message.text().includes(base+'/meta.js') && message.text().includes("MIME type ('text/plain')")) {
                        result.expectedConsoleMessages=['Protected metadata is denied before login, as required by upstream authentication.'];
                    } else result.errors.push(message.text().split('\n')[0]);
                });
                await navigateAfterRestart(authPage);
                await authPage.locator('.starlit-login').waitFor({state:'visible'});
                assert.ok(metadataStatuses.some(status=>status===401 || status===403));
                assert.ok([401,403].includes((await authContext.request.get(base+'/rest/starlit/files?folder='+encodeURIComponent(sharedFolder.id))).status()));
                assert.equal(await authPage.locator('.starlit-login input[autocomplete="username"]').getAttribute('autocomplete'),'username');
                assert.equal(await authPage.locator('.starlit-login input[autocomplete="current-password"]').getAttribute('autocomplete'),'current-password');
                assert.equal(await authPage.evaluate(()=>document.documentElement.scrollWidth <= innerWidth),true);
                await authPage.screenshot({path:path.join(outDir,'login.png'),fullPage:false});
                await authPage.locator('.starlit-login input[autocomplete="username"]').fill('starlit-ui-test');await authPage.locator('.starlit-login input[autocomplete="current-password"]').fill('local-ui-test-password');
                await authPage.locator('.starlit-login #submit').click();await authPage.locator('.starlit-toolbar').waitFor({state:'visible'});
                assert.ok(metadataStatuses.includes(200));
            }finally{await authContext.close();config.gui.user='';config.gui.password='';await api('config','PUT',config);}
        });

        await navigateAfterRestart(page);
        await page.waitForFunction(()=>getComputedStyle(document.body).backgroundColor==='rgb(16, 13, 19)');
        await page.setViewportSize({width:1440,height:1000});
        await page.screenshot({path:path.join(outDir,'dashboard.png'),fullPage:true});

        result.errors = [...new Set(result.errors)];
    } finally {
        if (browser) await browser.close();
        try { await api('system/shutdown', 'POST'); } catch {}
        await Promise.race([new Promise(r => child.once('exit', r)), delay(3000)]);
        if (child.exitCode === null) child.kill();
        result.errors = [...new Set(result.errors)];
        result.passed = result.checks.every(c => c.passed) && !result.errors.length;
        fs.writeFileSync(path.join(outDir, 'ui-report.json'), JSON.stringify(result, null, 2));
        console.log(JSON.stringify({passed:result.passed,total:result.checks.length,failures:result.checks.filter(c=>!c.passed),errors:result.errors},null,2));
        if (!result.passed) process.exitCode = 1;
    }
})().catch(error => { console.error(error.message); process.exitCode = 1; });

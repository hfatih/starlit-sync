// Real interoperability check: a separate official Syncthing executable is required.
// Creates two disposable profiles; all listeners and peer addresses use loopback only.
const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const crypto = require('node:crypto');
const assert = require('node:assert/strict');
const {spawn, spawnSync} = require('node:child_process');
const root = path.resolve(__dirname, '..');
if (!process.env.SYNCTHING_PEER_BINARY) throw new Error('Set SYNCTHING_PEER_BINARY to the verified official executable.');
const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'starlit-sync-peers-'));
const delay = ms => new Promise(r => setTimeout(r, ms));
const peers = [];
const checks = [];
const hash = p => crypto.createHash('sha256').update(fs.readFileSync(p)).digest('hex');
async function waitFor(test, description) {
    for (let n = 0; n < 150; n++) { if (await test()) return; await delay(200); }
    throw new Error('Timed out: ' + description);
}
async function startPeer(name, binary, port, syncPort) {
    const home = path.join(scratch, name); fs.mkdirSync(home);
    const generated = spawnSync(binary, ['generate', '--home', home, '--no-port-probing'], {encoding:'utf8', windowsHide:true});
    if (generated.status) throw new Error('Generate failed for ' + name);
    const cfgPath = path.join(home, 'config.xml'); let xml = fs.readFileSync(cfgPath, 'utf8');
    const key = xml.match(/<apikey>([^<]+)<\/apikey>/)[1];
    for (const tag of ['globalAnnounceEnabled', 'localAnnounceEnabled', 'relaysEnabled', 'natEnabled', 'startBrowser', 'crashReportingEnabled']) {
        xml=xml.replace(new RegExp('<'+tag+'>.*?</'+tag+'>','g'), '<'+tag+'>false</'+tag+'>');
    }
    xml=xml.replace(/<listenAddress>.*?<\/listenAddress>/g, '<listenAddress>tcp://127.0.0.1:'+syncPort+'</listenAddress>')
        .replace(/<urAccepted>.*?<\/urAccepted>/,'<urAccepted>-1</urAccepted>');
    fs.writeFileSync(cfgPath,xml);
    const base='http://127.0.0.1:'+port;
    const child=spawn(binary,['serve','--home',home,'--gui-address',base,'--no-browser','--no-restart','--no-upgrade'],{windowsHide:true,stdio:'ignore'});
    const peer={name,home,base,child,syncPort}; peers.push(peer);
    peer.api=async(endpoint,method='GET',body)=>{
        const r=await fetch(base+'/rest/'+endpoint,{method,headers:{'X-API-Key':key,'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body)});
        if(!r.ok)throw new Error(endpoint+': '+r.status);return r.json().catch(()=>null);
    };
    await waitFor(async()=>{try{await peer.api('system/ping');return true;}catch{return false;}},name+' startup');
    peer.id=(await peer.api('system/status')).myID;
    return peer;
}
(async()=>{
    let success=false;
    try {
        const a=await startPeer('starlit',path.join(root,'starlit-sync.exe'),18485,23185);
        const b=await startPeer('official',process.env.SYNCTHING_PEER_BINARY,18486,23186);
        for (const [local,remote] of [[a,b],[b,a]]) {
            const cfg=await local.api('config');
            const dev=await local.api('config/defaults/device');
            dev.deviceID=remote.id;dev.name=remote.name;dev.addresses=['tcp://127.0.0.1:'+remote.syncPort];
            cfg.devices.push(dev);
            for(const [id,type] of [['one-way',local===a?'sendonly':'receiveonly'],['two-way','sendreceive']]) {
                const folder=await local.api('config/defaults/folder');folder.id=id;folder.label=id;folder.path=path.join(local.home,id);folder.type=type;
                folder.devices=[{deviceID:local.id},{deviceID:remote.id}];folder.fsWatcherDelayS=0.1;folder.rescanIntervalS=1;
                if(local===b && id==='one-way')folder.versioning={type:'simple',params:{keep:'5',cleanoutDays:'0'},cleanupIntervalS:3600};
                fs.mkdirSync(folder.path);cfg.folders.push(folder);
            }
            await local.api('config','PUT',cfg);
        }
        await waitFor(async()=>{const c=await a.api('system/connections');return c.connections[b.id]?.connected;},'mutual trusted connection');
        const peerVersion = (await b.api('system/version')).version;
        checks.push('Starlit Sync connects to official Syncthing ' + peerVersion + ' using explicit mutual device trust.');
        const source=path.join(a.home,'one-way','örnek.bin');const target=path.join(b.home,'one-way','örnek.bin');
        fs.writeFileSync(source,crypto.randomBytes(1024*1024));await a.api('db/scan?folder=one-way','POST');
        await waitFor(()=>fs.existsSync(target)&&hash(target)===hash(source),'1 MiB file hash at official peer');
        checks.push('Send-only → receive-only transfers a 1 MiB Unicode-named file with matching SHA256.');
        const previousHash=hash(source);fs.writeFileSync(source,'güncellenen dosya\n'.repeat(5000));await a.api('db/scan?folder=one-way','POST');
        await waitFor(()=>fs.existsSync(target)&&hash(target)===hash(source),'remote replacement');
        const versions=path.join(b.home,'one-way','.stversions');
        await waitFor(()=>fs.existsSync(versions)&&fs.readdirSync(versions,{recursive:true}).some(n=>{const p=path.join(versions,n);return fs.statSync(p).isFile()&&hash(p)===previousHash;}),'old version retained');
        checks.push('Remote replacement retains the original file in the receive-only peer’s .stversions.');
        fs.writeFileSync(path.join(b.home,'one-way','yerel.txt'),'yalnız bu cihazda');await b.api('db/scan?folder=one-way','POST');
        await delay(1800);assert.equal(fs.existsSync(path.join(a.home,'one-way','yerel.txt')),false);
        checks.push('A receive-only peer does not send a locally created file back to the source.');
        const reverse=path.join(b.home,'two-way','geri.txt');const received=path.join(a.home,'two-way','geri.txt');
        fs.writeFileSync(reverse,'standart Syncthing → Starlit Sync\n');await b.api('db/scan?folder=two-way','POST');
        await waitFor(()=>fs.existsSync(received)&&hash(received)===hash(reverse),'bidirectional return transfer');
        checks.push('Two-way sync transfers a file from official Syncthing back to Starlit Sync with matching SHA256.');
        success=true;
    } finally {
        for(const peer of peers){try{await peer.api('system/shutdown','POST');}catch{} }
        await delay(500);
        for(const peer of peers)if(peer.child.exitCode===null)peer.child.kill();
        const report={passed:success,checks,network:'loopback only',productionTouched:false};
        fs.mkdirSync(path.join(root,'qa-artifacts'),{recursive:true});
        fs.writeFileSync(path.join(root,'qa-artifacts/peer-report.json'),JSON.stringify(report,null,2));
        console.log(JSON.stringify(report,null,2));
    }
})().catch(e=>{console.error(e.message);process.exitCode=1;});

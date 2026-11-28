const fs=require('node:fs'),os=require('node:os'),path=require('node:path'),assert=require('node:assert/strict');
const {spawn,spawnSync}=require('node:child_process');
const root=path.resolve(__dirname,'..'),scratch=fs.mkdtempSync(path.join(os.tmpdir(),'starlit-coexist-'));
const peers=[],checks=[],delay=ms=>new Promise(r=>setTimeout(r,ms));
if(!process.env.SYNCTHING_PEER_BINARY)throw new Error('Set SYNCTHING_PEER_BINARY to the verified official executable.');
async function launch(name,binary,guiPort,syncPort,discoveryPort,runGUI=guiPort,runSync=syncPort){
    const home=path.join(scratch,name);fs.mkdirSync(home);
    const generated=spawnSync(binary,['generate','--home',home,'--no-port-probing'],{windowsHide:true,encoding:'utf8'});
    assert.equal(generated.status,0);
    const cfgPath=path.join(home,'config.xml');let xml=fs.readFileSync(cfgPath,'utf8');
    assert.ok(xml.includes('127.0.0.1:'+guiPort));assert.ok(xml.includes('<localAnnouncePort>'+discoveryPort+'</localAnnouncePort>'));
    const key=xml.match(/<apikey>([^<]+)<\/apikey>/)[1];
    for(const tag of ['globalAnnounceEnabled','localAnnounceEnabled','relaysEnabled','natEnabled','startBrowser','crashReportingEnabled'])xml=xml.replace(new RegExp('<'+tag+'>.*?</'+tag+'>','g'),'<'+tag+'>false</'+tag+'>');
    xml=xml.replace(/<listenAddress>.*?<\/listenAddress>/g,'<listenAddress>tcp://127.0.0.1:'+syncPort+'</listenAddress><listenAddress>quic://127.0.0.1:'+syncPort+'</listenAddress>').replace(/<urAccepted>.*?<\/urAccepted>/,'<urAccepted>-1</urAccepted>');
    xml=xml.replace('127.0.0.1:'+guiPort,'127.0.0.1:'+runGUI).replaceAll('127.0.0.1:'+syncPort,'127.0.0.1:'+runSync);
    fs.writeFileSync(cfgPath,xml);
    const base='http://127.0.0.1:'+runGUI,log=fs.createWriteStream(path.join(scratch,name+'.log'));
    const child=spawn(binary,['serve','--home',home,'--no-browser','--no-restart','--no-upgrade'],{windowsHide:true,stdio:['ignore','pipe','pipe']});child.stdout.pipe(log);child.stderr.pipe(log);
    const peer={child,base,home,syncPort:runSync};peers.push(peer);
    peer.api=async(endpoint,method='GET')=>{const r=await fetch(base+'/rest/'+endpoint,{method,headers:{'X-API-Key':key}});if(!r.ok)throw new Error(r.status);return r.json().catch(()=>null);};
    for(let n=0;n<100;n++){try{peer.config=await peer.api('config');peer.status=await peer.api('system/status');return peer;}catch(e){if(child.exitCode!==null)throw new Error(name+' exited; see '+scratch);if(n===99)throw e;await delay(200);}}
}
(async()=>{let passed=false;try{
    const stock=await launch('official',process.env.SYNCTHING_PEER_BINARY,8384,22000,21027,18484,23100);
    const fork=await launch('starlit',path.join(root,'starlit-sync.exe'),8385,22001,21028);
    assert.notEqual(stock.status.myID,fork.status.myID);assert.notEqual(stock.config.gui.apiKey,fork.config.gui.apiKey);checks.push('Distinct default GUI/discovery settings and independent device identities/API keys.');
    for(const [peer,port] of [[stock,stock.syncPort],[fork,fork.syncPort]]){
        const status=await peer.api('system/status');const listeners=status.connectionServiceStatus;
        for(const protocol of ['tcp','quic'])assert.equal(listeners[protocol+'://127.0.0.1:'+port]?.error,null);
        await peer.api('system/ping');
    }
    checks.push('Stock and fork run simultaneously; Starlit uses GUI 8385 and TCP+QUIC 22001 with no listener errors. Disposable stock peer uses 18484/23100 to leave the existing installed Syncthing on 8384/22000 untouched.');
    passed=true;
}finally{
    for(const peer of peers){try{await peer.api('system/shutdown','POST');}catch{} }
    await delay(400);for(const peer of peers)if(peer.child.exitCode===null)peer.child.kill();
    const report={passed,checks,scratch};fs.mkdirSync(path.join(root,'qa-artifacts'),{recursive:true});fs.writeFileSync(path.join(root,'qa-artifacts','coexist-report.json'),JSON.stringify(report,null,2));console.log(JSON.stringify(report,null,2));
    if(!passed)process.exitCode=1;
}})().catch(e=>{console.error(e.message);process.exitCode=1;});

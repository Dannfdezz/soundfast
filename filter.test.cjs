const vm=require('node:vm'),fs=require('node:fs'),assert=require('node:assert/strict');
async function exercise(off){
 let audio=0,visual=0;
 const env={document:{createElement:()=>({}),head:{append(){visual++}},body:{classList:{toggle(){}}},documentElement:{style:{setProperty(){},removeProperty(){}}},querySelector:()=>null},localStorage:{getItem:k=>off&&k==='cm.filter'?'off':null},setTimeout(){},Spicetify:{Topbar:{Button:class {constructor(){this.element={parentElement:true,after(){}}}}},Platform:{AdManagers:{audio:{disable(){audio++}}}}}};
 env.window=env;
 env.document.createElement=()=>({prepend(){}});
 await vm.runInNewContext(fs.readFileSync('soundfast.js','utf8'),env);
 assert.equal(audio,off?0:1);assert.equal(visual,off?0:1)
}
Promise.all([exercise(true),exercise(false)]).then(()=>console.log('OK · simulated ad managers on/off')).catch(e=>{console.error(e);process.exit(1)})

const {chromium}=require('playwright'),fs=require('fs');
const list={plato:[1100,1300,{rot:[-.02,-.34,0],up:-.06,key:[-.9,.55,.4]}],platoSide:[1100,1300,{kind:'plato',rot:[0,.95,0],up:-.05,key:[.9,.6,.4]}],platoHP:[1100,1300,{rot:[0,.38,0],up:-.05,key:[-.9,.6,.35]}],
athena:[800,1300,{rot:[0,-.2,0],h:.75,look:[.07,1.2,0],up:-.08,key:[-.9,.6,.4]}],headphones:[1100,1100,{rot:[.32,-.62,.1]}],vinyl:[1200,1200,{fov:10}],
cassette:[1400,950,{rot:[-.12,.28,0]}],cassette2:[1400,950,{kind:'cassette',label:'3am songs',n:'B',light:true,rot:[.1,-.25,0]}],cassette3:[1400,950,{kind:'cassette',label:'gc anthems',n:'A',rot:[0,0,0]}],
speaker:[800,1200,{rot:[0,-.42,0]}],boombox:[1500,1150,{rot:[.08,-.3,0]}],mic:[700,1300,{rot:[.05,-.5,0]}],mixer:[1400,1050,{rot:[-.62,.32,.12]}],turntable:[1500,1200,{rot:[-.7,.35,.12]}]};
fs.mkdirSync('cut',{recursive:true});
(async()=>{const s=await require('./serve')();const b=await chromium.launch({args:['--use-gl=angle','--use-angle=swiftshader','--enable-unsafe-swiftshader']});const p=await b.newPage();p.on('pageerror',e=>console.log('ERR',e.message));p.on('console',m=>m.type()=='error'&&console.log(m.text()));
await p.goto(`http://127.0.0.1:${s.address().port}/props.html`);await p.waitForFunction('window.done',{timeout:60000});await p.waitForTimeout(300);
const only=process.argv.slice(2);for(const [n,[w,h,o]] of Object.entries(list)){if(only.length&&!only.includes(n))continue;const u=await p.evaluate(([n,w,h,o])=>shot(n,w,h,o),[n,w,h,o]);fs.writeFileSync(`cut/${n}.png`,Buffer.from(u.split(',')[1],'base64'))}await b.close();s.close()})()

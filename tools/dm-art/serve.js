const http=require('http'),fs=require('fs'),path=require('path');
const S=__dirname;
module.exports=()=>new Promise(r=>{const s=http.createServer((q,a)=>{const p=path.join(S,decodeURIComponent(q.url.split('?')[0]));
 if(!p.startsWith(S)||!fs.existsSync(p)||fs.statSync(p).isDirectory()){a.writeHead(404);return a.end()}
 const t={'.js':'text/javascript','.html':'text/html','.png':'image/png','.css':'text/css'}[path.extname(p)]||'application/octet-stream';
 a.writeHead(200,{'content-type':t});fs.createReadStream(p).pipe(a)}).listen(0,'127.0.0.1',()=>r(s))});

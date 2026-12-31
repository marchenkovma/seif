import http from 'http';
const pages={'/login':`<input id=other type=search><form><input id=hid type=text style="display:none"><input id=u name=login><input id=p type=password oninput="window.ev=this.value"></form><form><input id=np type=password autocomplete=new-password></form><iframe src="/frame"></iframe>`,'/frame':'<input type=password>','/step1':'<input id=email type=email>'};
http.createServer((q,r)=>{r.setHeader('content-type','text/html');r.end('<!doctype html>'+(pages[q.url]??''))}).listen(8791);

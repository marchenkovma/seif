import http from 'http';
const pages={'/login':`<input id=other type=search><form><input id=hid type=text style="display:none"><input id=u name=login><input id=p type=password oninput="window.ev=this.value"></form><form><input id=np type=password autocomplete=new-password></form><iframe src="/frame"></iframe>`,'/frame':'<input type=password>','/step1':'<input id=email type=email>'};
// /basic… пускает только с логином и паролем, /img показывает картинку оттуда.
// /log отдаёт все присланные заголовки Authorization.
const log=[];
const handler=(q,r)=>{r.setHeader('content-type','text/html');
  if(q.url==='/log')return r.end(JSON.stringify(log.splice(0)));
  if(q.url.startsWith('/basic')){const a=q.headers.authorization,got=a&&Buffer.from(a.slice(6),'base64').toString();if(a)log.push(`${q.headers.host}${q.url} ${got}`);
    if(got!=='ivanov:Pw-one#1'){r.statusCode=401;r.setHeader('www-authenticate',`Basic realm="${q.url}"`);return r.end('<!doctype html>401');}return r.end('<!doctype html><h1>welcome</h1>');}
  if(q.url==='/img')return r.end('<!doctype html><img src="/basicimg/a">');
  r.end('<!doctype html>'+(pages[q.url]??''))};
http.createServer(handler).listen(8791);
// Тот же узел, другой порт: сюда пароль уходить не должен.
http.createServer(handler).listen(8792);

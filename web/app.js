'use strict'
const $ = id => document.getElementById(id)
const words = {
 alerts:['Notifications','اعلان‌ها'],logout:['Sign out','خروج'],login:['Sign in','ورود به پنل'],user:['Username','نام کاربری'],password:['Password','رمز عبور'],
 title:['Gateway overview','وضعیت اتصال'],refresh:['Sync subscription','به‌روزرسانی اشتراک'],ping:['Check latency','تست پینگ'],
 subscription:['Subscription','اشتراک'],edit:['Manage','مدیریت'],buy:['Buy or renew on Telegram ↗','خرید یا تمدید از ربات متسوریفای ↗'],
 nodes:['Servers','سرورها'],name:['Location & name','موقعیت و نام'],protocol:['Protocol','پروتکل'],status:['Status','وضعیت'],latency:['Latency','پینگ'],speed:['Download','سرعت دانلود'],route:['Routing','مسیریابی'],log:['Activity','رویدادها'],
 link:['HTTPS subscription URL','لینک اشتراک HTTPS'],privacy:['Use a direct HTTPS link from any trusted provider. We recommend Matsurify for best compatibility.','لینک مستقیم HTTPS هر سرویس‌دهندهٔ مطمئنی را وارد کنید. برای سازگاری بهتر، کانفیگ‌های متسوریفای را پیشنهاد می‌کنیم.'],
 remove:['Disconnect and remove subscription','قطع اتصال و حذف اشتراک'],policy:['Routing policy','روش انتخاب مسیر'],locations:['Country codes in order','کد کشورها به ترتیب اولویت'],node:['Server','سرور'],
 fastest:['Lowest latency','کمترین پینگ'],first:['First available','اولین سرور در دسترس'],prefer:['Prefer locations','اولویت کشورها'],only:['Only selected locations','فقط کشورهای انتخابی'],pin:['Pin one server','فقط یک سرور'],
 strict:['Disconnect if no allowed server responds.','اگر سرور مجاز وصل نشود، اتصال قطع می‌شود.'],fallback:['Use another location if necessary.','اگر لازم شد از کشور دیگری استفاده می‌شود.'],
 keep:['Leave fields blank to keep saved credentials.','برای حفظ مقادیر قبلی، فیلدها را خالی بگذارید.'],removeBot:['Disable Telegram','غیرفعال کردن تلگرام'],removeHook:['Disable webhook','غیرفعال کردن وبهوک'],test:['Test saved channels','تست کانال‌های ذخیره‌شده'],save:['Save changes','ذخیره تغییرات'],
 active:['Active','فعال'],online:['Available','در دسترس'],offline:['Unavailable','قطع'],connected:['Connected','متصل'],down:['Disconnected','قطع اتصال'],waiting:['Checking servers…','در حال بررسی سرورها…'],start:['Add a subscription','افزودن اشتراک'],empty:['Use Manage to add your subscription URL.','از بخش مدیریت، لینک اشتراک را وارد کنید.'],
 left:['remaining','باقی‌مانده'],total:['Total','کل حجم'],expires:['Expires','انقضا'],unknown:['Quota unavailable','حجم نامشخص'],checked:['Last check','آخرین بررسی'],skipped:['skipped','رد شده'],auth:['Proxy login required','نیاز به رمز پروکسی'],local:['Local access','دسترسی محلی'],use:['Pin','انتخاب'],auto:['Unpin','لغو اجبار'],run:['Test','تست'],confirm:['Download up to 4 MiB through this server?','برای تست سرعت تا ۴ مگابایت دانلود شود؟'],saved:['Saved','ذخیره شد'],copy:['Copied','کپی شد'],sent:['Test queued','تست در صف قرار گرفت'],enabled:['Enabled','فعال'],none:['None','هیچ‌کدام'],failed:['Panel unreachable','دسترسی به پنل ممکن نیست'],bad:['Invalid credentials','اطلاعات ورود صحیح نیست']
}
let fa=(localStorage.language || navigator.language).startsWith('fa'), state, timer
const t=k=>words[k][Number(fa)]
const text=(id,value)=>{$(id).textContent=value}
const modes=['fastest','first','prefer','only','pin']
function language(){
 document.documentElement.lang=fa?'fa':'en'
 document.documentElement.dir=fa?'rtl':'ltr'
 text('lang',fa?'English':'فارسی')
 document.querySelectorAll('[data-t]').forEach(el=>el.textContent=t(el.dataset.t))
 if(state)render()
}
$('lang').onclick=()=>{fa=!fa;localStorage.language=fa?'fa':'en';language()}
function toast(s){clearTimeout(timer);text('toast',s);$('toast').hidden=false;timer=setTimeout(()=>$('toast').hidden=true,4200)}
function signedIn(ok){
 $('login').hidden=ok
 for(const id of ['dashboard','alerts','out'])$(id).hidden=!ok
 if(!ok){state=null;$('modal').close()}
}
async function api(action,data={}){
 const r=await fetch(action,{method:'POST',headers:{'X-Matsurify':'1','Content-Type':'application/json'},body:JSON.stringify(data)})
 if(r.status===401){signedIn(false);if(action==='login')throw Error(t('bad'));return}
 if(!r.ok)throw Error(await r.text())
 if(action==='status'){state=await r.json();signedIn(true);render()}
}
async function update(){try{await api('status')}catch{toast(t('failed'))}}
async function doAction(key,data){
 try{await api(key,data);await update()}catch(e){toast(e.message)}
}
$('login').onsubmit=async e=>{e.preventDefault();await doAction('login',Object.fromEntries(new FormData(e.target)));e.target.reset()}
$('out').onclick=async()=>{await api('logout');signedIn(false)}
$('check').onclick=()=>doAction('check')
$('refresh').onclick=()=>doAction('refresh')
const gb=v=>(v/1e9).toLocaleString(fa?'fa-IR':'en',{maximumFractionDigits:2})+(fa?' گیگابایت':' GB')
const time=v=>new Date(v).toLocaleTimeString('en-GB')
function el(tag,value){const item=document.createElement(tag);item.textContent=value;return item}
function btn(label,fn){
 const b=el('button',label)
 b.onclick=fn;b.disabled=!!state.Busy
 return b
}
function row(n){
 const tr=el('tr',''), pinned=state.Policy.Mode==='pin'&&state.Policy.Pinned===n.ID
 const add=value=>{const td=el('td',value);tr.append(td);return td}
 const active=n.ID===state.Active
 if(active)tr.className='live'
 const name=add(n.Name);name.dir='auto';name.title=n.Location+' · '+n.ID
 add(n.Protocol.toUpperCase())
 const badge=el('span',t(active?'active':n.Latency?'online':'offline'))
 badge.className='pill'+(n.Latency?' good':'')
 add('').append(badge)
 add(n.Latency?n.Latency+' ms':'—').dir='ltr'
 const cell=add(n.Mbps?'\u2066'+n.Mbps.toFixed(1)+' Mbps\u2069  ':'')
 if(n.Latency)cell.append(btn(state.Busy==='speed/'+n.ID?'…':t('run'),()=>{if(confirm(t('confirm')))doAction('speed',{ID:n.ID})}))
 add('').append(btn(t(pinned?'auto':'use'),()=>doAction('settings',{Policy:{Mode:pinned?'fastest':'pin',Pinned:pinned?'':n.ID}})))
 return tr
}
function render(){
 const s=state,q=s.Quota, nodes=s.Nodes||[], n=nodes.find(x=>x.ID===s.Active)
 text('updated',s.Busy?t('waiting'):s.Checked.startsWith('0001')?'—':t('checked')+' · '+time(s.Checked))
 for(const id of ['check','refresh'])$(id).disabled=!!s.Busy||!s.HasLink
 text('badge',t(n?'connected':'down'));$('badge').classList.toggle('on',!!n)
 text('active',n?n.Name:t(!s.HasLink?'start':s.Busy?'waiting':'down'))
 text('metrics',n?n.Protocol.toUpperCase()+' · '+n.Latency+' ms · '+n.Location:s.HasLink?'—':t('empty'))
 text('rule',t(s.Policy.Mode)+(['prefer','only'].includes(s.Policy.Mode)?' · '+s.Policy.Locations.join(', '):'')+'  ▾')
 const known=q.Total>0 && q.UsageKnown
 const left=Math.max(0,q.Total-q.Upload-q.Download)
 text('left',known?gb(left)+' '+t('left'):t('unknown'))
 const bar=document.querySelector('progress')
 bar.hidden=!known
 bar.value=known?100*left/q.Total:0
 text('total',q.Total?t('total')+' '+gb(q.Total):'—')
 text('expiry',q.Expire?t('expires')+' '+new Date(1000*q.Expire).toLocaleDateString(fa?'fa-IR':'en-GB'):'—')
 for(const [id,port] of [['http',s.HTTP],['socks',s.SOCKS]]){
  const addr='127.0.0.1:'+port
  text(id,addr)
  $(id).onclick=async()=>{try{await navigator.clipboard.writeText(addr);toast(t('copy'))}catch{toast(addr)}}
 }
 text('auth',t(s.ProxyAuth?'auth':'local'))
 text('count',nodes.filter(x=>x.Latency).length+' / '+nodes.length)
 text('skipped',s.Skipped?s.Skipped+' '+t('skipped'):'')
 $('nodes').replaceChildren(...nodes.map(row))
 $('empty').hidden=!!nodes.length
 text('empty',t(!s.HasLink?'empty':s.Busy?'waiting':'down'))
 $('events').replaceChildren(...(s.Events||[]).map(e=>{
  const div=el('div','');div.append(el('time',time(e.At)),el('bdi',e.Message));return div
 }))
 text('version','Matsurify Gateway · '+s.Version)
}
const form=$('form'),fields=form.elements
function showMode(){
 const m=fields.Mode.value
 $('pinned').hidden=m!=='pin'
 $('countries').hidden=!['prefer','only'].includes(m)
 text('hint',t(['only','pin'].includes(m)?'strict':'fallback'))
}
fields.Mode.onchange=showMode
function openModal(id){
 form.reset();form.dataset.id=id;text('error','')
 for(const name of ['linkForm','ruleForm','alertForm'])$(name).hidden=name!==id
 text('dialogTitle',t({linkForm:'subscription',ruleForm:'policy',alertForm:'alerts'}[id]))
 const nodes=state.Nodes||[]
 fields.Mode.replaceChildren(...modes.map(m=>new Option(t(m),m)))
 fields.Mode.value=state.Policy.Mode
 fields.Locations.value=(state.Policy.Locations||[]).join(', ')
 fields.Pinned.replaceChildren(...nodes.map(n=>new Option(n.Name,n.ID)))
 if(state.Policy.Pinned)fields.Pinned.value=state.Policy.Pinned
 text('available',[...new Set(nodes.map(n=>n.Location))].join(', '))
 text('channels',t('enabled')+' · '+([state.Telegram?'Telegram':'',state.Webhook?'Webhook':''].filter(Boolean).join(', ')||t('none')))
 showMode();$('modal').showModal()
}
$('edit').onclick=()=>openModal('linkForm')
$('alerts').onclick=()=>openModal('alertForm')
$('rule').onclick=()=>openModal('ruleForm')
$('close').onclick=()=>$('modal').close()
$('test').onclick=()=>api('test').then(()=>toast(t('sent'))).catch(e=>text('error',e.message))
form.onsubmit=async e=>{
 e.preventDefault()
 const v=Object.fromEntries(new FormData(form)),data={}
 if(form.dataset.id==='linkForm'){
  if(v.remove)data.Link=''
  else if(v.Link)data.Link=v.Link.trim()
  else return text('error',t('link'))
 }else if(form.dataset.id==='ruleForm'){
  data.Policy={Mode:v.Mode,Pinned:v.Mode==='pin'?v.Pinned:'',Locations:v.Locations.split(/[,، ]+/).filter(Boolean)}
 }else{
  if(v.TelegramToken||v.ChatID){data.TelegramToken=v.TelegramToken.trim();data.ChatID=v.ChatID.trim()}
  if(v.Webhook)data.Webhook=v.Webhook.trim()
  if(v.removeBot){data.TelegramToken='';data.ChatID=''}
  if(v.removeHook)data.Webhook=''
 }
 try{await api('settings',data);$('modal').close();form.reset();toast(t('saved'));await update()}
 catch(e){text('error',e.message)}
}
language();update()
setInterval(()=>{if(state&&!document.hidden)update()},4000)

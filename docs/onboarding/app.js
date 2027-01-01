const $=(s,r=document)=>r.querySelector(s), $$=(s,r=document)=>[...r.querySelectorAll(s)];
const store={get(k,d){try{return JSON.parse(localStorage.getItem('golic.'+k))??d}catch{return d}},set(k,v){try{localStorage.setItem('golic.'+k,JSON.stringify(v))}catch{}}};
const F=Object.fromEntries(DATA.files.map(f=>[f.path,f]));
const LESSONS=CONTENT.lessons.map(l=>({...l,t:l.title,d:l.text,n:l.files.reduce((a,p)=>a+F[p].n,0)}));
const PAGES=[
 {id:'start',t:'Welcome'},{id:'problem',t:'The problem',d:'Why this project exists, told without code.'},{id:'ideas',t:'The key ideas',d:'Seven words and two labs. Try to forge a licence.'},
 {id:'map',t:'The map',d:'Which file does what, and where it runs.'},{id:'life',t:'The life of a licence',d:'Ten steps from a new key to a renewal.'},{id:'play',t:'The rules playground',d:'Change the situation and watch the answer change.'},
 {id:'go',t:'Just enough Go',d:'Skip this if you already know the language.'},...LESSONS.map(l=>({...l,lesson:l})),{id:'practice',t:'Try it yourself',d:'Commands, things to break, things to build.'}];
// build.py shortens the links in the code to <a=NUMBER CLASS>: an entry of DATA.links
const links=c=>c.replace(/<a=(\d+) (\w)>/g,(_,i,k)=>{const [p,l,sig]=DATA.links[i];return `<a class="${k}" href="#code:${p}:${l}" title="${esc(sig).replace(/"/g,'&quot;')}&#10;${p}, line ${l}">`});
const lessonOf=p=>LESSONS.find(l=>l.files.includes(p));
let done=new Set(store.get('done',[]));

/* security-print rosette, like the pattern on a banknote */
function rosette(svg,rings,petals){let h='';for(let k=0;k<rings;k++){const u=k/rings,r=9+u*37,ph=u*Math.PI*2.5,amp=.16*Math.sin(Math.PI*(u*1.5+.25))+.05;let d='';
  for(let i=0;i<360*2;i++){const a=i*Math.PI/360,q=r*(1+amp*Math.cos(petals*a+ph)*Math.cos(petals/2*a-ph));d+=(i?'L':'M')+(q*Math.cos(a)).toFixed(2)+' '+(q*Math.sin(a)).toFixed(2)}h+=`<path d="${d}Z"/>`}svg.innerHTML=h}

/* light */
const setUV=on=>{document.documentElement.toggleAttribute('data-uv',on);$('#uv').setAttribute('aria-pressed',on)};
setUV(store.get('uv',matchMedia('(prefers-color-scheme: dark)').matches));
$('#uv').onclick=()=>{const on=!document.documentElement.hasAttribute('data-uv');setUV(on);store.set('uv',on)};
$('#menu').onclick=()=>{const o=$('#side').classList.toggle('open');$('#menu').setAttribute('aria-expanded',o)};
rosette($('#mark'),9,8);

function nav(cur){
  const li=p=>`<li><a href="#${p.id}" class="${done.has(p.id)?'done':''}" ${p.id===cur?'aria-current="page"':''}><span class="tick" aria-hidden="true">${done.has(p.id)?'✓':''}</span>${p.t}${done.has(p.id)?'<span style="position:absolute;clip-path:inset(50%)"> (read)</span>':''}</a></li>`;
  $('#nav1').innerHTML=PAGES.filter(p=>!p.lesson&&p.id!=='practice').map(li).join('');$('#nav2').innerHTML=PAGES.filter(p=>p.lesson).map(li).join('');$('#nav3').innerHTML=li(PAGES.at(-1));
  const n=LESSONS.filter(l=>done.has(l.id)).reduce((a,l)=>a+l.n,0);
  $('#meter span').textContent=`${n.toLocaleString('en')} of ${DATA.total.toLocaleString('en')} lines read`;$('#meter i').style.width=100*n/DATA.total+'%';
}
function footer(p){
  const i=PAGES.indexOf(p),nx=PAGES[i+1],d=document.createElement('div');d.className='next';
  if(p.id!=='start'){const b=document.createElement('button');b.className='btn';const s=()=>b.textContent=done.has(p.id)?'Read ✓ (undo)':'Mark as read';s();
    b.onclick=()=>{done.has(p.id)?done.delete(p.id):done.add(p.id);store.set('done',[...done]);s();nav(p.id)};d.append(b)}
  if(nx){const a=document.createElement('a');a.className='btn main';a.href='#'+nx.id;a.textContent='Next: '+nx.t;d.append(a)}
  return d;
}
const LABEL={go:'New in Go',why:'Why it matters'};
function lesson(l){
  let h=`<h1>${l.t}</h1><p class="lead">${l.d}</p><p>${l.files.length===1?'1 file':l.files.length+' files'}, ${l.n} lines. Press <kbd>J</kbd> and <kbd>K</kbd> to move between notes.</p>`;
  if(l.files.length>1)h+=`<div class="chips">${l.files.map(p=>`<a class="btn mono" href="#code:${p}:1">${p.split('/').pop()}</a>`).join('')}</div>`;
  for(const p of l.files){const f=F[p];h+=`<div class="file"><div class="fhead"><h2>${p}</h2><span>${f.n} lines</span></div>`;
    for(const s of f.segs){h+=`<article class="stop" data-f="${p}" data-a="${s.a}"><div class="say"><h3>${s.h.replace(/</g,'&lt;')}</h3><p>${s.t}</p>${s.x.map(([k,t])=>`<div class="aside ${k}"><b class="k">${LABEL[k]}</b>${t}</div>`).join('')}</div><pre class="code">${s.c.map((c,i)=>`<span class="ln" data-l="${s.a+i}"><b>${s.a+i}</b><span>${links(c)||' '}</span></span>`).join('')}</pre></article>`}
    h+='</div>'}
  h+=`<section class="sheet"><h2>Check yourself</h2>${l.quiz.map((q,i)=>`<div class="q" data-q="${i}"><h3>${q.q}</h3>${q.options.map((o,j)=>`<button class="opt" data-j="${j}">${o}</button>`).join('')}<p role="status"></p></div>`).join('')}</section>`;
  return h;
}
function wireQuiz(l){$$('.q').forEach(el=>{const q=l.quiz[el.dataset.q];$$('.opt',el).forEach(b=>b.onclick=()=>{$$('.opt',el).forEach(x=>x.classList.remove('right','wrong'));const ok=+b.dataset.j===q.answer;b.classList.add(ok?'right':'wrong');$('p',el).textContent=ok?'Right. '+q.why:'Not quite. Try another answer.'})})}

const esc=s=>s.replace(/&/g,'&amp;').replace(/</g,'&lt;');
const V={
 start(){rosette($('#hero'),64,12);
  $('#route').innerHTML=PAGES.slice(1).map(p=>`<li><a href="#${p.id}"><b>${p.t}</b></a><p>${p.d}${p.lesson?` ${p.lesson.n} lines.`:''}</p></li>`).join('')},
 ideas(){labs()},
 map(){
  const N=CONTENT.map,J=Object.fromEntries(Object.values(N).flat().map(n=>[n.path,n.job]));
  $$('[data-n]').forEach(b=>b.innerHTML=N[b.dataset.n].map(({path:p,text:d})=>`<button class="node" data-p="${p}" aria-pressed="false">${p.split('/').pop()}<small>${d}</small></button>`).join(''));
  const pick=p=>{$$('.node').forEach(n=>n.setAttribute('aria-pressed',n.dataset.p===p));const l=lessonOf(p);$('#job').innerHTML=`<h3 class="mono">${p}</h3><p>${J[p]}</p><p><a href="#code:${p}:1">Read it line by line</a> in lesson ${LESSONS.indexOf(l)+1}, ${l.t}.</p>`};
  $$('.node').forEach(n=>n.onclick=()=>pick(n.dataset.p));pick('status.go')},
 life(){
  const S=CONTENT.life;
  const key=(x,y,c,t)=>`<g transform="translate(${x} ${y})"><circle r="13" fill="none" stroke="${c}" stroke-width="6"/><path d="M13 0H56M43 0V12M53 0V15" stroke="${c}" stroke-width="6" fill="none"/><text x="-14" y="38" font-size="15">${t}</text></g>`;
  $('#scene').innerHTML=`<rect x="20" y="30" width="290" height="270" rx="16" fill="var(--well)" stroke="var(--line)" stroke-width="2"/><text x="42" y="66" font-size="20" font-weight="700">The seller</text>${key(66,112,'var(--stamp)','Private key')}
   <g class="mv" id="pub">${key(186,112,'var(--go)','Public key')}</g>
   <rect x="500" y="30" width="380" height="230" rx="14" fill="var(--well)" stroke="var(--ink)" stroke-width="3"/><path d="M640 260l-14 36h128l-14-36" fill="var(--well)" stroke="var(--ink)" stroke-width="3"/><text x="524" y="66" font-size="20" font-weight="700">The customer\'s computer</text>
   <rect x="524" y="196" width="332" height="44" rx="9" id="lamp"/><text x="690" y="225" text-anchor="middle" font-size="19" font-weight="700" id="lampt" style="fill:var(--sheet)"></text>
   <g class="fade" id="clk" transform="translate(828 122)"><circle r="21" fill="var(--sheet)" stroke="var(--info)" stroke-width="4"/><path d="M0-12V0L9 6" stroke="var(--info)" stroke-width="4" fill="none"/><text y="42" text-anchor="middle" font-size="14">Latest time</text></g>
   <g class="mv" id="fpg"><rect width="226" height="32" rx="8" fill="var(--sheet)" stroke="var(--info)" stroke-width="2"/><text class="m" x="113" y="21" text-anchor="middle" font-size="13">STJBU-4Z5V3-HHQEK-GJPY7</text></g>
   <g class="mv" id="env"><rect width="128" height="80" rx="8" fill="var(--sheet)" stroke="var(--ink)" stroke-width="2.5"/><path d="M12 18H88M12 32H74M12 46H62" stroke="var(--mute)" stroke-width="4"/><circle cx="102" cy="56" r="15" fill="none" stroke="var(--stamp)" stroke-width="4"/><path d="M95 56l5 6 9-11" stroke="var(--stamp)" stroke-width="3.5" fill="none"/></g>`;
  let k=0;const LT={off:['var(--mute)','Not started yet'],trial:['var(--info)','Trial: everything works'],licensed:['var(--go)','Licensed: everything works'],expired:['var(--warn)','Expired: read-only']};
  const mv=(id,x,y,o=1)=>{const e=$(id);e.style.transform=`translate(${x}px,${y}px)`;e.style.opacity=o};
  $('#ld').innerHTML=S.map((_,i)=>`<button aria-label="Step ${i+1}">${i+1}</button>`).join('');
  const show=i=>{k=i;const {title:t,text:d,at,line,scene:o}=S[i],[p,fn]=at.split(':');$('#lifeText').innerHTML=`<h2>${i+1}. ${t}</h2><p class="lead">${d}</p><p>In the code: <a href="#code:${p}:${line}"><code>${fn}</code></a> in ${p}</p>`;
   mv('#pub',o.pub?390:0,0);mv('#fpg',o.fp?48:540,o.fp?166:148,o.fp?1:i<2?0:i===2?.0:0);if(i===3)mv('#fpg',48,166,1);mv('#env',[100,100,370,662][o.env||0],[208,208,120,96][o.env||0],o.env?1:0);$('#clk').style.opacity=o.clock?1:0;
   const [c,tx]=LT[o.s||'off'];$('#lamp').setAttribute('fill',c);$('#lampt').textContent=tx;$$('#ld button').forEach((b,j)=>j===i?b.setAttribute('aria-current','step'):b.removeAttribute('aria-current'));$('#lp').disabled=!i;$('#ln').disabled=i===S.length-1};
  $$('#ld button').forEach((b,i)=>b.onclick=()=>show(i));$('#lp').onclick=()=>show(k-1);$('#ln').onclick=()=>show(k+1);show(0)},
 play(){playground()},
 practice(){
  $$('.cmd').forEach(c=>{const b=document.createElement('button');b.textContent='Copy';b.onclick=async()=>{const t=$('span',c).textContent;try{await navigator.clipboard.writeText(t);b.textContent='Copied'}catch{const r=document.createRange();r.selectNodeContents($('span',c));getSelection().removeAllRanges();getSelection().addRange(r);b.textContent='Selected'}setTimeout(()=>b.textContent='Copy',1500)};c.append(b)});
    $('#breaks').innerHTML=CONTENT.breaks.map(({title:t,path:p,line:n,from:a,to:b,how,tests:f,why:w})=>`<div class="sheet" style="margin-top:14px"><h3>${t}</h3><p>In <a href="#code:${p}:${n}">${p}, line ${n}</a>, ${how||`change <code>${esc(a)}</code> to <code>${esc(b)}</code>.`}</p><details><summary>Which tests fail, and why?</summary><p><b>${f.join(', ')}</b></p><p>${w}</p></details></div>`).join('')}
};

/* labs */
const enc=new TextEncoder(),b64=s=>Uint8Array.from(atob(s),c=>c.charCodeAt(0)),hex=a=>[...a].map(x=>x.toString(16).padStart(2,'0')).join('');
function sha256(m){const K=[],H=[];let c=0;for(let n=2;c<64;n++){let p=true;for(let i=2;i*i<=n;i++)if(n%i===0){p=false;break}if(p){if(c<8)H[c]=(Math.sqrt(n)%1*2**32)|0;K[c++]=(Math.cbrt(n)%1*2**32)|0}}
  const l=m.length,b=new Uint8Array(((l+8>>6)+1)*64);b.set(m);b[l]=128;const v=new DataView(b.buffer);v.setUint32(b.length-4,l*8);const r=(x,n)=>x>>>n|x<<32-n,w=new Int32Array(64);
  for(let o=0;o<b.length;o+=64){for(let i=0;i<64;i++)w[i]=i<16?v.getInt32(o+i*4):(r(w[i-2],17)^r(w[i-2],19)^w[i-2]>>>10)+w[i-7]+(r(w[i-15],7)^r(w[i-15],18)^w[i-15]>>>3)+w[i-16];
   let [A,B,C,D,E,G,I,J]=H;for(let i=0;i<64;i++){const t=J+(r(E,6)^r(E,11)^r(E,25))+(E&G^~E&I)+K[i]+w[i]|0,u=(r(A,2)^r(A,13)^r(A,22))+(A&B^A&C^B&C)|0;J=I;I=G;G=E;E=D+t|0;D=C;C=B;B=A;A=t+u|0}
   [A,B,C,D,E,G,I,J].forEach((x,i)=>H[i]=H[i]+x|0)}
  const o=new Uint8Array(32);H.forEach((x,i)=>new DataView(o.buffer).setInt32(i*4,x));return o}
function base32(a){let s='',b=0,n=0;for(const x of a){b=b<<8|x;n+=8;while(n>=5){s+='ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'[b>>>n-5&31];n-=5}b&=(1<<n)-1}return s+(n?'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'[b<<5-n&31]:'')}
function fingerprint(salt,id){id=id.trim().toLowerCase();if(!id)return null;const h=sha256(enc.encode(salt+id)),b=base32(h);return {h:hex(h),b,f:b.slice(0,20).match(/.{5}/g).join('-')}}
const PUB=Uint8Array.from('ea4a6c63e29c520abef5507b132ec5f9954776aebebe7b92421eea691446d22c'.match(/../g),x=>parseInt(x,16));
function labs(){
  const pay=$('#pay'),orig=new TextDecoder().decode(b64(LICENCE.payload)),sig=b64(LICENCE.signature);let last=null,run=0;
  const check=async()=>{const me=++run,t=pay.value,msg=enc.encode('app license v1\n'+t);let ok,real=true;
    try{const k=await crypto.subtle.importKey('raw',PUB,{name:'Ed25519'},false,['verify']);ok=await crypto.subtle.verify({name:'Ed25519'},k,sig,msg)}catch{real=false;ok=t===orig}
    if(me!==run||!$('#seal'))return;
    $('#st1').textContent=enc.encode(t).length+' bytes';$('#st3').textContent=LICENCE.signature.slice(0,44)+'…';const s=$('#seal');s.textContent=ok?'Genuine':'Refused';s.className='stamp'+(ok?' ok':'');if(last!==null&&last!==ok){void s.offsetWidth;s.classList.add('hit')}last=ok;
    $('#st4').textContent=ok?'The bytes are exactly what the seller signed.':'The bytes changed, so the signature doesn\'t fit. Verify returns ErrSignature.';
    $('#how').textContent=real?'Your browser is doing the real Ed25519 check.':'This browser has no Ed25519, so the lab compares your text with the original. For this file the answer is the same.'};
  pay.value=orig;pay.oninput=check;
  $$('[data-t]').forEach(b=>b.onclick=()=>{const v=pay.value;pay.value={date:()=>v.replace(/"expires_at":"(\d{4})/,(_,y)=>`"expires_at":"${+y+10}`),name:()=>v.replace(/"company":"[^"]*"/,'"company":"My Friend\'s Shop"'),space:()=>v+' ',reset:()=>orig}[b.dataset.t]();check()});check();
  const fp=()=>{const r=fingerprint($('#msalt').value,$('#mid').value);$('#f1').textContent=r?r.h:'No ID, so no fingerprint';$('#f2').textContent=r?r.b:'';$('#f3').textContent=r?r.f:''};$('#mid').oninput=$('#msalt').oninput=fp;fp();
}

/* playground */
function playground(){
  const T0=Date.UTC(2026,0,1,9),CFG={trialDays:14,readOnlyDays:14},D=n=>ymd(addDays(T0,n)),v=id=>+$(id).value;
  const at=(d,back)=>{const lk=$('#lk').value,o={enabled:true,seen:addDays(T0,d),now:addDays(T0,d-back),trialStart:T0,tampered:$('#tam').checked,build:D(v('#rel')),badSig:false,lic:null};
    if(lk!=='none'){o.lic={support:D(v('#until')),expires:lk==='sub'?D(v('#until')):'',otherPC:$('#opc').checked};o.badSig=$('#bad').checked}return evaluate(o,CFG)};
  const cls=s=>s.exportOnly?'s-ex':s.readOnly?'s-ro':s.state==='trial'?'s-trial':'s-licensed';
  const GO=[['A lifetime customer who can\'t save anything',(s,o)=>s.state==='support_expired','Give them a lifetime licence, then an app version released after its date.'],
   ['A paying customer blocked by their own clock',(s,o)=>s.state==='licensed'&&s.clockBack,'Install a licence that is still valid, then turn the clock back by two days or more.'],
   ['A trial that ends on its first day',(s,o)=>s.tampered&&o.d<14,'Somebody edited the trial record.'],
   ['Only export is left',(s,o)=>s.exportOnly,'Let a trial or a subscription end, then wait two more weeks.']];
  const got=new Set(store.get('goals',[]));
  const draw=()=>{const d=v('#day'),b=v('#back'),s=at(d,b),lk=$('#lk').value;
    $('#dayo').textContent='Day '+d;$('#backo').textContent=b===1?'1 day':b+' days';$('#relo').textContent=v('#rel');$('#lx').hidden=lk==='none';$('#untill').textContent=lk==='sub'?'Paid until day':'Covers versions released until day';$('#untilo').textContent=v('#until');
    let h='';for(let i=0;i<=120;){const c=cls(at(i,b));let j=i;while(j<=120&&cls(at(j,b))===c)j++;h+=`<rect x="${i*10}" y="0" width="${(j-i)*10}" height="84" class="${c}" style="fill:var(--s)"/>`;i=j}$('#band').innerHTML=h+`<rect x="${d*10+1}" y="0" width="8" height="84" style="fill:var(--ink);stroke:var(--sheet);stroke-width:3"/>`;
    const T={trial:'Trial',licensed:'Licensed',trial_expired:'Trial over',expired:'Subscription over',support_expired:'This app version isn\'t covered'}[s.state];
    const W=[];if(s.tampered)W.push('The seal on the trial record is broken, so the trial is over.');if(s.err==='machine')W.push('The licence names another computer, so it is ignored and the trial decides.');if(s.err==='signature')W.push('The signature doesn\'t fit, so the licence is ignored and the trial decides.');
    if(s.clockBack)W.push('The clock is more than 24 hours behind the latest time seen. Read-only until the date is right.');else if(b)W.push('The clock is behind, but by no more than a day. The app goes by the latest time it has seen.');
    if(s.state==='support_expired')W.push('The licence is still good for older versions of the app.');if(s.days!=null)W.push(s.days===0?'This is the last day.':s.days===1?'1 day left.':s.days+' days left.');
    const $v=$('#verdict');$v.className=cls(s);$v.innerHTML=`<h2>${T}</h2><p class="lead">${s.exportOnly?'Only export, backup and activation work.':s.readOnly?'The customer can look at everything but change nothing.':'Everything works.'}</p>${W.map(w=>`<p>${w}</p>`).join('')}<p class="mono" style="overflow-wrap:anywhere">state: "${s.state}", read_only: ${s.readOnly}, export_only: ${s.exportOnly}, clock_back: ${s.clockBack}</p>`;
    GO.forEach((g,i)=>g[1](s,{d})&&got.add(i));store.set('goals',[...got]);$$('#goals details').forEach((e,i)=>{e.classList.toggle('done',got.has(i));$('.tick',e).textContent=got.has(i)?'✓':''})};
  $('#goals').innerHTML=GO.map(g=>`<details><summary><span class="tick" style="display:inline-grid;margin:0 10px"></span>${g[0]}</summary><p>Hint: ${g[2]}</p></details>`).join('');
  $$('#main input,#main select').forEach(e=>e.oninput=draw);draw();
}

/* routing */
let cur=null;
function go(){
  let h=decodeURIComponent(location.hash.slice(1))||'start',code=h.match(/^code:(.+):(\d+)$/),id=h;
  if(code){const l=lessonOf(code[1]);if(!l){id='start';code=null}else id=l.id}
  const p=PAGES.find(x=>x.id===id)||PAGES[0],m=$('#main'),fresh=cur!==p.id;
  if(fresh){cur=p.id;m.innerHTML=p.lesson?lesson(p.lesson):'';if(p.lesson)wireQuiz(p.lesson);else m.append($('#v-'+p.id).content.cloneNode(true));m.append(footer(p));V[p.id]?.();document.title=p.t+' · go-licensing, line by line';$('#side').classList.remove('open');$('#menu').setAttribute('aria-expanded',false)}
  nav(p.id);$$('.ln.hit').forEach(x=>x.classList.remove('hit'));
  if(code){const st=$$('.stop').filter(s=>s.dataset.f===code[1]&&+s.dataset.a<=+code[2]).at(-1),ln=st&&$(`[data-l="${code[2]}"]`,st);if(st){mark(st);if(+code[2]>1)ln?.classList.add('hit');(+code[2]===1?st.parentElement:ln&&st.offsetHeight>innerHeight*.8?ln:st).scrollIntoView({block:+code[2]>1&&st.offsetHeight>innerHeight*.8?'center':'start',behavior:'instant'})}}
  else if(fresh){scrollTo({top:0,behavior:'instant'});m.focus({preventScroll:true})}
}
const mark=s=>{$$('.stop.on').forEach(x=>x.classList.remove('on'));s?.classList.add('on')};
addEventListener('hashchange',go);
addEventListener('keydown',e=>{if(e.ctrlKey||e.metaKey||e.altKey||e.target.closest('input,textarea,select'))return;const k=e.key.toLowerCase();if(k!=='j'&&k!=='k')return;const s=$$('.stop');if(!s.length)return;
  let i=s.findIndex(x=>x.classList.contains('on'));i=i<0?s.findIndex(x=>x.getBoundingClientRect().bottom>80):i+(k==='j'?1:-1);const t=s[Math.max(0,Math.min(s.length-1,i))];mark(t);t.scrollIntoView({block:'start'})});
$('#find').oninput=e=>{const q=e.target.value.trim().toLowerCase();if(q.length<2){$('#hits').innerHTML='';return}
  const r=DATA.symbols.filter(s=>s[0].toLowerCase().includes(q)).sort((a,b)=>a[0].length-b[0].length).slice(0,7).map(s=>[s[0],s[1],s[2]]);
  for(const f of DATA.files)for(const s of f.segs)if(r.length<12&&(s.h+' '+s.t).replace(/<[^>]+>/g,'').toLowerCase().includes(q))r.push([s.h,f.path,s.a]);
  $('#hits').innerHTML=r.map(([n,p,l])=>`<li><a href="#code:${p}:${l}">${esc(n)}<small>${p}, line ${l}</small></a></li>`).join('')||'<li style="padding:.4em .6em">Nothing found</li>'};
go();

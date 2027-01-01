const $=(s,r=document)=>r.querySelector(s), $$=(s,r=document)=>[...r.querySelectorAll(s)];
const store={get(k,d){try{return JSON.parse(localStorage.getItem('golic.'+k))??d}catch{return d}},set(k,v){try{localStorage.setItem('golic.'+k,JSON.stringify(v))}catch{}}};
const esc=s=>s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/"/g,'&quot;');
const plain=h=>h.replace(/<[^>]+>/g,'').replace(/&lt;/g,'<').replace(/&gt;/g,'>').replace(/&amp;/g,'&');
const count=(n,w)=>`${n.toLocaleString('en')} ${w}${n===1?'':'s'}`;
const F=Object.fromEntries(DATA.files.map(f=>[f.path,f]));
const LESSONS=CONTENT.lessons.map(l=>({...l,t:l.title,d:l.text,n:l.files.reduce((a,p)=>a+F[p].n,0),notes:l.files.reduce((a,p)=>a+F[p].segs.length,0)}));
const PAGES=[
 {id:'start',t:'Welcome'},{id:'problem',t:'The problem',d:'Why this project exists, told without code.'},{id:'ideas',t:'The key ideas',d:'Seven words and two labs. Try to forge a licence.'},
 {id:'map',t:'The map',d:'Which file does what, and what it is connected to.'},{id:'life',t:'The life of a licence',d:'Ten steps from a new key to a renewal.'},{id:'play',t:'The rules playground',d:'Change the situation and watch the answer change.'},
 {id:'go',t:'Just enough Go',d:'Skip this if you already know the language.'},...LESSONS.map(l=>({...l,lesson:l})),{id:'practice',t:'Try it yourself',d:'Commands, things to break, things to build.'}];
const PHASES=[['Understand','No code yet. What the project does and why.',p=>!p.lesson&&p.id!=='practice'],['Read the code','Every file, from the simplest to the busiest.',p=>p.lesson],['Do','The part you will remember.',p=>p.id==='practice']];
const lessonOf=p=>LESSONS.find(l=>l.files.includes(p));
let done=new Set(store.get('done',[]));
// build.py shortens the links in the code to <a=NUMBER CLASS>: an entry of DATA.links
const links=c=>c.replace(/<a=(\d+) (\w)>/g,(_,i,k)=>{const [p,l,sig]=DATA.links[i];return `<a class="${k}" href="#code:${p}:${l}" title="${esc(sig)}&#10;${p}, line ${l}">`});

/* security print: the curves on a banknote */
const curve=(n,f)=>{let d='';for(let i=0;i<n;i++){const a=i*2*Math.PI/n,q=f(a);d+=(i?'L':'M')+(q*Math.cos(a)).toFixed(2)+' '+(q*Math.sin(a)).toFixed(2)}return `<path d="${d}Z"/>`};
function rosette(svg,rings,petals,points){let h='';for(let k=0;k<rings;k++){const u=k/rings,ph=u*Math.PI*2.5,amp=.16*Math.sin(Math.PI*(u*1.5+.25))+.05;h+=curve(points,a=>(9+u*37)*(1+amp*Math.cos(petals*a+ph)*Math.cos(petals/2*a-ph)))}svg.innerHTML=h}
// a pattern that depends on every byte of a hash
function hashPrint(svg,b){let h='';const p=4+b[0]%9,q=3+b[1]%11;for(let k=0;k<15;k++){const u=k/15,x=b[2+k]/255,y=b[17+k]/255;h+=curve(240,a=>(8+u*36)*(1+(.05+.14*x)*Math.cos(p*a+y*6.3)+(.02+.07*y)*Math.cos(q*a-x*6.3)))}svg.innerHTML=h}
function waves(svg,n){let h='';for(let k=0;k<18;k++){let d='';for(let x=0;x<=400;x+=5){const e=Math.sin(x/400*Math.PI);d+=(x?'L':'M')+x+' '+(100+(k-8.5)*9*(.35+.65*Math.cos(x/(38+n*5)+n))+26*e*Math.sin(x/(21+n*2)+k/5)).toFixed(1)}h+=`<path d="${d}"/>`}svg.innerHTML=h}

/* light */
const setUV=on=>{document.documentElement.toggleAttribute('data-uv',on);$('#uv').setAttribute('aria-pressed',on);const t=$('#torch');if(t)t.textContent=on?'The invisible ink is glowing. Back to daylight.':'This page has invisible ink. Switch on the UV light.'};
const flipUV=()=>{const on=!document.documentElement.hasAttribute('data-uv');setUV(on);store.set('uv',on)};
setUV(store.get('uv',matchMedia('(prefers-color-scheme: dark)').matches));
$('#uv').onclick=flipUV;
const menu=on=>{$('#side').classList.toggle('open',on);$('#menu').setAttribute('aria-expanded',on);$('#menu').textContent=on?'Close':'Menu'};
$('#menu').onclick=()=>menu(!$('#side').classList.contains('open'));
rosette($('#mark'),9,8,200);

function nav(cur){
  const li=p=>{const i=PAGES.indexOf(p),d=done.has(p.id);return `<li class="${d?'done':''}"><a href="#${p.id}" ${p.id===cur?'aria-current="page"':''}><span class="num">${d?'✓':i||'·'}</span><span>${p.t}${d?'<span class="hide"> (read)</span>':''}</span></a></li>`};
  PHASES.forEach(([,,is],i)=>$('#nav'+(i+1)).innerHTML=PAGES.filter(is).map(li).join(''));
  const n=LESSONS.filter(l=>done.has(l.id)).reduce((a,l)=>a+l.n,0);
  $('#meter span').textContent=`${n.toLocaleString('en')} of ${DATA.total.toLocaleString('en')} lines read`;$('#meter i').style.width=100*n/DATA.total+'%';
}
function footer(p){
  const i=PAGES.indexOf(p),pv=PAGES[i-1],nx=PAGES[i+1],f=document.createElement('div');
  if(pv){const d=document.createElement('div');d.className='mark acts';const draw=hit=>{const r=done.has(p.id);d.innerHTML=`<button class="btn">${r?'Not finished after all':'I have read this page'}</button>${r?`<span class="stamp ok${hit?' hit':''}">Read</span>`:''}`;
    $('button',d).onclick=()=>{r?done.delete(p.id):done.add(p.id);store.set('done',[...done]);draw(!r);nav(p.id);$('button',d).focus()}};draw();f.append(d)}
  const t=document.createElement('nav');t.className='turn';t.setAttribute('aria-label','Pages');
  t.innerHTML=(pv?`<a href="#${pv.id}"><small>Back</small><b>${pv.t}</b></a>`:'')+(nx?`<a class="nx" href="#${nx.id}"><small>Next</small><b>${nx.t}</b></a>`:'');f.append(t);return f;
}

/* a lesson: the notes beside the code */
const LABEL={go:'New in Go',why:'Why it matters'};
function lesson(l){
  const row=(c,n)=>`<span class="ln" data-l="${n}"><b>${n}</b><span style="--i:${plain(c).match(/^\t*/)[0].length+1}">${links(c)||' '}</span></span>`;
  let h=`<header class="note"><svg class="waves" viewBox="0 0 400 200" preserveAspectRatio="xMidYMid slice" aria-hidden="true"></svg><h1>${l.t}</h1><p class="lead">${l.d}</p><p class="meta"><span>Lesson ${LESSONS.indexOf(l)+1} of ${LESSONS.length}</span><span>${count(l.files.length,'file')}</span><span>${count(l.n,'line')}</span><span>${count(l.notes,'note')}</span></p><span class="big" aria-hidden="true">${LESSONS.indexOf(l)+1}</span></header>`;
  if(l.files.length>1)h+=`<nav class="chips" aria-label="Files in this lesson">${l.files.map(p=>`<a class="btn small mono" href="#code:${p}:1">${p.split('/').pop()}</a>`).join('')}</nav>`;
  for(const p of l.files){const f=F[p];h+=`<div class="file"><div class="fhead"><h2>${p}</h2><span class="len">${count(f.n,'line')}</span><span class="at">${count(f.segs.length,'note')}</span><button data-go="-1" aria-label="Previous note">↑</button><button data-go="1" aria-label="Next note">↓</button><i class="bar"></i></div>`;
    f.segs.forEach((s,i)=>{h+=`<article class="stop" data-f="${p}" data-a="${s.a}" data-i="${i+1}"><div class="say"><h3>${esc(s.h)}</h3><p>${s.t}</p>${s.x.map(([k,t])=>`<div class="aside ${k}"><b class="k">${LABEL[k]}</b>${t}</div>`).join('')}</div><pre class="code">${s.c.map((c,i)=>row(c,s.a+i)).join('')}</pre></article>`});
    h+='</div>'}
  return h+`<section class="sheet"><h2>Check yourself</h2>${l.quiz.map((q,i)=>`<div class="q" data-q="${i}"><h3>${esc(q.q)}</h3>${q.options.map((o,j)=>`<button class="opt" data-k="${'ABC'[j]}">${esc(o)}</button>`).join('')}<p role="status"></p></div>`).join('')}</section>`;
}
let stops=[],now=-1,hold=0;
function setNow(i){
  if(i===now)return;stops[now]?.classList.remove('on');now=i;const s=stops[i];if(!s)return;s.classList.add('on');
  const f=s.parentElement,n=F[s.dataset.f].segs.length;$('.at',f).textContent=`Note ${s.dataset.i} of ${n}`;$('.bar',f).style.width=100*s.dataset.i/n+'%';
  store.set('last',{id:cur,at:`#code:${s.dataset.f}:${s.dataset.a}`});
}
function step(d){const i=now<0?0:Math.max(0,Math.min(stops.length-1,now+d));if(!stops[i])return;hold=Date.now()+900;setNow(i);stops[i].scrollIntoView({block:'start'})}
let tick=0;
addEventListener('scroll',()=>{if(tick||!stops.length||Date.now()<hold)return;tick=requestAnimationFrame(()=>{tick=0;const y=innerWidth<=980?190:130;setNow(stops.findLastIndex(s=>s.getBoundingClientRect().top<y))})},{passive:true});
addEventListener('scrollend',()=>{hold=0});
// a word in a note shows the same word in the code beside it
function wireWords(){
  const clear=()=>{CSS.highlights.delete('word');$$('.lit').forEach(x=>x.classList.remove('lit'))};
  const find=c=>{const w=c.textContent.replace(/\(\)$/,''),out=[];if(w.length<2)return out;
    for(const ln of $$('.ln>span',c.closest('.stop'))){const t=ln.textContent;for(let i=t.indexOf(w);i>=0;i=t.indexOf(w,i+w.length)){
      if(/\w/.test(t[i-1]||'')&&/\w/.test(w[0])||/\w/.test(t[i+w.length]||'')&&/\w/.test(w.at(-1)))continue;
      const r=new Range();let n=0;const it=document.createTreeWalker(ln,4);for(let x;x=it.nextNode();n+=x.length){if(i>=n&&i<n+x.length)r.setStart(x,i-n);if(i+w.length>n&&i+w.length<=n+x.length){r.setEnd(x,i+w.length-n);break}}out.push(r)}}return out};
  if(!window.Highlight||!CSS.highlights)return;
  for(const c of $$('.say code'))if(find(c).length){c.classList.add('can-find');c.tabIndex=0;const show=()=>{clear();c.classList.add('lit');CSS.highlights.set('word',new Highlight(...find(c)))};c.onpointerenter=c.onfocus=c.onclick=show;c.onpointerleave=c.onblur=clear}
}
function wireLesson(l){
  waves($('.waves'),LESSONS.indexOf(l)+1);stops=$$('.stop');wireWords();
  $$('[data-go]').forEach(b=>b.onclick=()=>{const own=stops.findIndex(s=>s.parentElement===b.closest('.file'));if(stops[now]?.parentElement!==b.closest('.file')){hold=Date.now()+900;setNow(own);stops[own].scrollIntoView({block:'start'})}else step(+b.dataset.go)});
  $$('.q').forEach(el=>{const q=l.quiz[el.dataset.q],os=$$('.opt',el);os.forEach((b,j)=>b.onclick=()=>{os.forEach(x=>x.classList.remove('right','wrong'));const ok=j===q.answer;b.classList.add(ok?'right':'wrong');$('p',el).textContent=ok?'Right. '+q.why:'Not quite. Try another answer.'})});
}

let leave=()=>{};  // stops what the page before had running
const V={
 start(){
  rosette($('#hero'),30,12,360);$('#secret').textContent='Verify before you trust. '.repeat(90);setUV(document.documentElement.hasAttribute('data-uv'));$('#torch').onclick=flipUV;
  const c=$('#cert');c.onpointermove=e=>{const r=c.getBoundingClientRect(),x=e.clientX-r.left,y=e.clientY-r.top,s=$('#secret').style,a=8*Math.PI/180,dx=x-r.width/2,dy=y-r.height/2;
   $('#beam').style.setProperty('--x',x+'px');$('#beam').style.setProperty('--y',y+'px');s.setProperty('--x',r.width/2+(dx*Math.cos(a)-dy*Math.sin(a))/1.25+'px');s.setProperty('--y',r.height/2+(dx*Math.sin(a)+dy*Math.cos(a))/1.25+'px')};
  const last=store.get('last',null),p=last&&PAGES.find(x=>x.id===last.id);
  $('#begin').innerHTML=p&&p.id!=='start'?`<a class="btn main" href="${esc(last.at)}">Continue: ${p.t}</a><a class="btn" href="#problem">Start again</a>`:'<a class="btn main" href="#problem">Start with the problem</a><a class="btn" href="#read1">Go straight to the code</a>';
  $('#route').innerHTML=PHASES.map(([t,d,is])=>`<div class="phase"><h3>${t}<small>${d}</small></h3><ol class="route">${PAGES.filter(x=>x.id!=='start'&&is(x)).map(x=>{const i=PAGES.indexOf(x),r=done.has(x.id);return `<li><a href="#${x.id}" class="${r?'done':''}"><span class="n">${i}</span><b>${x.t}</b><p>${x.d}${x.lesson?` ${count(x.lesson.n,'line')}.`:''}</p>${r?`<span class="stamp ok seal" style="--r:${i%3-1}">Read</span>`:''}</a></li>`}).join('')}</ol></div>`).join('')},
 ideas(){labs()},
 map(){
  const N=CONTENT.map,all=Object.values(N).flat(),J=Object.fromEntries(all.map(n=>[n.path,n.job]));let sel='status.go';
  $$('[data-n]').forEach(b=>b.innerHTML=N[b.dataset.n].map(({path:p,text:d})=>`<button class="node" data-p="${p}" aria-pressed="false">${p.split('/').pop()}<small>${d}</small></button>`).join(''));
  const node=p=>$(`.node[data-p="${p}"]`),usedBy=p=>Object.keys(DATA.uses).filter(q=>DATA.uses[q].includes(p));
  const wires=()=>{const box=$('#map');if(!box)return;const o=box.getBoundingClientRect(),r=p=>node(p)?.getBoundingClientRect();
    const draw=(a,b,c)=>{const A=r(a),B=r(b);if(!A||!B)return'';const ax=A.left+A.width/2-o.left,bx=B.left+B.width/2-o.left,down=B.top>=A.bottom,same=Math.abs(A.top-B.top)<A.height;
      const ay=(down?A.bottom:A.top)-o.top,by=(same?B.top:down?B.top:B.bottom)-o.top,m=same?Math.min(ay,by)-26:(ay+by)/2;return `<path class="${c}" d="M${ax} ${ay}C${ax} ${m} ${bx} ${m} ${bx} ${by}"/><circle cx="${bx}" cy="${by}" r="4" fill="var(${c==='out'?'--info':'--print2'})"/>`};
    $('#wires').innerHTML=usedBy(sel).map(p=>draw(p,sel,'from')).join('')+DATA.uses[sel].map(p=>draw(sel,p,'out')).join('')};
  const pick=p=>{sel=p;const u=DATA.uses[p],b=usedBy(p),l=lessonOf(p),list=(a,none)=>a.length?`<ul>${a.map(q=>`<li><a class="mono" href="#code:${q}:1">${q}</a></li>`).join('')}</ul>`:`<p class="quiet">${none}</p>`;
   $$('.node').forEach(n=>{n.setAttribute('aria-pressed',n.dataset.p===p);n.classList.toggle('out',u.includes(n.dataset.p));n.classList.toggle('from',b.includes(n.dataset.p))});
   $('#job').innerHTML=`<h3 class="mono">${p}</h3><p>${J[p]}</p><p><a href="#code:${p}:1">Read it line by line</a> in lesson ${LESSONS.indexOf(l)+1}, ${l.t}.</p><div class="uses"><div><h4>It uses</h4>${list(u,'Nothing else from this project.')}</div><div class="from"><h4>It is used by</h4>${list(b,'No other file here. The app or the seller’s tool calls it.')}</div></div>`;wires()};
  $$('.node').forEach(n=>n.onclick=()=>pick(n.dataset.p));pick(sel);document.fonts.ready.then(wires);addEventListener('resize',wires);leave=()=>removeEventListener('resize',wires)},
 life(){
  const S=CONTENT.life;
  const key=(x,y,c,t)=>`<g transform="translate(${x} ${y})"><circle r="13" fill="none" stroke="${c}" stroke-width="6"/><path d="M13 0H56M43 0V12M53 0V15" stroke="${c}" stroke-width="6" fill="none"/><text x="-14" y="38" font-size="15">${t}</text></g>`;
  $('#scene').innerHTML=`<rect x="20" y="30" width="290" height="270" rx="16" fill="var(--well)" stroke="var(--line)" stroke-width="2"/><text x="42" y="66" font-size="20" font-weight="700">The seller</text>${key(66,112,'var(--stamp)','Private key')}
   <g class="mv" id="pub">${key(186,112,'var(--go)','Public key')}</g>
   <rect x="500" y="30" width="380" height="230" rx="14" fill="var(--well)" stroke="var(--ink)" stroke-width="3"/><path d="M640 260l-14 36h128l-14-36" fill="var(--well)" stroke="var(--ink)" stroke-width="3"/><text x="524" y="66" font-size="20" font-weight="700">The customer’s computer</text>
   <rect x="524" y="196" width="332" height="44" rx="9" id="lamp"/><text x="690" y="225" text-anchor="middle" font-size="19" font-weight="700" id="lampt" style="fill:var(--sheet)"></text>
   <g class="fade" id="clk" transform="translate(828 122)"><circle r="21" fill="var(--sheet)" stroke="var(--info)" stroke-width="4"/><path d="M0-12V0L9 6" stroke="var(--info)" stroke-width="4" fill="none"/><text y="42" text-anchor="middle" font-size="14">Latest time</text></g>
   <g class="mv" id="fpg"><rect width="226" height="32" rx="8" fill="var(--sheet)" stroke="var(--info)" stroke-width="2"/><text class="m" x="113" y="21" text-anchor="middle" font-size="13">STJBU-4Z5V3-HHQEK-GJPY7</text></g>
   <g class="mv" id="env"><rect width="128" height="80" rx="8" fill="var(--sheet)" stroke="var(--ink)" stroke-width="2.5"/><path d="M12 18H88M12 32H74M12 46H62" stroke="var(--mute)" stroke-width="4"/><circle cx="102" cy="56" r="15" fill="none" stroke="var(--stamp)" stroke-width="4"/><path d="M95 56l5 6 9-11" stroke="var(--stamp)" stroke-width="3.5" fill="none"/></g>`;
  let k=0,timer=0;const LT={off:['var(--mute)','Not started yet'],trial:['var(--info)','Trial: everything works'],licensed:['var(--go)','Licensed: everything works'],expired:['var(--warn)','Expired: read-only']};
  const mv=(id,x,y,o=1)=>{const e=$(id);e.style.transform=`translate(${x}px,${y}px)`;e.style.opacity=o};
  $('#ld').innerHTML=S.map((s,i)=>`<li><button><span class="num">${i+1}</span>${s.title}</button></li>`).join('');
  const show=i=>{k=Math.max(0,Math.min(S.length-1,i));i=k;const {title:t,text:d,at,line,scene:o}=S[i],[p,fn]=at.split(':');$('#lifeText').innerHTML=`<h2>${i+1}. ${t}</h2><p class="lead">${d}</p><p>In the code: <a href="#code:${p}:${line}"><code>${fn}</code></a> in ${p}</p>`;
   mv('#pub',o.pub?390:0,0);mv('#fpg',o.fp?48:540,o.fp?166:148,o.fp?1:0);mv('#env',[100,100,370,662][o.env||0],[208,208,120,96][o.env||0],o.env?1:0);$('#clk').style.opacity=o.clock?1:0;
   const [c,tx]=LT[o.s||'off'];$('#lamp').setAttribute('fill',c);$('#lampt').textContent=tx;$$('#ld button').forEach((b,j)=>{b.classList.toggle('past',j<i);j===i?b.setAttribute('aria-current','step'):b.removeAttribute('aria-current')});$('#lp').disabled=!i;$('#ln').disabled=i===S.length-1};
  const play=on=>{clearInterval(timer);timer=0;$('#la').setAttribute('aria-pressed',on);$('#la').textContent=on?'Pause':'Play';if(on){if(k===S.length-1)show(0);timer=setInterval(()=>{show(k+1);if(k===S.length-1)play(false)},4500)}};
  const user=i=>{play(false);show(i)},keys=e=>{if(e.ctrlKey||e.metaKey||e.altKey||$('#find').open)return;if(e.key==='ArrowRight')user(k+1);if(e.key==='ArrowLeft')user(k-1)};
  $$('#ld button').forEach((b,i)=>b.onclick=()=>user(i));$('#lp').onclick=()=>user(k-1);$('#ln').onclick=()=>user(k+1);$('#la').onclick=()=>play(!timer);addEventListener('keydown',keys);leave=()=>{play(false);removeEventListener('keydown',keys)};show(0)},
 play(){playground()},
 practice(){
  $$('.cmd').forEach(c=>{const b=document.createElement('button');b.textContent='Copy';b.onclick=async()=>{const t=$('span',c).textContent;try{await navigator.clipboard.writeText(t);b.textContent='Copied'}catch{const r=document.createRange();r.selectNodeContents($('span',c));getSelection().removeAllRanges();getSelection().addRange(r);b.textContent='Selected'}setTimeout(()=>b.textContent='Copy',1500)};c.append(b)});
  const tried=new Set(store.get('tried',[])),words=s=>esc(s).replace(/`([^`]+)`/g,'<code>$1</code>');
  $('#breaks').innerHTML=CONTENT.breaks.map(({title:t,path:p,line:n,del,add,how,tests:f,why:w})=>`<div class="sheet try" data-t="${esc(t)}"><label class="ck"><input type="checkbox"><span>${t}</span></label><p>In <a href="#code:${p}:${n}">${p}, line ${n}</a>. ${how?words(how):''}</p><div class="diff">${del.map(x=>`<div class="del">${esc(x)}</div>`).join('')}${add.map(x=>`<div class="add">${esc(x)}</div>`).join('')}</div><details><summary>Which tests fail, and why?</summary><p><b>${f.join(', ')}</b></p><p>${w}</p></details></div>`).join('');
  $$('.try').forEach(e=>{const t=e.dataset.t,i=$('input',e);i.checked=tried.has(t);const d=()=>e.classList.toggle('ok',i.checked);d();i.onchange=()=>{i.checked?tried.add(t):tried.delete(t);store.set('tried',[...tried]);d()}})}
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
  const pay=$('#pay'),orig=new TextDecoder().decode(b64(LICENCE.payload)),sig=b64(LICENCE.signature),hash=t=>sha256(enc.encode('app license v1\n'+t));let last=null,run=0;
  hashPrint($('#p1'),hash(orig));
  const check=async()=>{const me=++run,t=pay.value,msg=enc.encode('app license v1\n'+t);let ok,real=true;
    try{const k=await crypto.subtle.importKey('raw',PUB,{name:'Ed25519'},false,['verify']);ok=await crypto.subtle.verify({name:'Ed25519'},k,sig,msg)}catch{real=false;ok=t===orig}
    if(me!==run||!$('#seal'))return;
    hashPrint($('#p2'),hash(t));$('#p2f').classList.toggle('bad',!ok);
    $('#st1').textContent=enc.encode(t).length+' bytes';$('#st3').textContent=LICENCE.signature.slice(0,44)+'…';const s=$('#seal');s.textContent=ok?'Genuine':'Refused';s.className='stamp'+(ok?' ok':'');if(last!==null&&last!==ok){void s.offsetWidth;s.classList.add('hit')}last=ok;
    $('#st4').textContent=ok?'The bytes are exactly what the seller signed.':'The bytes changed, so the signature doesn\'t fit. Verify returns ErrSignature.';
    $('#how').textContent=real?'Your browser is doing the real Ed25519 check.':'This browser has no Ed25519, so the lab compares your text with the original. For this file the answer is the same.'};
  pay.value=orig;pay.oninput=check;
  $$('[data-t]').forEach(b=>b.onclick=()=>{const v=pay.value;pay.value={date:()=>v.replace(/"expires_at":"(\d{4})/,(_,y)=>`"expires_at":"${+y+10}`),name:()=>v.replace(/"company":"[^"]*"/,'"company":"My Friend\'s Shop"'),space:()=>v+' ',reset:()=>orig}[b.dataset.t]();check()});check();
  const fp=()=>{const r=fingerprint($('#msalt').value,$('#mid').value);$('#f1').textContent=r?r.h:'No ID, so no fingerprint';$('#f2').textContent=r?r.b:'';$('#f3').textContent=r?r.f:''};$('#mid').oninput=$('#msalt').oninput=fp;fp();
}

/* playground */
function playground(){
  const T0=Date.UTC(2026,0,1,9),CFG={trialDays:14,readOnlyDays:14},END=120,D=n=>ymd(addDays(T0,n)),v=id=>+$(id).value,pc=d=>(d+.5)*100/(END+1)+'%';
  const at=(d,back)=>{const lk=$('#lk').value,o={enabled:true,seen:addDays(T0,d),now:addDays(T0,d-back),trialStart:T0,tampered:$('#tam').checked,build:D(v('#rel')),badSig:false,lic:null};
    if(lk!=='none'){o.lic={support:D(v('#until')),expires:lk==='sub'?D(v('#until')):'',otherPC:$('#opc').checked};o.badSig=$('#bad').checked}return evaluate(o,CFG)};
  const cls=s=>s.exportOnly?'s-ex':s.readOnly?'s-ro':s.state==='trial'?'s-trial':'s-licensed',WORD={'s-ex':'Export only','s-ro':'Read-only','s-trial':'Trial','s-licensed':'Licensed'};
  const NEW={lk:'none',day:6,until:60,back:0,rel:0,opc:false,bad:false,tam:false};
  const SETS=[['A new customer',{}],['They paid for two months',{lk:'sub',day:40}],['They forgot to renew',{lk:'sub',day:66}],['They installed a newer version',{lk:'life',day:80,until:30,rel:70}],['They turned the clock back',{day:12,back:10}],['They copied a friend’s licence',{lk:'sub',day:20,opc:true}]];
  const GO=[['A lifetime customer who can\'t save anything',s=>s.state==='support_expired','Give them a lifetime licence, then an app version released after its date.'],
   ['A paying customer blocked by their own clock',s=>s.state==='licensed'&&s.clockBack,'Install a licence that is still valid, then turn the clock back by two days or more.'],
   ['A trial that ends on its first day',(s,d)=>s.tampered&&d<14,'Somebody edited the trial record.'],
   ['Only export is left',s=>s.exportOnly,'Let a trial or a subscription end, then wait two more weeks.']];
  const got=new Set(store.get('goals',[]));
  // the same questions in the same order as status.go
  const reasons=(s,back,lk)=>{const r=[],q=(t,a,to)=>r.push([t,a,to]),E='#code:status.go:Product.Evaluate',e='#code:status.go:Product.evaluate';
    q('Is the clock more than a day behind?',s.clockBack?'Yes: read-only':'No',E);q('Is there a licence?',lk==='none'?'No':'Yes',e);
    if(lk!=='none')q('Is it genuine, and for this computer?',s.err==='signature'?'Not genuine':s.err==='machine'?'Another computer':'Yes','#code:status.go:Product.matches');
    if(lk!=='none'&&!s.err){q('Is its last day over?',s.state==='expired'?'Yes':lk==='life'?'It has none':'No',e);if(s.state!=='expired')q('Is the app newer than it covers?',s.state==='support_expired'?'Yes':'No',e)}
    else{q('Did somebody edit the trial record?',s.tampered?'Yes':'No',e);if(!s.tampered)q('Are the 14 trial days over?',s.state==='trial'?'No':'Yes',e)}
    if(s.state==='expired'||s.state==='trial_expired'&&!s.tampered)q('Read-only for 14 days already?',s.exportOnly?'Yes: export only':'No','#code:status.go:Product.exportStage');return r};
  const draw=()=>{const d=v('#day'),b=v('#back'),s=at(d,b),lk=$('#lk').value;
    $('#backo').textContent=count(b,'day');$('#relo').textContent=v('#rel');$('#lx').hidden=lk==='none';$('#untill').textContent=lk==='sub'?'Paid until day':'Covers versions released until day';$('#untilo').textContent=v('#until');$('#day').setAttribute('aria-valuetext',`Day ${d}`);
    let h='';for(let i=0;i<=END;){const c=cls(at(i,b));let j=i;while(j<=END&&cls(at(j,b))===c)j++;h+=`<div class="seg ${c}${j>END?' last':''}" style="width:${(j-i)*100/(END+1)}%">${(j-i)/(END+1)*$('#band').clientWidth>92?WORD[c]:''}</div>`;i=j}$('#band').innerHTML=h+`<div id="needle" style="left:${pc(d)}"><b>Day ${d}</b></div>`;
    const fl=[];if(lk==='none'||s.err)fl.push([14,'Trial ends']);else fl.push([v('#until'),lk==='sub'?'Last paid day':'Covers versions until here']);if(lk==='life'&&!s.err&&Math.abs(v('#rel')-v('#until'))>26)fl.push([v('#rel'),'App released']);
    $('#flags').innerHTML=fl.map(([x,t])=>`<span style="left:clamp(${t.length*.28}em,${pc(x)},calc(100% - ${t.length*.28}em))">${t}</span>`).join('');
    const T={trial:'Trial',licensed:'Licensed',trial_expired:'Trial over',expired:'Subscription over',support_expired:'This app version isn\'t covered'}[s.state];
    const W=[];if(s.tampered)W.push('The seal on the trial record is broken, so the trial is over.');if(s.err==='machine')W.push('The licence names another computer, so it is ignored and the trial decides.');if(s.err==='signature')W.push('The signature doesn\'t fit, so the licence is ignored and the trial decides.');
    if(s.clockBack)W.push('The clock is more than 24 hours behind the latest time seen. Read-only until the date is right.');else if(b)W.push('The clock is behind, but by no more than a day. The app goes by the latest time it has seen.');
    if(s.state==='support_expired')W.push('The licence is still good for older versions of the app.');if(s.days!=null)W.push(s.days===0?'This is the last day.':count(s.days,'day')+' left.');
    const $v=$('#verdict');$v.className=cls(s);$v.innerHTML=`<h2>${T}</h2><p class="lead">${s.exportOnly?'Only export, backup and activation work.':s.readOnly?'The customer can look at everything but change nothing.':'Everything works.'}</p>${W.map(w=>`<p>${w}</p>`).join('')}`;
    $('#can').innerHTML=[['Look at the data',!s.exportOnly],['Add and change data',!s.readOnly],['Export and back up',true],['Enter a new licence',true]].map(([t,y])=>`<li><b class="${y?'y':'n'}" aria-label="${y?'Yes':'No'}">${y?'✓':'✗'}</b>${t}</li>`).join('');
    $('#why').innerHTML=reasons(s,b,lk).map(([t,a,to])=>`<li><a href="${to}">${t}</a><b>${a}</b></li>`).join('')+`<li class="end"><span class="mono">state: "${s.state}", read_only: ${s.readOnly}, export_only: ${s.exportOnly}, clock_back: ${s.clockBack}</span></li>`;
    GO.forEach((g,i)=>g[1](s,d)&&got.add(i));store.set('goals',[...got]);$$('#goals details').forEach((e,i)=>{e.classList.toggle('done',got.has(i));$('.tick',e).textContent=got.has(i)?'✓':''})};
  const load=o=>{for(const [k,x] of Object.entries({...NEW,...o}))typeof x==='boolean'?$('#'+k).checked=x:$('#'+k).value=x;draw()};
  $('#sets').innerHTML=SETS.map(([t])=>`<button class="btn small">${t}</button>`).join('');$$('#sets button').forEach((b,i)=>b.onclick=()=>load(SETS[i][1]));
  const band=$('#band'),drag=e=>{const r=band.getBoundingClientRect();$('#day').value=Math.max(0,Math.min(END,Math.floor((e.clientX-r.left)/r.width*(END+1))));draw()};
  band.onpointerdown=e=>{band.setPointerCapture(e.pointerId);drag(e)};band.onpointermove=e=>band.hasPointerCapture(e.pointerId)&&drag(e);
  $('#day').onfocus=()=>band.classList.add('focus');$('#day').onblur=()=>band.classList.remove('focus');
  $('#goals').innerHTML=GO.map(g=>`<details><summary><span class="tick"></span>${g[0]}</summary><p>Hint: ${g[2]}</p></details>`).join('');
  $$('#main input,#main select').forEach(e=>e.oninput=draw);draw();
}

/* find */
const dlg=$('#find'),box=$('input',dlg);let pickd=0;
const ITEMS=[...PAGES.map(p=>({k:'Page',t:p.t,s:p.d||'',h:'#'+p.id})),...DATA.symbols.map(([n,p,l])=>({k:/_test\.go$/.test(p)?'Test':'Code',t:n,s:`${p}, line ${l}`,h:`#code:${p}:${l}`})),...DATA.files.flatMap(f=>f.segs.map(s=>({k:'Note',t:s.h,s:`${f.path}, line ${s.a}`,x:plain(s.t+' '+s.x.map(x=>x[1]).join(' ')).toLowerCase(),h:`#code:${f.path}:${s.a}`})))];
function search(){
  const q=box.value.trim().toLowerCase(),rank=i=>{const t=i.t.toLowerCase(),e=t.split('.').at(-1);return !q?(i.k==='Page'?0:9):t===q||e===q?0:t.startsWith(q)||e.startsWith(q)?1:t.includes(q)?2:i.x?.includes(q)?4:9};
  const r=ITEMS.map(i=>[rank(i)+(i.k==='Test'?.5:0),i]).filter(x=>x[0]<9).sort((a,b)=>a[0]-b[0]||(q?a[1].t.length-b[1].t.length:0)).slice(0,q?40:99);pickd=0;
  $('#hits').innerHTML=r.map(([,i],n)=>`<a role="option" id="hit${n}" href="${i.h}" tabindex="-1" aria-selected="${!n}"><span class="kind">${i.k}</span><b>${esc(i.t)}</b><small>${esc(i.k==='Page'?'':i.s)}</small></a>`).join('')||'<p class="none">Nothing found. Try one word, such as “clock”.</p>';
  $('#hits').scrollTop=0;box.setAttribute('aria-activedescendant',r.length?'hit0':'')}
const openFind=()=>{menu(false);box.value='';search();dlg.showModal();box.focus()};
$('#open').onclick=$('#open2').onclick=openFind;box.oninput=search;
box.onkeydown=e=>{const a=$$('#hits a');if(e.key==='Enter'){e.preventDefault();a[pickd]?.click()}if(!/^Arrow(Up|Down)$/.test(e.key)||!a.length)return;e.preventDefault();a[pickd].setAttribute('aria-selected',false);pickd=(pickd+(e.key==='ArrowDown'?1:-1)+a.length)%a.length;a[pickd].setAttribute('aria-selected',true);a[pickd].scrollIntoView({block:'nearest'});box.setAttribute('aria-activedescendant','hit'+pickd)};
dlg.onclick=e=>{const a=e.target.closest('a');if(a||e.target===dlg)dlg.close();if(a&&a.hash===location.hash)go()};

/* routing */
let cur=null;
function go(){
  let h='start';try{h=decodeURIComponent(location.hash.slice(1))||h}catch{}
  let code=h.match(/^code:(.+):(\d+)$/),id=h;
  if(code){const l=lessonOf(code[1]);if(!l){id='start';code=null}else id=l.id}
  const p=PAGES.find(x=>x.id===id)||PAGES[0],m=$('#main'),fresh=cur!==p.id;
  if(fresh){leave();leave=()=>{};cur=p.id;stops=[];now=-1;m.className=p.lesson?'':'page';m.innerHTML=p.lesson?lesson(p.lesson):'';if(p.lesson)wireLesson(p.lesson);else m.append($('#v-'+p.id).content.cloneNode(true));m.append(footer(p));V[p.id]?.();document.title=p.t+' · go-licensing, line by line';if(p.id!=='start')store.set('last',{id:p.id,at:'#'+p.id})}
  menu(false);nav(p.id);$$('.ln.hit').forEach(x=>x.classList.remove('hit'));
  if(code){const n=+code[2],i=stops.findLastIndex(s=>s.dataset.f===code[1]&&+s.dataset.a<=n),st=stops[i],ln=st&&$(`[data-l="${n}"]`,st);if(!st)return;
    hold=Date.now()+300;setNow(i);if(n>1)ln?.classList.add('hit');const far=ln&&n>1&&st.offsetHeight>innerHeight*.6;(n===1?st.parentElement:far?ln:st).scrollIntoView({block:far?'center':'start',behavior:'instant'});
    if(fresh)m.focus({preventScroll:true})}
  else if(fresh){scrollTo({top:0,behavior:'instant'});m.focus({preventScroll:true})}
}
addEventListener('hashchange',go);
addEventListener('keydown',e=>{const k=e.key.toLowerCase();if(k==='k'&&(e.ctrlKey||e.metaKey)){e.preventDefault();dlg.open?dlg.close():openFind();return}
  if(e.ctrlKey||e.metaKey||e.altKey||dlg.open||e.target.closest('input,textarea,select'))return;
  if(k==='/'){e.preventDefault();openFind()}else if(k==='escape')menu(false);else if(k==='j')step(1);else if(k==='k')step(-1)});
go();

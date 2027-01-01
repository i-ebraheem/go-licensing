// The rules of status.go in JavaScript, for the playground. Times are UTC ms.
const DAY=864e5, SLACK=DAY;
const ymd=t=>new Date(t).toISOString().slice(0,10);
const addDays=(t,n)=>{const d=new Date(t);d.setUTCDate(d.getUTCDate()+n);return d.getTime()};
function evaluate(i,cfg){
  if(!i.enabled) return {state:'disabled',readOnly:false,exportOnly:false,clockBack:false,days:null,err:''};
  const back=i.seen!=null&&i.seen-i.now>SLACK;
  const now=i.seen!=null&&i.seen>i.now?i.seen:i.now;
  const s={state:'',readOnly:false,exportOnly:false,clockBack:back,days:null,err:'',tampered:false};
  const exp=since=>{if(cfg.readOnlyDays) s.exportOnly=now>=addDays(since,cfg.readOnlyDays)};
  const L=i.lic, today=ymd(now);
  if(i.badSig) s.err='signature'; else if(L&&L.otherPC) s.err='machine';
  if(L&&!s.err){
    if(L.expires&&today>L.expires){s.state='expired';s.readOnly=true;exp(addDays(Date.parse(L.expires),1))}
    else if(i.build&&i.build>L.support){s.state='support_expired';s.readOnly=true}
    else s.state='licensed';
    if(L.expires&&s.state!=='expired') s.days=Math.round((Date.parse(L.expires)-Date.parse(today))/DAY);
  }else{
    const ends=addDays(i.trialStart,cfg.trialDays);
    if(i.tampered||i.trialStart-now>SLACK){s.state='trial_expired';s.readOnly=true;s.tampered=true}
    else if(now<ends){s.state='trial';s.days=Math.ceil((ends-now)/DAY)}
    else{s.state='trial_expired';s.readOnly=true;exp(ends)}
  }
  if(back) s.readOnly=true;
  return s;
}

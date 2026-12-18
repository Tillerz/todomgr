// Pace and forecast of a todo with a progress count and a deadline, and its optional start day ("start").
// Same fake browser as page_check.js. Prints "PASS name" / "FAIL name: why" per check, exit code 1 on failure.
// Usage: node pace_check.js
'use strict';
const fs = require('fs'), path = require('path');
const web = path.join(__dirname, 'web');
const html = fs.readFileSync(path.join(web, 'index.html'), 'utf8');
const script = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]).join('\n');

// anything the page touches that is not modelled below: callable, settable, and returns itself
const stub = new Proxy(function () {}, {
  get: (t, k) => k === Symbol.toPrimitive ? () => '' : k === Symbol.iterator ? function* () {} : k === 'then' ? undefined : k === 'length' ? 0 : stub,
  set: () => true, apply: () => stub, construct: () => stub,
});
// elements keep what the page writes into them, so the drawn HTML can be checked
const els = {};
const el = sel => els[sel] || (els[sel] = new Proxy({innerHTML: '', textContent: '', value: '', hidden: false, dataset: {}}, {
  get: (t, k) => k in t ? t[k] : stub, set: (t, k, v) => { t[k] = v; return true; },
}));
const document = new Proxy({}, {get: (t, k) => k === 'querySelector' || k === 'getElementById' ? el : k === 'querySelectorAll' ? () => [] : k === 'title' ? '' : stub});
const env = {document, window: stub, navigator: stub, location: stub, localStorage: {getItem: () => null, setItem() {}, removeItem() {}},
  addEventListener() {}, setInterval() {}, setTimeout() {}, clearTimeout() {}, requestAnimationFrame() {}, fetch: () => new Promise(() => {}),
  matchMedia: () => ({matches: false, addEventListener() {}}), innerWidth: 1200, innerHeight: 800, getComputedStyle: () => stub,
  BroadcastChannel: function () { return stub; }, Notification: stub, Sortable: stub, marked: require(path.join(web, 'marked.umd.js')), console};

let failed = 0;
const check = (name, fn) => {
  let why;
  try { why = fn(); } catch (e) { why = 'error: ' + e.message + ' ' + (e.stack.split('\n')[1] || '').trim(); }
  if (why) { failed++; console.log(`FAIL ${name}: ${why}`); } else console.log('PASS ' + name);
};
const text = h => String(h).replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ');

// the page's default settings, as the program sends them (app/defaults.go)
const uiDefaults = JSON.parse(/uiDefaultsJSON = `([\s\S]*?)`/.exec(fs.readFileSync(path.join(__dirname, 'defaults.go'), 'utf8'))[1]);

const page = new Function(...Object.keys(env), 'check', 'el', 'text', 'UIDEF', script + `
;Object.assign(DEF,UIDEF);seed();
const noonOf=k=>pd(k+'T12:00').getTime();
// a writing goal like WorldEmber: 672 of 10000 words, created 30 days ago (31 days with today), due in 31 days
const mkGoal=o=>Object.assign({id:'tp',kind:'todo',status:'open',children:[],prog:{mode:'units',done:672,total:10000,unit:'words'},created:noonOf(addDays(-30)),deadline:addDays(31)},o);
const nearTo=(a,b)=>Math.abs(a-b)<1e-9;
check('pace: without a start the speed counts from the day the entry was created',()=>{const f=speedOf(mkGoal());return f&&nearTo(f.per,672/31)?'':JSON.stringify(f)});
check('pace: with a start the speed counts from the start day',()=>{const f=speedOf(mkGoal({start:addDays(-24)}));return f&&nearTo(f.per,672/25)&&dayKey(f.since)===addDays(-24)?'':JSON.stringify(f)});
check('pace: a start today counts today only',()=>{const f=speedOf(mkGoal({start:addDays(0)}));return f&&nearTo(f.per,672)?'':JSON.stringify(f)});
check('pace: a start in the future gives no speed, and the daily need counts from the start',()=>{const n=mkGoal({start:addDays(5)}),p=paceOf(n);
  return speedOf(n)===null&&p&&p.future&&p.days===27&&notYet(n)&&pace(n).includes('per day')&&pace(n).includes('from')?'':JSON.stringify(p)});
check('pace: a start after the deadline is ignored',()=>{const n=mkGoal({start:addDays(40)}),f=speedOf(n),p=paceOf(n);return startOf(n)===null&&f&&nearTo(f.per,672/31)&&!p.future&&p.days===32?'':'start used: '+JSON.stringify([f,p])});
check('pace: a bad start is ignored',()=>{const n=mkGoal({start:'soon'});return startOf(n)===null&&!notYet(n)&&nearTo(speedOf(n).per,672/31)?'':'bad start used'});
check('pace: forecast text names the start day',()=>{const n=mkGoal({start:addDays(-24)}),t=text(forecast(n));return t.includes('per day since '+pd(addDays(-24)).getDate())?'':t});
check('pace: WorldEmber case: an idle first month no longer pulls the forecast to 2028',()=>{const a=speedOf(mkGoal()),b=speedOf(mkGoal({start:addDays(-1)}));
  return b.fin<a.fin&&nearTo(b.per,336)?'':'with start '+dayKey(b.fin)+', without '+dayKey(a.fin)});
const goal=allNodes().find(n=>n.kind==='todo'&&n.prog.mode==='units'&&!isClosed(n)&&!kids(n).length&&n.prog.done<n.prog.total);
check('goals: an entry that has not started yet is not in the writing goals, and is again from its start day',()=>{
  if(!goal)return'no writing goal in the demo data';const old={d:goal.deadline,s:goal.start,st:goal.status};
  try{goal.deadline=addDays(30);goal.status='open';delete goal.start;const had=goalNodes().some(n=>n.id===goal.id);
    goal.start=addDays(3);const hid=goalNodes().some(n=>n.id===goal.id);goal.start=addDays(0);const back=goalNodes().some(n=>n.id===goal.id);
    return had&&!hid&&back?'':'without start '+had+', future start '+hid+', start today '+back}
  finally{goal.deadline=old.d;goal.status=old.st;if(old.s===undefined)delete goal.start;else goal.start=old.s}});
check('Next 7 days: a todo with a start shows only from its start day on',()=>{
  if(!goal)return'no writing goal in the demo data';const old={d:goal.deadline,s:goal.start,st:goal.status};
  try{goal.deadline=addDays(30);goal.status='open';goal.start=addDays(3);const on=weekDays().map(d=>d.items.some(([,n])=>n.id===goal.id));
    return on.join()==='false,false,true,true,true,true,true'?'':'days with the goal: '+on.join()}
  finally{goal.deadline=old.d;goal.status=old.st;if(old.s===undefined)delete goal.start;else goal.start=old.s}});
check('quick add: start: sets the start day, next to due:',()=>{const q=parseQuick('Write start:+3d due:+10d #wa');
  return q.name==='Write'&&q.props.start===addDays(3)&&q.props.deadline===addDays(10)&&!('startRaw' in q.props)?'':JSON.stringify(q)});
check('quick add: a start after the deadline, or on an idea, stays in the name',()=>{const a=parseQuick('Write due:+3d start:+5d'),b=parseQuick('? Podcast start:+3d'),c=parseQuick('Write start:never');
  return a.name==='Write start:+5d'&&!a.props.start&&b.name==='Podcast start:+3d'&&!b.props.start&&c.name==='Write start:never'&&!c.props.start?'':JSON.stringify([a,b,c])});
check('pace: a start with a time counts from its day, and is shown',()=>{const n=mkGoal({start:addDays(-24)+'T10:00'}),f=speedOf(n);
  return f&&nearTo(f.per,672/25)&&startOf(n)&&paceOf(n).startKey===addDays(-24)?'':JSON.stringify(f)});
check('pace: the start must not be later than the deadline, also on the same day',()=>{
  const d=addDays(10),a=mkGoal({deadline:d+'T19:00',start:d+'T20:00'}),b=mkGoal({deadline:d+'T19:00',start:d+'T18:00'}),c=mkGoal({deadline:d,start:d+'T20:00'});
  return startOf(a)===null&&startOf(b)&&startOf(c)?'':'same day: '+[startOf(a),startOf(b),startOf(c)]});
check('quick add: start: with a time, and a start later on the day of the deadline',()=>{const a=parseQuick('Write start:+3d/10:00 due:+10d'),b=parseQuick('Write due:+3d at:09:00 start:+3d/10:00'),c=parseQuick('Write start:+3d/25:00');
  return a.props.start===addDays(3)+'T10:00'&&a.name==='Write'&&!b.props.start&&b.name==='Write start:+3d/10:00'&&!c.props.start&&c.name==='Write start:+3d/25:00'?'':JSON.stringify([a,b,c])});
check('quick add: at: takes a real time of day',()=>{const a=parseQuick('Call at:25:00'),b=parseQuick('Call at:9:60'),c=parseQuick('Call due:+1d at:9:05');
  return a.name==='Call at:25:00'&&!a.props.deadline&&b.name==='Call at:9:60'&&!b.props.deadline&&c.name==='Call'&&c.props.deadline===addDays(1)+'T09:05'?'':JSON.stringify([a,b,c])});
check('detail: a todo with a progress count has a Start field, and it keeps the value',()=>{
  if(!goal)return'no writing goal in the demo data';const old=goal.start;
  try{goal.start=addDays(2);ui.panel=true;ui.sel=goal.id;ui.prevFor=null;renderDetail();const h=el('#detail').innerHTML;
    return h.includes('data-f="start-d"')&&h.includes('data-f="start-t"')&&h.includes('value="'+addDays(2)+'"')?'':'no Start date and time fields'}
  finally{if(old===undefined)delete goal.start;else goal.start=old;ui.sel=null}});
`);
page(...Object.values(env), check, el, text, uiDefaults);
process.exit(failed ? 1 : 0);

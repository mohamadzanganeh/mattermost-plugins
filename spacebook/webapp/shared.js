export const ID = 'com.github.mohamadzanganeh.spacebook';
const React=window.React;
const h=React.createElement;
export const fa = value => String(value).replace(/[0-9]/g, n => '۰۱۲۳۴۵۶۷۸۹'[Number(n)]);
const tehranParts = date => Object.fromEntries(new Intl.DateTimeFormat('en-CA', {timeZone:'Asia/Tehran', year:'numeric', month:'2-digit', day:'2-digit'}).formatToParts(date).map(x => [x.type,x.value]));
export const isoDay = date => { const p=tehranParts(date); return `${p.year}-${p.month}-${p.day}`; };
const parseDay = value => { const [y,m,d]=value.split('-').map(Number); return new Date(Date.UTC(y,m-1,d,12)); };
export const shiftDay = (value, amount) => { const d=parseDay(value); d.setUTCDate(d.getUTCDate()+amount); return isoDay(d); };
export const displayDate = value => new Intl.DateTimeFormat('fa-IR-u-ca-persian', {timeZone:'Asia/Tehran', weekday:'long', month:'long', day:'numeric'}).format(parseDay(value));
export const displayStamp = value => new Intl.DateTimeFormat('fa-IR', {timeZone:'Asia/Tehran', dateStyle:'medium', timeStyle:'short'}).format(new Date(value));
export const displayTime = value => new Intl.DateTimeFormat('fa-IR', {timeZone:'Asia/Tehran', hour:'2-digit', minute:'2-digit'}).format(new Date(value));
export const api = async (path, init={}) => {
  const response = await fetch(`${window.basename || ''}/plugins/${ID}/api/${path}`, {credentials:'same-origin', ...init, headers:{'X-Requested-With':'XMLHttpRequest', ...(init.headers||{})}});
  const result = await response.json().catch(()=>({}));
  if (!response.ok) throw new Error(result.error || 'درخواست انجام نشد');
  return result;
};
export const btn = (label, action, className='', disabled=false) => h('button',{type:'button',className:`cal-btn ${className}`,onClick:action,disabled},label);

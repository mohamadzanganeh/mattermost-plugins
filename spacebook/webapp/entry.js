import styleText from './style.css';
import regularFont from './fonts/Vazirmatn-Regular.ttf';
import mediumFont from './fonts/Vazirmatn-Medium.ttf';
import boldFont from './fonts/Vazirmatn-Bold.ttf';
import logo from './spacebook.svg';
import {CalendarApp} from './app.js';
import {ID} from './shared.js';
const css=styleText.replaceAll('__VAZIR_REGULAR__',regularFont).replaceAll('__VAZIR_MEDIUM__',mediumFont).replaceAll('__VAZIR_BOLD__',boldFont);
const React=window.React;
const h=React.createElement;
window.SpaceBookLogo=logo;

function Page(){
  React.useEffect(()=>{const old=document.title;document.title=window.SpaceBookDisplayName||'SpaceBook';return()=>{document.title=old;};},[]);
  return h('div',{className:'cal-host'},h(CalendarApp));
}
window.registerPlugin(ID,{initialize(registry){
  const style=document.createElement('style');style.textContent=css;document.head.appendChild(style);
  registry.registerCustomRoute('home',Page);
  const open=()=>window.open(`${window.basename||''}/plug/${ID}/home`,'_blank','noopener');
  registry.registerMainMenuAction('SpaceBook',open);
  if(registry.registerProductSwitcherMenuItem)registry.registerProductSwitcherMenuItem('SpaceBook',h('img',{src:logo,className:'cal-menu-logo',alt:''}),open);
},uninitialize(){document.querySelectorAll('style').forEach(x=>{if(x.textContent.includes('.cal-page'))x.remove();});}});

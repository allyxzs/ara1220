package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1220 — Delivery Manager</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#0b3d2a,transparent),radial-gradient(800px 500px at 110% 110%,#06382b,transparent),#05100b;color:#e6fff4}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c9f7e3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#2ee6a8,#34d399);color:#03251a}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#9adfc2;max-width:760px;line-height:1.55}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin:22px 0}
.kpi{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:22px;padding:18px;backdrop-filter:blur(14px)}
.kpi b{font-size:38px;display:block;line-height:1.05}.kpi span{color:#9adfc2;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.kpi.hero b{color:#2ee6a8;text-shadow:0 0 24px rgba(46,230,168,.55)}
.grid{display:grid;grid-template-columns:minmax(300px,1.25fr) minmax(260px,1fr);gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.timeline{position:relative;margin:8px 0 0 8px;padding-left:34px}
.timeline:before{content:"";position:absolute;left:11px;top:8px;bottom:8px;width:4px;border-radius:99px;background:linear-gradient(#2ee6a8,#0f766e)}
.stop{position:relative;display:flex;flex-wrap:wrap;gap:8px 14px;align-items:center;justify-content:space-between;padding:13px 16px;margin:0 0 12px;border-radius:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.1)}
.stop:before{content:"";position:absolute;left:-32px;top:50%;transform:translateY(-50%);width:16px;height:16px;border-radius:50%;background:#2ee6a8;box-shadow:0 0 0 5px rgba(46,230,168,.22),0 0 18px rgba(46,230,168,.8)}
.stop.pending:before{background:#fbbf24;box-shadow:0 0 0 5px rgba(251,191,36,.2),0 0 18px rgba(251,191,36,.7)}
.stop.failed:before{background:#fb7185;box-shadow:0 0 0 5px rgba(251,113,133,.2),0 0 18px rgba(251,113,133,.7)}
.stop .when{font-family:monospace;font-weight:800;color:#2ee6a8;font-size:18px}
.stop small{color:#9adfc2;display:block;margin-top:2px}
.badge{border-radius:999px;padding:5px 12px;font-size:13px;font-weight:800;background:rgba(46,230,168,.18);color:#7dffd0}
.badge.pending{background:rgba(251,191,36,.18);color:#fde68a}.badge.failed{background:rgba(251,113,133,.18);color:#fecdd3}
.badge.late{background:rgba(251,113,133,.18);color:#fecdd3}
table{width:100%;border-collapse:collapse;font-size:15px}
th,td{padding:10px 8px;text-align:left;border-bottom:1px solid rgba(255,255,255,.1);overflow-wrap:anywhere}
th{color:#9adfc2;font-size:12px;text-transform:uppercase;letter-spacing:.07em}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden;min-width:70px}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#2ee6a8,#34d399)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#04120c;color:#e6fff4;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#2ee6a8,#34d399);color:#03251a;cursor:pointer;margin-top:12px}
.note{color:#8fd3b4;font-size:14px;line-height:1.55;margin-top:18px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1220</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="kpis">
<div class="kpi hero"><span data-i18n="ontime"></span><b id="k-ontime">–</b></div>
<div class="kpi"><span data-i18n="total"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="delivered"></span><b id="k-delivered">–</b></div>
<div class="kpi"><span data-i18n="pending"></span><b id="k-pending">–</b></div>
<div class="kpi"><span data-i18n="failed"></span><b id="k-failed">–</b></div>
<div class="kpi"><span data-i18n="avgdelay"></span><b id="k-delay">–</b></div>
<div class="kpi"><span data-i18n="avgattempts"></span><b id="k-attempts">–</b></div>
</div>
<div class="grid">
<section class="card"><h2 data-i18n="timeline"></h2><div class="timeline" id="timeline"></div></section>
<section class="card"><h2 data-i18n="zones"></h2>
<table><thead><tr><th data-i18n="zoneLabel"></th><th data-i18n="total"></th><th data-i18n="delivered"></th><th data-i18n="ontime"></th><th></th></tr></thead>
<tbody id="zones"></tbody></table>
<p class="note" data-i18n="zonehint"></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="report"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Delivery Manager",subtitle:"A local delivery timeline: promised hours, statuses, attempts and on-time indicators per zone — private and offline.",timeline:"Delivery timeline",zones:"Indicators by zone",zonehint:"On-time % counts delivered orders that arrived at or before the promised hour; average delay counts early arrivals as zero.",ontime:"% on time",total:"Total",delivered:"Delivered",pending:"Pending",failed:"Failed",avgdelay:"Avg delay (h)",avgattempts:"Avg attempts",zoneLabel:"Zone",promised:"promised",deliveredat:"delivered",attempts:"attempts",stDelivered:"delivered",stPending:"pending",stFailed:"failed",onTimeBadge:"on time",lateBadge:"late",try:"Report your deliveries",tryhint:"Paste JSON like the example ({\"deliveries\":[{\"id\":\"D-1\",\"zone\":\"North\",\"status\":\"delivered\",\"promisedHour\":9,\"deliveredHour\":8.5,\"attempts\":1}]}) and generate the report locally.",report:"Generate report",limits:"Honest limits: this organizes delivery data you provide, locally. It does not track deliveries in real time and does not replace a carrier system.",ok:"Report updated.",err:"Invalid JSON or deliveries."},
pt:{title:"Gestor de Entregas",subtitle:"Linha do tempo local de entregas: horários prometidos, status, tentativas e indicadores de pontualidade por zona — privado e offline.",timeline:"Linha do tempo de entregas",zones:"Indicadores por zona",zonehint:"O % no prazo conta entregues até o horário prometido; o atraso médio conta chegadas adiantadas como zero.",ontime:"% no prazo",total:"Total",delivered:"Entregues",pending:"Pendentes",failed:"Falhas",avgdelay:"Atraso médio (h)",avgattempts:"Tentativas médias",zoneLabel:"Zona",promised:"prometido",deliveredat:"entregue",attempts:"tentativas",stDelivered:"entregue",stPending:"pendente",stFailed:"falha",onTimeBadge:"no prazo",lateBadge:"atrasada",try:"Relate suas entregas",tryhint:"Cole JSON como o exemplo ({\"deliveries\":[{\"id\":\"D-1\",\"zone\":\"North\",\"status\":\"delivered\",\"promisedHour\":9,\"deliveredHour\":8.5,\"attempts\":1}]}) e gere o relatório localmente.",report:"Gerar relatório",limits:"Limites honestos: organiza localmente os dados de entrega que você fornece. Não rastreia entregas em tempo real nem substitui um sistema de transportadora.",ok:"Relatório atualizado.",err:"JSON ou entregas inválidos."},
es:{title:"Gestor de Entregas",subtitle:"Línea de tiempo local de entregas: horarios prometidos, estados, intentos e indicadores de puntualidad por zona — privado y sin conexión.",timeline:"Línea de tiempo de entregas",zones:"Indicadores por zona",zonehint:"El % a tiempo cuenta entregadas hasta la hora prometida; el retraso medio cuenta las llegadas anticipadas como cero.",ontime:"% a tiempo",total:"Total",delivered:"Entregadas",pending:"Pendientes",failed:"Fallidas",avgdelay:"Retraso medio (h)",avgattempts:"Intentos medios",zoneLabel:"Zona",promised:"prometido",deliveredat:"entregada",attempts:"intentos",stDelivered:"entregada",stPending:"pendiente",stFailed:"fallida",onTimeBadge:"a tiempo",lateBadge:"con retraso",try:"Informa tus entregas",tryhint:"Pega JSON como el ejemplo ({\"deliveries\":[{\"id\":\"D-1\",\"zone\":\"North\",\"status\":\"delivered\",\"promisedHour\":9,\"deliveredHour\":8.5,\"attempts\":1}]}) y genera el informe localmente.",report:"Generar informe",limits:"Límites honestos: organiza localmente los datos de entrega que aportas. No rastrea entregas en tiempo real ni sustituye un sistema de transportista.",ok:"Informe actualizado.",err:"JSON o entregas no válidos."}};
let lang=localStorage.getItem("ara1220-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function hh(h){if(h===null||h===undefined)return "--:--";const m=Math.round(h*60);return String(Math.floor(m/60)).padStart(2,"0")+":"+String(m%60).padStart(2,"0");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("k-ontime").textContent=d.onTimePct.toFixed(1)+"%";
 document.getElementById("k-total").textContent=d.total;
 document.getElementById("k-delivered").textContent=d.delivered;
 document.getElementById("k-pending").textContent=d.pending;
 document.getElementById("k-failed").textContent=d.failed;
 document.getElementById("k-delay").textContent=d.avgDelayHours.toFixed(2);
 document.getElementById("k-attempts").textContent=d.avgAttempts.toFixed(2);
 const st={delivered:t.stDelivered,pending:t.stPending,failed:t.stFailed};
 document.getElementById("timeline").innerHTML=d.timeline.map(it=>{
  const badge=it.status==="delivered"?(it.onTime?'<span class="badge">'+t.onTimeBadge+'</span>':'<span class="badge late">'+t.lateBadge+" +"+it.delayHours.toFixed(2)+' h</span>'):'<span class="badge '+it.status+'">'+st[it.status]+'</span>';
  return '<div class="stop '+it.status+'"><div><span class="when">'+hh(it.promisedHour)+'</span> <strong>'+it.id+'</strong> · '+it.zone+'<small>'+t.promised+" "+hh(it.promisedHour)+" · "+t.deliveredat+" "+hh(it.deliveredHour)+" · "+it.attempts+" "+t.attempts+'</small></div>'+badge+'</div>';}).join("");
 document.getElementById("zones").innerHTML=d.zones.map(z=>'<tr><td><strong>'+z.zone+'</strong></td><td>'+z.total+'</td><td>'+z.delivered+'</td><td>'+z.onTimePct.toFixed(0)+'%</td><td><div class="bar"><i style="width:'+z.onTimePct+'%"></i></div></td></tr>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1220-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/report",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({deliveries:[{id:"D-201",zone:"North",status:"delivered",promisedHour:9,deliveredHour:8.5,attempts:1},{id:"D-202",zone:"South",status:"pending",promisedHour:11,deliveredHour:null,attempts:1}]},null,2);
apply();
</script></body></html>`

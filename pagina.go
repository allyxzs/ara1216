package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1216 — Logistics Consultant</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#4c0519,transparent),radial-gradient(800px 500px at 0% 115%,#3b0a1e,transparent),#160a10;color:#fff1f2}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(251,113,133,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fecdd3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a060d}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}h1 .accent{color:#fb7185}
.sub{color:#fda4af;max-width:760px;line-height:1.55}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(251,113,133,.25);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.4);margin-top:18px}
.route{display:flex;flex-wrap:wrap;gap:8px;align-items:flex-start;justify-content:space-between;position:relative;padding:26px 6px 6px}
.route:before{content:"";position:absolute;left:4%;right:4%;top:62px;height:4px;border-radius:4px;background:repeating-linear-gradient(90deg,#fb7185 0 14px,transparent 14px 26px);opacity:.55}
.node{flex:1 1 150px;min-width:140px;text-align:center;position:relative;z-index:1}
.dot{margin:auto;border-radius:50%;display:flex;align-items:center;justify-content:center;font-weight:800;color:#2a060d;position:relative;box-shadow:0 0 24px rgba(251,113,133,.45)}
.dot:after{content:"";position:absolute;inset:-9px;border-radius:50%;border:2px solid currentColor;opacity:.5;animation:pulse 2.2s infinite}
@keyframes pulse{0%{transform:scale(.82);opacity:.65}70%{transform:scale(1.18);opacity:0}100%{opacity:0}}
.node b{display:block;margin-top:14px;font-size:16px;overflow-wrap:anywhere}
.node span{color:#fda4af;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(251,113,133,.25);border-radius:20px;padding:16px}
.kpi b{font-size:32px;display:block;color:#fff}.kpi span{color:#fda4af;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.grid{display:grid;grid-template-columns:minmax(300px,1.2fr) minmax(280px,1fr);gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.bar-row{margin:14px 0}.bar-head{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}
.bar{height:16px;border-radius:999px;background:rgba(255,255,255,.1);overflow:hidden;margin-top:6px}
.bar i{display:block;height:100%;border-radius:999px;transition:width .6s}
.meta{color:#fda4af;font-size:14px}
.plan-item{padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #fb7185;line-height:1.5;overflow-wrap:anywhere}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(251,113,133,.4);background:#1f0a12;color:#fff1f2;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#fb7185,#f43f5e);color:#2a060d;cursor:pointer;margin-top:12px}
.note{color:#fda4af;font-size:14px;line-height:1.55;margin-top:14px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1216 · 12xx</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1><span data-i18n="title"></span> <span class="accent">1216</span></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="route"></h2><p class="note" data-i18n="routehint"></p>
<div class="route" id="route"></div>
<div class="kpis">
<div class="kpi"><span data-i18n="worst"></span><b id="k-worst">–</b></div>
<div class="kpi"><span data-i18n="totalwait"></span><b id="k-wait">–</b></div>
<div class="kpi"><span data-i18n="potential"></span><b id="k-save">–</b></div>
<div class="kpi"><span data-i18n="critlabel"></span><b id="k-crit">–</b></div>
</div></section>
<div class="grid">
<section class="card"><h2 data-i18n="ranking"></h2><div id="ranking"></div></section>
<section class="card"><h2 data-i18n="plan"></h2><div id="plan"></div></section>
</div>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="diagnose"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Logistics Consultant",subtitle:"A local diagnostic route for your supply chain: bottleneck score per stage from utilization, waiting and delays — private and offline.",route:"Diagnostic route",routehint:"Each node pulses with its bottleneck score (0-100). Bigger and redder means the flow is choking there.",worst:"Worst stage",totalwait:"Total waiting (h)",potential:"Potential saving (h)",critlabel:"Critical + high",ranking:"Bottleneck ranking",plan:"Improvement plan",try:"Diagnose your stages",tryhint:"Paste JSON with a stages list (id, stage, waitH, transitH, volume, capacity, delayRate, cost) and diagnose locally.",diagnose:"Diagnose",limits:"Honest limits: a heuristic over numbers you provide (45% utilization capped at 1.2, 30% waiting capped at 12 h, 25% delay rate). It does not replace a professional logistics audit or on-site observation.",critical:"critical",high:"high",medium:"medium",low:"low",capacity:"capacity",schedule:"schedule",handoff:"handoff",add_capacity:"add capacity or split volume (extra shift, dock, vehicle or partner)",reschedule:"reschedule arrivals/departures and stagger cut-off times to cut waiting",fix_handoff:"fix the handoff (checklists, scan discipline, SLA with the next stage)",monitor:"healthy for now — keep monitoring",score:"score",wait:"wait",util:"utilization",delays:"delays",save:"could save",ok:"Diagnosis updated.",err:"Invalid JSON or stages."},
pt:{title:"Consultor de Logística",subtitle:"Rota local de diagnóstico para a sua cadeia: score de gargalo por etapa a partir de utilização, espera e atrasos — privado e offline.",route:"Rota de diagnóstico",routehint:"Cada nó pulsa com seu score de gargalo (0-100). Maior e mais vermelho significa que o fluxo está travando ali.",worst:"Pior etapa",totalwait:"Espera total (h)",potential:"Economia potencial (h)",critlabel:"Críticos + altos",ranking:"Ranking de gargalos",plan:"Plano de melhoria",try:"Diagnostique suas etapas",tryhint:"Cole JSON com uma lista stages (id, stage, waitH, transitH, volume, capacity, delayRate, cost) e diagnostique localmente.",diagnose:"Diagnosticar",limits:"Limites honestos: heurística sobre números que você fornece (45% utilização com teto 1,2, 30% espera com teto 12 h, 25% taxa de atraso). Não substitui auditoria logística profissional nem observação no local.",critical:"crítico",high:"alto",medium:"médio",low:"baixo",capacity:"capacidade",schedule:"agenda",handoff:"passagem",add_capacity:"adicione capacidade ou divida o volume (turno extra, doca, veículo ou parceiro)",reschedule:"reagende chegadas/partidas e escalone os cortes para reduzir a espera",fix_handoff:"corrija a passagem (checklists, disciplina de leitura, SLA com a próxima etapa)",monitor:"saudável por enquanto — continue monitorando",score:"score",wait:"espera",util:"utilização",delays:"atrasos",save:"pode economizar",ok:"Diagnóstico atualizado.",err:"JSON ou etapas inválidas."},
es:{title:"Consultor de Logística",subtitle:"Ruta local de diagnóstico para tu cadena: score de cuello de botella por etapa desde utilización, espera y retrasos — privado y sin conexión.",route:"Ruta de diagnóstico",routehint:"Cada nodo pulsa con su score de cuello de botella (0-100). Más grande y más rojo significa que el flujo se atasca ahí.",worst:"Peor etapa",totalwait:"Espera total (h)",potential:"Ahorro potencial (h)",critlabel:"Críticos + altos",ranking:"Ranking de cuellos de botella",plan:"Plan de mejora",try:"Diagnostica tus etapas",tryhint:"Pega JSON con una lista stages (id, stage, waitH, transitH, volume, capacity, delayRate, cost) y diagnostica localmente.",diagnose:"Diagnosticar",limits:"Límites honestos: heurística sobre números que aportas (45% utilización con tope 1,2, 30% espera con tope 12 h, 25% tasa de retraso). No sustituye una auditoría logística profesional ni la observación en el lugar.",critical:"crítico",high:"alto",medium:"medio",low:"bajo",capacity:"capacidad",schedule:"horario",handoff:"entrega",add_capacity:"añade capacidad o divide el volumen (turno extra, muelle, vehículo o socio)",reschedule:"reprograma llegadas/salidas y escalona los cortes para reducir la espera",fix_handoff:"corrige la entrega (listas de control, disciplina de escaneo, SLA con la siguiente etapa)",monitor:"saludable por ahora — sigue monitoreando",score:"score",wait:"espera",util:"utilización",delays:"retrasos",save:"podría ahorrar",ok:"Diagnóstico actualizado.",err:"JSON o etapas no válidos."}};
let lang=localStorage.getItem("ara1216-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const COLORS={critical:"#fb7185",high:"#f97316",medium:"#facc15",low:"#34d399"};
function esc(s){return String(s).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const d=data,t=I18N[lang];
 const flow=[...d.stages].sort((a,b)=>a.order-b.order);
 document.getElementById("route").innerHTML=flow.map(r=>{const size=Math.round(52+r.score*0.55);
  return '<div class="node"><div class="dot" style="width:'+size+'px;height:'+size+'px;background:'+COLORS[r.severity]+';color:'+COLORS[r.severity]+'"><span style="color:#2a060d;font-size:17px">'+r.score.toFixed(0)+'</span></div><b>'+esc(r.stage)+'</b><span>'+t[r.severity]+' · '+t[r.dominant_factor]+'</span></div>';}).join("");
 document.getElementById("k-worst").textContent=d.worst_stage+" "+d.worst_score.toFixed(1);
 document.getElementById("k-wait").textContent=d.total_wait_h.toFixed(1);
 document.getElementById("k-save").textContent=d.potential_saved_h.toFixed(2);
 document.getElementById("k-crit").textContent=(d.critical_count+d.high_count)+" / "+d.count;
 document.getElementById("ranking").innerHTML=d.stages.map(r=>
  '<div class="bar-row"><div class="bar-head"><strong>'+esc(r.stage)+'</strong><span>'+t.score+' '+r.score.toFixed(1)+' · '+t[r.severity]+'</span></div>'+
  '<div class="bar"><i style="width:'+r.score+'%;background:'+COLORS[r.severity]+'"></i></div>'+
  '<div class="meta">'+t.wait+' '+r.waitH+' h · '+t.util+' '+Math.round(r.utilization*100)+'% · '+t.delays+' '+Math.round(r.delayRate*100)+'% · '+t.save+' '+r.potential_saved_h.toFixed(2)+' h</div></div>').join("");
 document.getElementById("plan").innerHTML=d.plan.map(p=>
  '<div class="plan-item"><strong>'+esc(p.stage)+'</strong> ['+t[p.severity]+' / '+t[p.factor]+'] — '+t[p.action]+'</div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1216-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/diagnose",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({stages:[{id:"dock",stage:"Loading dock",waitH:7.5,transitH:0.6,volume:1180,capacity:1000,delayRate:0.32,cost:6800},{id:"last-mile",stage:"Last mile",waitH:9.6,transitH:6.5,volume:1120,capacity:950,delayRate:0.41,cost:12900}]},null,2);
apply();
</script></body></html>`

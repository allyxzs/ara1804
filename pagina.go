package main

// Trilingual page (EN default, PT, ES); preference saved in localStorage.
const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1804 · Commute Cost Calculator</title>
<style>
:root{--accent:#a78bfa;--accent2:#38bdf8;--bg:#0d0a1a;--panel:#1a1430;
--text:#f4f6fb;--muted:#a7b0c2;--line:#ffffff1f;--glass:#ffffff0d}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--text);
background:radial-gradient(900px 500px at 85% -10%,color-mix(in srgb,var(--accent) 26%,transparent),transparent),
radial-gradient(700px 420px at -10% 110%,color-mix(in srgb,var(--accent2) 20%,transparent),transparent),var(--bg);
min-height:100vh;padding:22px 16px 40px}
.wrap{max-width:1020px;margin:0 auto}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;min-width:0}
.logo{width:58px;height:58px;flex:none;border-radius:16px;background:var(--glass);border:1px solid var(--line);
display:grid;place-items:center}
.logo svg{width:42px;height:42px;fill:var(--accent);stroke:var(--accent)}
h1{margin:0;font-size:clamp(22px,4vw,34px);letter-spacing:-.02em}
.sub{color:var(--muted);margin:5px 0 0;max-width:620px;line-height:1.45}
.tag{display:inline-block;margin-top:9px;padding:4px 11px;border-radius:99px;border:1px solid var(--accent);
color:var(--accent);font-size:12px;font-weight:700}
.langs{display:flex;gap:6px;background:var(--glass);border:1px solid var(--line);border-radius:99px;padding:5px}
.langs button{border:0;background:transparent;color:var(--muted);font-weight:800;padding:7px 14px;
border-radius:99px;cursor:pointer;font-size:13px}
.langs button.on{background:var(--accent);color:#0b0f16}
.panel{background:color-mix(in srgb,var(--panel) 82%,transparent);border:1px solid var(--line);
border-radius:24px;padding:20px;margin-top:18px;backdrop-filter:blur(10px)}
.panel h2{margin:0 0 14px;font-size:16px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:12px}
.field{display:flex;flex-direction:column;gap:6px;font-size:13px;color:var(--muted)}
.field input{background:#0007;border:1px solid var(--line);border-radius:12px;color:var(--text);
padding:11px 12px;font-size:16px;width:100%}
.field input:focus{outline:2px solid var(--accent)}
.check{display:flex;gap:9px;align-items:center;font-size:14px;color:var(--muted);padding-top:24px}
.check input{width:19px;height:19px;accent-color:var(--accent)}
.actions{display:flex;flex-wrap:wrap;gap:10px;margin-top:16px}
.btn{border:0;border-radius:99px;padding:12px 22px;font-weight:800;font-size:15px;cursor:pointer}
.btn.primary{background:linear-gradient(90deg,var(--accent),var(--accent2));color:#0b0f16}
.btn.ghost{background:transparent;border:1px solid var(--line);color:var(--text)}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(145px,1fr));gap:12px;margin-bottom:14px}
.card{background:var(--glass);border:1px solid var(--line);border-radius:18px;padding:15px}
.card .v{font-size:27px;font-weight:900;color:var(--accent);overflow-wrap:anywhere}
.card .k{color:var(--muted);font-size:12.5px;margin-top:3px}
.sub2{color:var(--muted);font-size:12.5px}
.pill{display:inline-block;padding:7px 13px;border-radius:99px;border:1px solid var(--line);
background:var(--glass);font-size:13px}
.pill.hot{border-color:var(--accent);color:var(--accent)}
.pill.warn{border-color:#f59e0b;color:#fbbf24}
.gear{display:flex;flex-wrap:wrap;gap:8px}
.sec{margin:18px 0 10px;font-size:15px}
.err{color:#fca5a5}
footer{color:var(--muted);font-size:12.5px;margin-top:20px;text-align:center}
.limits{color:var(--muted);line-height:1.55;font-size:14px}
.skyline{display:flex;align-items:flex-end;gap:10px;height:150px;padding:18px 6px 0}
.skyline .col{flex:1;border-radius:14px 14px 4px 4px;background:linear-gradient(180deg,var(--accent),transparent 160%);opacity:.85;position:relative;min-height:14px;transition:height .6s}
.skyline .col span{position:absolute;top:-26px;left:50%;transform:translateX(-50%);font-weight:800;font-size:13px;color:var(--accent)}
.cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.mode{border:1px solid var(--line);border-radius:18px;padding:16px;background:var(--glass)}
.mode.best{border-color:var(--accent);box-shadow:0 0 24px -6px var(--accent)}
.mode h3{margin:0 0 4px;font-size:15px}
.mode .big{font-size:30px;font-weight:900;color:var(--accent)}
.mode dl{margin:10px 0 0;font-size:12.5px;color:var(--muted)}
.mode dl div{display:flex;justify-content:space-between;padding:3px 0;border-top:1px dashed var(--line)}
.picks{display:flex;flex-wrap:wrap;gap:10px;margin-bottom:14px}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand">
    <div class="logo"><svg viewBox="0 0 96 96" aria-hidden="true"><rect x="14" y="34" width="10" height="30" rx="3"/><rect x="30" y="22" width="10" height="42" rx="3" opacity=".75"/><rect x="46" y="42" width="10" height="22" rx="3" opacity=".5"/><rect x="62" y="14" width="10" height="50" rx="3" opacity=".9"/></svg></div>
    <div>
      <h1 data-i18n="title"></h1>
      <p class="sub" data-i18n="subtitle"></p>
      <span class="tag" data-i18n="heroTag"></span>
    </div>
  </div>
  <nav class="langs" aria-label="Language">
    <button type="button" data-lang="en">EN</button>
    <button type="button" data-lang="pt">PT</button>
    <button type="button" data-lang="es">ES</button>
  </nav>
</header>
<section class="panel"><div class="skyline" id="heroDyn"></div></section>
<section class="panel">
  <h2 data-i18n="inputs"></h2>
  <div class="grid"><label class="field"><span data-i18n="f_distance_km"></span><input type="number" id="f_distance_km" value="12" step="0.5"></label><label class="field"><span data-i18n="f_days_per_month"></span><input type="number" id="f_days_per_month" value="22" step="1"></label></div>
  <div class="actions">
    <button class="btn primary" id="runBtn" type="button" data-i18n="run"></button>
    <button class="btn ghost" id="demoBtn" type="button" data-i18n="demo"></button>
  </div>
</section>
<section class="panel">
  <h2 data-i18n="results"></h2>
  <div id="results"><p class="sub2" data-i18n="loading"></p></div>
</section>
<section class="panel">
  <h2 data-i18n="limits"></h2>
  <p class="limits" data-i18n="limitsText"></p>
</section>
<footer data-i18n="footer"></footer>
</div>
<script>
var I18N = {"en":{"inputs":"Your numbers","run":"Calculate","demo":"Load demo","results":"Result","limits":"Honest limits","loading":"Loading demo…","error":"Could not calculate. Check the values and try again.","footer":"Local only · 127.0.0.1 · no account, no telemetry, zero dependencies.","f_distance_km":"One-way distance (km)","f_days_per_month":"Commute days / month","r_monthly":"Monthly cost","r_yearly":"Yearly cost","r_oneway":"One-way (min)","r_hours":"Hours / month","r_comfort":"Comfort","r_co2":"CO₂ / month (kg)","r_score":"Value score","r_savings":"Saves vs car / month","r_cheapest":"Cheapest","r_fastest":"Fastest","r_best":"Best value","m_car":"Car","m_bus":"Bus","m_metro":"Metro","m_bike":"Bike","m_walk":"Walking","m_rideshare":"Rideshare","title":"Commute Cost Calculator","subtitle":"Six ways to get to work, priced side by side — cost, time, comfort and CO₂ in honest columns.","heroTag":"Commute columns · local only","limitsText":"Honest limits: fares, per-kilometre costs, speeds and comfort scores are fixed planning estimates baked into the code, not live prices or traffic. Walking is listed even for long distances so you can see the time cost. Check your local transit fares and your real car costs before deciding."},"pt":{"inputs":"Seus números","run":"Calcular","demo":"Carregar demo","results":"Resultado","limits":"Limites honestos","loading":"Carregando demo…","error":"Não foi possível calcular. Confira os valores e tente de novo.","footer":"Só local · 127.0.0.1 · sem conta, sem telemetria, zero dependências.","f_distance_km":"Distância por trecho (km)","f_days_per_month":"Dias de trajeto / mês","r_monthly":"Custo mensal","r_yearly":"Custo anual","r_oneway":"Por trecho (min)","r_hours":"Horas / mês","r_comfort":"Conforto","r_co2":"CO₂ / mês (kg)","r_score":"Pontuação de valor","r_savings":"Economiza vs carro / mês","r_cheapest":"Mais barato","r_fastest":"Mais rápido","r_best":"Melhor valor","m_car":"Carro","m_bus":"Ônibus","m_metro":"Metrô","m_bike":"Bicicleta","m_walk":"A pé","m_rideshare":"Aplicativo","title":"Commute Cost Calculator","subtitle":"Seis jeitos de ir ao trabalho, lado a lado — custo, tempo, conforto e CO₂ em colunas honestas.","heroTag":"Colunas do trajeto · só local","limitsText":"Limites honestos: tarifas, custos por quilômetro, velocidades e conforto são estimativas fixas de planejamento no código, não preços ao vivo nem trânsito. Caminhar aparece mesmo em distâncias longas para você ver o custo em tempo. Confira as tarifas locais e seus custos reais do carro antes de decidir."},"es":{"inputs":"Tus números","run":"Calcular","demo":"Cargar demo","results":"Resultado","limits":"Límites honestos","loading":"Cargando demo…","error":"No se pudo calcular. Revisa los valores e inténtalo de nuevo.","footer":"Solo local · 127.0.0.1 · sin cuenta, sin telemetría, cero dependencias.","f_distance_km":"Distancia por trayecto (km)","f_days_per_month":"Días de trayecto / mes","r_monthly":"Coste mensual","r_yearly":"Coste anual","r_oneway":"Por trayecto (min)","r_hours":"Horas / mes","r_comfort":"Comodidad","r_co2":"CO₂ / mes (kg)","r_score":"Puntuación de valor","r_savings":"Ahorra frente al coche / mes","r_cheapest":"Más barato","r_fastest":"Más rápido","r_best":"Mejor valor","m_car":"Coche","m_bus":"Autobús","m_metro":"Metro","m_bike":"Bicicleta","m_walk":"A pie","m_rideshare":"VTC","title":"Commute Cost Calculator","subtitle":"Seis formas de ir al trabajo, lado a lado — coste, tiempo, comodidad y CO₂ en columnas honestas.","heroTag":"Columnas del trayecto · solo local","limitsText":"Límites honestos: tarifas, costes por kilómetro, velocidades y comodidad son estimaciones fijas de planificación en el código, no precios en vivo ni tráfico. Caminar aparece incluso en distancias largas para que veas el coste en tiempo. Revisa las tarifas locales y tus costes reales del coche antes de decidir."}};
var FIELDS = ["distance_km", "days_per_month"];
var TYPES = {"distance_km": "number", "days_per_month": "number"};
var ENDPOINT = "/api/compare";
var lang = localStorage.getItem("ara1804-lang") || "en";
if (!I18N[lang]) lang = "en";
var lastData = null;
function el(id){ return document.getElementById(id); }
function t(k){ return (I18N[lang] && I18N[lang][k]) || I18N.en[k] || k; }
function fmt(n,d){ return Number(n).toLocaleString(lang==="en"?"en-US":(lang==="pt"?"pt-BR":"es-ES"),
  {minimumFractionDigits:d, maximumFractionDigits:d}); }
function esc(s){ return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;"); }
function card(k,v,sub){ return '<div class="card"><div class="v">'+v+'</div><div class="k">'+k+'</div>'
  + (sub ? '<div class="sub2">'+sub+'</div>' : '') + '</div>'; }
function applyLang(next){
  lang = I18N[next] ? next : "en";
  localStorage.setItem("ara1804-lang", lang);
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.querySelectorAll("[data-i18n]").forEach(function(n){
    n.textContent = t(n.getAttribute("data-i18n"));
  });
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on", b.getAttribute("data-lang") === lang);
  });
  if (lastData) render(lastData);
}
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click", function(){ applyLang(b.getAttribute("data-lang")); });
});
function collect(){
  var body = {};
  FIELDS.forEach(function(f){
    var input = el("f_" + f);
    if (TYPES[f] === "checkbox") body[f] = input.checked;
    else if (TYPES[f] === "time") body[f] = input.value;
    else body[f] = parseFloat(input.value);
  });
  return body;
}
function show(data){ lastData = data; render(data); }
function fail(){ el("results").innerHTML = '<p class="err">' + t("error") + '</p>'; }
el("runBtn").addEventListener("click", function(){
  fetch(ENDPOINT, {method:"POST", headers:{"Content-Type":"application/json"},
    body: JSON.stringify(collect())})
    .then(function(r){ if(!r.ok) throw new Error(r.status); return r.json(); })
    .then(show).catch(fail);
});
el("demoBtn").addEventListener("click", loadDemo);
function loadDemo(){
  fetch("/api/demo").then(function(r){ return r.json(); }).then(show).catch(fail);
}

function render(d){
  var max=0; d.modes.forEach(function(m){ if(m.monthly_cost>max)max=m.monthly_cost; });
  var sky=''; d.modes.forEach(function(m){ var h=Math.max(8,Math.round(m.monthly_cost/max*118));
    sky+='<div class="col" style="height:'+h+'px"><span>'+fmt(m.monthly_cost,0)+'</span></div>'; });
  el('heroDyn').innerHTML=sky;
  var h='<div class="picks"><span class="pill">'+t('r_cheapest')+': <b>'+t('m_'+d.cheapest)+'</b></span>'
    +'<span class="pill">'+t('r_fastest')+': <b>'+t('m_'+d.fastest)+'</b></span>'
    +'<span class="pill hot">'+t('r_best')+': <b>'+t('m_'+d.best_value)+'</b></span></div><div class="cols">';
  d.modes.forEach(function(m){
    h+='<article class="mode'+(m.mode===d.best_value?' best':'')+'"><h3>'+t('m_'+m.mode)+'</h3>'
      +'<div class="big">$'+fmt(m.monthly_cost,2)+'</div><div class="sub">'+t('r_monthly')+'</div><dl>'
      +row(t('r_yearly'),'$'+fmt(m.yearly_cost,0))+row(t('r_oneway'),fmt(m.one_way_min,0))
      +row(t('r_hours'),fmt(m.monthly_hours,1))+row(t('r_comfort'),fmt(m.comfort,0)+'/10')
      +row(t('r_co2'),fmt(m.monthly_co2_kg,1))+row(t('r_score'),fmt(m.value_score,0))
      +row(t('r_savings'),'$'+fmt(m.savings_vs_car,2))+'</dl></article>';
  });
  el('results').innerHTML=h+'</div>';
}
function row(k,v){return '<div><dt>'+k+'</dt><dd>'+v+'</dd></div>';}

applyLang(lang);
loadDemo();
</script>
</body>
</html>
`

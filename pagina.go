package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Breakfast and Brunch Planner · ara1996</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#fb923c33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#fb923c}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#fb923c;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#fb923c;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:repeat(auto-fit,minmax(170px,1fr));gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#fb923c;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#fb923c;border:1.5px solid #fb923c;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#fb923c14;border:1px solid #fb923c55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px;text-align:left}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:#fb923c;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:1fr;gap:18px}
.wrap{grid-template-columns:1fr}.hero{border-radius:6px 28px 6px 28px}
</style></head><body>
<header><div><h1><span class="num">ara1996</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="320" height="200" role="img" aria-label="hero"><g stroke="#fb923c" stroke-width="5" stroke-linecap="round"><line x1="160" y1="18" x2="160" y2="42"/><line x1="104" y1="34" x2="118" y2="54"/><line x1="216" y1="34" x2="202" y2="54"/><line x1="66" y1="72" x2="90" y2="82"/><line x1="254" y1="72" x2="230" y2="82"/></g><path d="M96 118 a64 64 0 0 1 128 0 z" fill="#fb923c"/><rect x="28" y="118" width="264" height="9" rx="4" fill="#5b3a26"/><ellipse cx="78" cy="152" rx="40" ry="15" fill="#16202f" stroke="#fb923c" stroke-width="3"/><circle cx="78" cy="150" r="10" fill="#facc15"/><ellipse cx="160" cy="158" rx="40" ry="15" fill="#16202f" stroke="#facc15" stroke-width="3"/><circle cx="160" cy="156" r="10" fill="#fb923c"/><ellipse cx="242" cy="152" rx="40" ry="15" fill="#16202f" stroke="#34d399" stroke-width="3"/><circle cx="242" cy="150" r="10" fill="#facc15"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Breakfast and Brunch Planner", "subtitle": "Breakfast and brunch menu, eggs and timing planner", "hero": "Sunrise over the brunch table", "run": "Plan brunch", "demo": "Load demo", "result": "Brunch plan", "note": "Cook eggs until whites and yolks are firm for guests who need extra care.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_guests": "Guests", "f_menu": "Menu", "f_eggs_per_guest": "Eggs per guest", "f_coffee_cups_per_guest": "Coffee cups per guest", "opt_continental": "Continental", "opt_cooked_breakfast": "Cooked breakfast", "opt_pancakes": "Pancakes", "opt_shakshuka": "Shakshuka", "opt_smoothie_bowls": "Smoothie bowls", "r_eggs_total": "Eggs to cook", "r_eggs_to_buy": "Eggs to buy (with buffer)", "r_coffee_ml": "Coffee (ml)", "r_coffee_beans_g": "Coffee beans (g)", "r_juice_ml": "Juice (ml)", "r_bread_slices": "Bread slices", "r_fruit_g": "Fruit (g)", "r_prep_min": "Prep + cook (min)", "r_pan_batches": "Pan batches (6 eggs)", "r_warnings": "Warnings", "w_egg_safety": "Refrigerate eggs, avoid cracked shells, and do not leave cooked eggs out over 2 hours.", "w_lots_coffee": "That is a lot of coffee per guest: offer water and decaf too.", "w_big_group": "Big group: cook in batches and keep finished plates warm, not lukewarm for hours."}, "pt": {"title": "Breakfast and Brunch Planner", "subtitle": "Planejador de café da manhã e brunch: cardápio, ovos e tempos", "hero": "Nascer do sol sobre a mesa de brunch", "run": "Planejar brunch", "demo": "Carregar demo", "result": "Plano do brunch", "note": "Cozinhe os ovos até clara e gema firmes para convidados que precisam de cuidado extra.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_guests": "Convidados", "f_menu": "Cardápio", "f_eggs_per_guest": "Ovos por convidado", "f_coffee_cups_per_guest": "Xícaras de café por convidado", "opt_continental": "Continental", "opt_cooked_breakfast": "Café reforçado", "opt_pancakes": "Panquecas", "opt_shakshuka": "Shakshuka", "opt_smoothie_bowls": "Bowls de smoothie", "r_eggs_total": "Ovos para cozinhar", "r_eggs_to_buy": "Ovos para comprar (com margem)", "r_coffee_ml": "Café (ml)", "r_coffee_beans_g": "Grãos de café (g)", "r_juice_ml": "Suco (ml)", "r_bread_slices": "Fatias de pão", "r_fruit_g": "Fruta (g)", "r_prep_min": "Preparo + cozimento (min)", "r_pan_batches": "Levas na frigideira (6 ovos)", "r_warnings": "Alertas", "w_egg_safety": "Refrigere os ovos, evite cascas rachadas e não deixe ovos cozidos fora por mais de 2 horas.", "w_lots_coffee": "É muito café por convidado: ofereça água e descafeinado também.", "w_big_group": "Grupo grande: cozinhe em levas e mantenha os pratos prontos aquecidos, não mornos por horas."}, "es": {"title": "Breakfast and Brunch Planner", "subtitle": "Planificador de desayuno y brunch: menú, huevos y tiempos", "hero": "Amanecer sobre la mesa del brunch", "run": "Planificar brunch", "demo": "Cargar demo", "result": "Plan del brunch", "note": "Cocina los huevos hasta que clara y yema estén firmes para invitados que necesitan cuidado extra.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_guests": "Invitados", "f_menu": "Menú", "f_eggs_per_guest": "Huevos por invitado", "f_coffee_cups_per_guest": "Tazas de café por invitado", "opt_continental": "Continental", "opt_cooked_breakfast": "Desayuno cocido", "opt_pancakes": "Panqueques", "opt_shakshuka": "Shakshuka", "opt_smoothie_bowls": "Bowls de smoothie", "r_eggs_total": "Huevos para cocinar", "r_eggs_to_buy": "Huevos para comprar (con margen)", "r_coffee_ml": "Café (ml)", "r_coffee_beans_g": "Granos de café (g)", "r_juice_ml": "Jugo (ml)", "r_bread_slices": "Rebanadas de pan", "r_fruit_g": "Fruta (g)", "r_prep_min": "Preparación + cocción (min)", "r_pan_batches": "Tandas en sartén (6 huevos)", "r_warnings": "Avisos", "w_egg_safety": "Refrigera los huevos, evita cáscaras rotas y no dejes huevos cocidos fuera más de 2 horas.", "w_lots_coffee": "Es mucho café por invitado: ofrece agua y descafeinado también.", "w_big_group": "Grupo grande: cocina en tandas y mantén los platos listos calientes, no tibios por horas."}};
var FIELDS=[{"id": "guests", "type": "number", "options": null, "default": 6}, {"id": "menu", "type": "select", "options": ["continental", "cooked_breakfast", "pancakes", "shakshuka", "smoothie_bowls"], "default": "cooked_breakfast"}, {"id": "eggs_per_guest", "type": "number", "options": null, "default": 2}, {"id": "coffee_cups_per_guest", "type": "number", "options": null, "default": 1.5}];
var lang=localStorage.getItem("ara1996-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type=fd.type==="text"?"text":"number";if(fd.type!=="text")inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){return t("w_"+x)!==("w_"+x)?t("w_"+x):x;}).join(" ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!==("r_"+k)?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="number"?Number(v):v;});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/brunch",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1996-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`

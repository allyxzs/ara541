package main

// UI-objeto: uma etiqueta de prateleira de mercado ampliada — papel
// amarelo de oferta, borda picotada, preço gigante, código de barras
// decorativo e a letra miúda (preço por kg) virando protagonista.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 541 · Compras Inteligentes</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#3a3f44;background-image:repeating-linear-gradient(90deg,#34393e 0 46px,#3a3f44 46px 92px);font-family:Arial,Helvetica,sans-serif;color:#191919;padding:26px 14px 60px}
.prateleira{max-width:980px;margin:0 auto}
.trilho{height:14px;background:linear-gradient(#c9ced4,#8b9299);border-radius:3px;box-shadow:0 6px 14px rgba(0,0,0,.5);margin-bottom:-6px;position:relative;z-index:2}
.etiqueta{background:#ffe135;border:3px solid #191919;box-shadow:0 18px 34px rgba(0,0,0,.55);padding:20px 26px 16px;position:relative}
.etiqueta:before{content:"";position:absolute;left:0;right:0;top:-3px;height:10px;background:radial-gradient(circle at 8px -2px,transparent 7px,#ffe135 7.5px);background-size:22px 10px}
.oferta{display:inline-block;background:#d40000;color:#fff;font-weight:900;letter-spacing:2px;padding:4px 14px;transform:rotate(-2deg);font-size:15px}
h1{margin:8px 0 0;font-size:clamp(30px,6vw,54px);font-weight:900;letter-spacing:-1px;text-transform:uppercase;line-height:.95}
.slogan{font-size:17px;margin:6px 0 0}.slogan b{background:#191919;color:#ffe135;padding:1px 7px}
.precos{display:flex;flex-wrap:wrap;gap:16px;margin:20px 0 6px}
.mini{background:#fffdf0;border:2.5px solid #191919;padding:10px 14px;min-width:210px;flex:1;position:relative}
.mini .prod{font-weight:900;text-transform:uppercase;font-size:14px;letter-spacing:.5px}
.mini .grande{font-size:44px;font-weight:900;line-height:1.05}
.mini .grande small{font-size:17px}
.mini .loja{font-size:14px}.mini .miuda{border-top:2px dashed #999;margin-top:7px;padding-top:6px;font-size:14px}
.mini .carimbo{position:absolute;right:8px;top:8px;border:3px solid #0a7a33;color:#0a7a33;font-weight:900;padding:2px 7px;transform:rotate(8deg);font-size:12px;background:rgba(255,255,255,.75)}
.mini.alerta{outline:4px solid #d40000;outline-offset:-9px}
.aviso{font-weight:700;color:#b30000}
table{width:100%;border-collapse:collapse;background:#fffdf0;border:2.5px solid #191919;margin:14px 0;font-size:15px}
th{background:#191919;color:#ffe135;text-align:left;padding:8px 10px;text-transform:uppercase;font-size:13px;letter-spacing:1px}
td{padding:7px 10px;border-top:1px solid #ddd6ae}tr.melhor td{background:#e3f6e8;font-weight:700}
form{background:#fffdf0;border:2.5px solid #191919;padding:14px;display:flex;flex-wrap:wrap;gap:9px;align-items:end}
label{font-size:12px;font-weight:900;text-transform:uppercase;letter-spacing:1px;display:block}
input{font-size:17px;padding:8px;border:2px solid #191919;width:150px;background:#fff}
button{background:#d40000;color:#fff;border:3px solid #191919;font-weight:900;font-size:16px;padding:9px 20px;cursor:pointer;text-transform:uppercase}
button:hover{background:#a80000}
.barras{height:52px;margin-top:18px;background:repeating-linear-gradient(90deg,#191919 0 3px,transparent 3px 6px,#191919 6px 7px,transparent 7px 12px,#191919 12px 16px,transparent 16px 19px)}
.codigo{text-align:center;letter-spacing:6px;font-family:monospace;font-size:14px}
.letra{font-size:13px;margin-top:10px;border-top:2px dashed #999;padding-top:8px}
h2{text-transform:uppercase;letter-spacing:1px;margin:24px 0 4px;font-size:20px}
#cesta{font-size:17px;background:#fffdf0;border:2.5px solid #191919;padding:12px 16px}
</style></head><body><div class="prateleira"><div class="trilho"></div>
<main class="etiqueta">
<span class="oferta">OFERTA DE VERDADE · SEM LETRA MIÚDA ESCONDIDA</span>
<h1>Compras<br>Inteligentes</h1>
<p class="slogan">ARA 541 — a etiqueta grande mente; o <b>preço por kg / L / unidade</b>, não.
Você anota os preços que viu; aqui eles são normalizados e comparados. Sem busca ao vivo, sem IA, nada sai desta máquina.</p>
<div class="precos" id="minis"></div>
<h2>Ranking por preço unitário</h2>
<div id="tabela"></div>
<h2>Cesta da semana</h2>
<div id="cesta">carregando…</div>
<h2>Anotar outra etiqueta</h2>
<form id="form">
<div><label>Produto</label><input id="f-produto" value="Arroz branco" required></div>
<div><label>Loja</label><input id="f-loja" value="Mercado Novo" required></div>
<div><label>Preço R$</label><input id="f-preco" value="13,90" required></div>
<div><label>Qtd</label><input id="f-qtd" value="2" style="width:80px" required></div>
<div><label>Unidade</label><input id="f-unidade" value="kg" style="width:80px" required></div>
<button type="submit">Colar na prateleira</button>
</form>
<p id="erro" class="aviso"></p>
<div class="barras"></div><div class="codigo">5 4 1 0 · 1 2 7 . 0 . 0 . 1</div>
<p class="letra">Letra miúda honesta: os preços são os que você informou (a demo usa preços fictícios).
A cesta estima pela proporção do preço unitário — embalagens reais podem arredondar para cima.
Confira validade, marca e qualidade antes de decidir só pelo número.</p>
</main></div>
<script>
let ofertas=[];
const brl=v=>"R$ "+v.toFixed(2).replace(".",",");
async function carregar(){
  const d=await (await fetch("/api/demo")).json();
  ofertas=d.ofertas; render(d);
}
function render(d){
  document.getElementById("minis").innerHTML=d.grupos.map(g=>{
    const m=g.ofertas[0];
    return '<div class="mini'+(g.armadilha?' alerta':'')+'"><span class="carimbo">MENOR<br>POR '+g.base.toUpperCase()+'</span>'+
    '<div class="prod">'+g.produto+'</div><div class="grande">'+brl(m.precoUnitario)+'<small>/'+g.base+'</small></div>'+
    '<div class="loja">'+m.loja+' · '+brl(m.preco)+' por '+String(m.quantidade).replace(".",",")+' '+m.unidade+'</div>'+
    '<div class="miuda">pior: '+brl(g.piorUnitario)+'/'+g.base+' · economia de '+String(g.economiaPct).replace(".",",")+'%'+
    (g.armadilha?'<br><span class="aviso">⚠ '+g.armadilhaDetalhe+'</span>':'')+'</div></div>';
  }).join("");
  let linhas="";
  d.grupos.forEach(g=>g.ofertas.forEach(o=>{
    linhas+='<tr class="'+(o.posicao===1?'melhor':'')+'"><td>'+g.produto+'</td><td>'+o.posicao+'º</td><td>'+o.loja+'</td><td>'+brl(o.preco)+' / '+String(o.quantidade).replace(".",",")+' '+o.unidade+'</td><td>'+brl(o.precoUnitario)+'/'+g.base+'</td><td>+'+String(o.diferencaPct).replace(".",",")+'%</td></tr>';
  }));
  document.getElementById("tabela").innerHTML="<table><tr><th>Produto</th><th>#</th><th>Loja</th><th>Etiqueta</th><th>Por unidade</th><th>Vs melhor</th></tr>"+linhas+"</table>";
  const c=d.cesta;
  document.getElementById("cesta").innerHTML=
    c.porLoja.map(l=>"<div>"+(l.completa?"🛒 ":"🧺 ")+"<b>"+l.loja+"</b>: "+brl(l.total)+(l.completa?" (completa)":" (faltando: "+l.faltando.join(", ")+")")+"</div>").join("")+
    "<div style='margin-top:8px'>Melhor loja única: <b>"+c.melhorLojaUnica+" — "+brl(c.melhorTotalLojaUnica)+"</b><br>"+
    "Mix item a item ("+c.mixLojas.join(" + ")+"): <b>"+brl(c.mixTotal)+"</b> — economia de "+brl(c.economiaMixVsLojaUnica)+" se valer a segunda parada.</div>";
}
document.getElementById("form").addEventListener("submit",async e=>{
  e.preventDefault();
  const num=s=>parseFloat(s.replace(/\./g,"").replace(",","."));
  ofertas.push({produto:document.getElementById("f-produto").value,loja:document.getElementById("f-loja").value,
    preco:num(document.getElementById("f-preco").value),quantidade:num(document.getElementById("f-qtd").value),
    unidade:document.getElementById("f-unidade").value});
  const r=await fetch("/api/comparar",{method:"POST",headers:{"Content-Type":"application/json"},
    body:JSON.stringify({ofertas:ofertas,cesta:[{produto:"Arroz branco",quantidade:5},{produto:"Feijão carioca",quantidade:2},{produto:"Leite integral",quantidade:6},{produto:"Café torrado",quantidade:1},{produto:"Azeite",quantidade:0.5},{produto:"Papel higiênico",quantidade:12}]})});
  const d=await r.json();
  if(!r.ok){document.getElementById("erro").textContent=d.erro||"erro";ofertas.pop();return;}
  document.getElementById("erro").textContent=""; render(d);
});
carregar();
</script></body></html>`

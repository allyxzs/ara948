package main

// Página da colmeia: caixa de madeira de apicultor, favos hexagonais
// (clip-path) um por cliente ao redor da rainha central, abelhas
// animadas levando só o mel (os pesos) e o zangão ruidoso marcado e
// expulso. Os números vêm da API local (/api/demo ou /api/treinar) —
// nada de CDN, fonte externa ou rede.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 948 — Colmeia Federada</title>
<style>
  *{box-sizing:border-box}
  body{margin:0;color:#3d2a08;font-family:Georgia,'Times New Roman',serif;
    background:#2e2010;
    background-image:repeating-linear-gradient(90deg,#2e2010 0 118px,#352510 118px 122px,#2a1d0e 122px 240px)}
  .caixa{max-width:980px;margin:28px auto;padding:26px 30px 30px;border:8px solid #6b4a1e;border-radius:8px;
    background:linear-gradient(180deg,#f7e3ac,#f3d68a 55%,#ecca72);
    box-shadow:0 18px 50px rgba(0,0,0,.6),inset 0 0 0 2px #8a5a12,inset 0 0 60px rgba(160,105,20,.35)}
  .placa{text-align:center;border-bottom:3px double #8a5a12;padding-bottom:14px}
  .placa h1{margin:0;font-size:31px;letter-spacing:2px;color:#5a3c08}
  .placa p{margin:6px 0 0;font-style:italic;color:#7a5514}
  .aviso{font-family:ui-monospace,Menlo,monospace;font-size:12.5px;color:#5a3c08;background:rgba(255,250,230,.55);
    border:1.5px dashed #8a5a12;border-radius:6px;padding:8px 12px;margin:14px 0;line-height:1.5}
  /* o favo-mestre: rainha no centro, clientes em hexágonos ao redor */
  .colmeia{position:relative;height:430px;margin:10px auto 4px;max-width:760px}
  .rainha{position:absolute;left:50%;top:50%;width:172px;height:196px;transform:translate(-50%,-50%);
    clip-path:polygon(50% 0,100% 25%,100% 75%,50% 100%,0 75%,0 25%);
    background:radial-gradient(circle at 50% 38%,#ffe9a8,#f2b33d 62%,#c9821a);
    display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;
    padding:26px 20px;color:#4a2f04;z-index:3}
  .rainha .coroa{font-size:26px;line-height:1}
  .rainha b{font-size:16px;letter-spacing:1px;text-transform:uppercase}
  .rainha small{font-family:ui-monospace,monospace;font-size:11px;line-height:1.45}
  .favo{position:absolute;width:150px;height:170px;transform:translate(-50%,-50%);
    clip-path:polygon(50% 0,100% 25%,100% 75%,50% 100%,0 75%,0 25%);
    background:linear-gradient(180deg,#fbeec0,#f2cf7e);
    display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;
    padding:24px 16px;color:#5a3c08;z-index:2}
  .favo b{font-size:14.5px;line-height:1.2}
  .favo small{font-family:ui-monospace,monospace;font-size:11px;line-height:1.5;color:#7a5514}
  .favo .mel{font-size:19px;line-height:1.1}
  .favo.zangao{background:repeating-linear-gradient(45deg,#d8c9a3 0 14px,#b8a67e 14px 28px);color:#4a3a20}
  .favo.zangao .selo{font-family:ui-monospace,monospace;font-size:10.5px;font-weight:bold;color:#8e2f1c;
    border:2px solid #8e2f1c;border-radius:4px;padding:1px 6px;transform:rotate(-7deg);margin-top:3px}
  /* abelhas: corpo listrado, asa, voando do favo para a rainha */
  .abelha{position:absolute;width:26px;height:18px;border-radius:50%;z-index:4;pointer-events:none;
    background:repeating-linear-gradient(90deg,#f2b33d 0 6px,#3d2a08 6px 11px);
    box-shadow:0 2px 5px rgba(60,40,5,.4)}
  .abelha::before{content:"";position:absolute;left:5px;top:-9px;width:16px;height:11px;border-radius:50%;
    background:rgba(255,255,255,.75);transform:rotate(-24deg)}
  .abelha::after{content:"";position:absolute;right:-6px;top:6px;border:3px solid transparent;border-left:7px solid #3d2a08}
  @keyframes voo1{0%{transform:translate(0,0) rotate(8deg)}50%{transform:translate(120px,-46px) rotate(-6deg)}100%{transform:translate(0,0) rotate(8deg)}}
  @keyframes voo2{0%{transform:translate(0,0) rotate(-10deg)}50%{transform:translate(-130px,-30px) rotate(6deg)}100%{transform:translate(0,0) rotate(-10deg)}}
  @keyframes voo3{0%{transform:translate(0,0) rotate(4deg)}50%{transform:translate(70px,58px) rotate(-8deg)}100%{transform:translate(0,0) rotate(4deg)}}
  .resumo{display:flex;gap:24px;flex-wrap:wrap;justify-content:center;margin:14px 0 4px;
    font-family:ui-monospace,monospace;font-size:13.5px;color:#5a3c08}
  .resumo b{color:#8a5a12}
  table{width:100%;border-collapse:collapse;margin-top:18px;font-family:ui-monospace,monospace;font-size:13px}
  th{color:#7a5514;text-align:left;border-bottom:2px solid #8a5a12;padding:6px 8px;letter-spacing:1px}
  td{padding:6px 8px;border-bottom:1px solid rgba(138,90,18,.35);color:#4a3408}
  td.excluido{color:#8e2f1c;font-weight:bold}
  h2{letter-spacing:2px;text-transform:uppercase;font-size:16px;color:#7a5514;margin:28px 0 10px}
  .privacidade{font-size:14.5px;line-height:1.6;color:#5a3c08;background:rgba(255,250,230,.45);
    border-left:5px solid #c9821a;border-radius:0 6px 6px 0;padding:10px 14px}
  textarea{width:100%;min-height:210px;background:#fff8e2;color:#4a3408;border:2px solid #c9a24a;border-radius:6px;
    font-family:ui-monospace,monospace;font-size:12.5px;padding:10px}
  button{margin-top:10px;background:#c9821a;color:#fff8e2;border:2px solid #8a5a12;border-radius:24px;
    font-family:Georgia,serif;font-size:16px;letter-spacing:1px;padding:10px 26px;cursor:pointer;
    box-shadow:0 3px 0 #8a5a12}
  button:hover{background:#dd9426}
  button:active{transform:translateY(2px);box-shadow:0 1px 0 #8a5a12}
  .erro{color:#8e2f1c;font-family:ui-monospace,monospace;font-size:13px;margin-top:8px;white-space:pre-wrap}
  footer{margin-top:24px;font-size:12.5px;color:#7a5514;font-style:italic;text-align:center;line-height:1.6}
</style>
</head>
<body>
<div class="caixa">
  <div class="placa">
    <h1>🍯 Colmeia Federada · ARA 948</h1>
    <p>Aprendizado Federado — cada abelha treina no seu favo; só o mel (os pesos) chega à rainha.</p>
  </div>
  <div class="aviso">⚠ Simulação local rotulada: clientes fictícios, sem dados reais e sem rede neural.
  Os dados nunca saem do cliente porque nem existem — só pesos de brinquedo circulam, e só nesta
  máquina (127.0.0.1:9480). A “precisão” é um número didático derivado da perda, não acurácia real.</div>

  <div class="colmeia" id="colmeia"></div>
  <div class="resumo" id="resumo"></div>
  <table><thead><tr><th>Rodada</th><th>Perda MSE</th><th>Precisão de brinquedo</th><th>Aceitos</th><th>Excluídos</th></tr></thead>
  <tbody id="tabela"></tbody></table>

  <h2>Privacidade, sem propaganda</h2>
  <p class="privacidade">No aprendizado federado de verdade, os dados ficam no aparelho de cada
  cliente e só os pesos do modelo viajam para o servidor, que os combina por <b>FedAvg</b>
  (média ponderada pelo nº de exemplos). Isso evita centralizar dados pessoais — mas não é
  mágica: <b>pesos podem vazar informação</b> sobre os dados (existem ataques de inversão de
  gradiente), e sistemas reais somam <b>agregação segura</b> e <b>privacidade diferencial</b>.
  Nada disso está implementado aqui: esta colmeia é um modelo didático do fluxo, com detecção
  simples de cliente ruidoso pela norma do delta contra a mediana do grupo.</p>

  <h2>Montar outra colmeia</h2>
  <p style="color:#5a3c08;font-size:14.5px">Edite o JSON (clientes com exemplos, vetor alvo e ruído;
  rodadas; taxa de aprendizado; limiar do ruidoso) e solte as abelhas:</p>
  <textarea id="entrada" spellcheck="false"></textarea>
  <button id="treinar">Soltar as abelhas 🐝</button>
  <div class="erro" id="erro"></div>
  <footer>favo listrado = cliente ruidoso detectado e expulso da rodada · a rainha agrega por FedAvg ponderado por exemplos<br>
  os alvos/dados de cada cliente nunca aparecem na resposta da API — só nomes, normas e pesos agregados</footer>
</div>
<script>
var exemplo={clientes:[
 {nome:'Celular da Ana',exemplos:1200,alvo:[1.0,-0.5,0.8,0.2],ruido:0},
 {nome:'Celular do Bruno',exemplos:800,alvo:[0.9,-0.4,0.7,0.3],ruido:0},
 {nome:'Tablet da Clara',exemplos:2000,alvo:[1.1,-0.6,0.9,0.1],ruido:0},
 {nome:'Notebook do Diego',exemplos:500,alvo:[0.95,-0.45,0.75,0.25],ruido:0},
 {nome:'Celular da Elisa',exemplos:1500,alvo:[1.05,-0.55,0.85,0.15],ruido:0},
 {nome:'Aparelho do Zangão',exemplos:900,alvo:[1.0,-0.5,0.8,0.2],ruido:2.5}],
 rodadas:8,taxa_aprendizado:0.5,pesos_iniciais:[0,0,0,0],limiar_ruido:3};
document.getElementById('entrada').value=JSON.stringify(exemplo,null,1);
function fmt(v){return v.map(function(x){return x.toFixed(3)}).join(', ')}
function desenhar(r){
  var ultima=r.rodadas[r.rodadas.length-1];
  var detalhe={};
  ultima.detalhes.forEach(function(d){detalhe[d.nome]=d});
  var html='<div class="rainha"><div class="coroa">👑</div><b>Rainha</b>'+
    '<small>servidor FedAvg<br>pesos ['+fmt(r.pesos_finais)+']<br>perda '+r.perda_final.toFixed(6)+'</small></div>';
  var n=r.clientes.length;
  r.clientes.forEach(function(c,i){
    var ang=(i/n)*Math.PI*2-Math.PI/2;
    var x=50+Math.cos(ang)*36, y=50+Math.sin(ang)*37;
    var d=detalhe[c.nome]||{aceito:true,norma_delta:0};
    html+='<div class="favo'+(d.aceito?'':' zangao')+'" style="left:'+x+'%;top:'+y+'%">'+
      '<div class="mel">'+(d.aceito?'🍯':'🚫')+'</div><b>'+c.nome+'</b>'+
      '<small>'+c.exemplos+' exemplos locais<br>norma do delta '+d.norma_delta.toFixed(3)+'</small>'+
      (d.aceito?'':'<span class="selo">ZANGÃO EXPULSO</span>')+'</div>';
  });
  // três abelhas em voo entre favos e rainha
  html+='<div class="abelha" style="left:24%;top:30%;animation:voo1 5s ease-in-out infinite"></div>';
  html+='<div class="abelha" style="left:72%;top:26%;animation:voo2 6.5s ease-in-out infinite"></div>';
  html+='<div class="abelha" style="left:46%;top:74%;animation:voo3 5.8s ease-in-out infinite"></div>';
  document.getElementById('colmeia').innerHTML=html;
  document.getElementById('resumo').innerHTML=
    '<span>perda MSE <b>'+r.perda_inicial.toFixed(4)+' → '+r.perda_final.toFixed(6)+'</b></span>'+
    '<span>precisão de brinquedo <b>'+r.precisao_brinquedo_pct.toFixed(2)+'%</b></span>'+
    '<span>exclusões do ruidoso <b>'+r.total_exclusoes+'</b></span>'+
    '<span>rodadas <b>'+r.rodadas.length+'</b></span>';
  document.getElementById('tabela').innerHTML=r.rodadas.map(function(rd){
    return '<tr><td>'+rd.numero+'</td><td>'+rd.perda_mse.toFixed(6)+'</td><td>'+
      rd.precisao_brinquedo_pct.toFixed(2)+'%</td><td>'+rd.aceitos.length+
      ' ('+rd.exemplos_aceitos+' exemplos)</td><td class="'+(rd.excluidos.length?'excluido':'')+'">'+
      (rd.excluidos.join(', ')||'—')+'</td></tr>';
  }).join('');
}
async function carregar(){
  var r=await fetch('/api/demo'); desenhar(await r.json());
}
document.getElementById('treinar').onclick=async function(){
  var erro=document.getElementById('erro'); erro.textContent='';
  var corpo;
  try{ corpo=JSON.parse(document.getElementById('entrada').value); }
  catch(e){ erro.textContent='JSON inválido: '+e.message; return; }
  var r=await fetch('/api/treinar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(corpo)});
  var dados=await r.json();
  if(!r.ok){ erro.textContent='A rainha recusou: '+(dados.erro||r.status); return; }
  desenhar(dados);
};
carregar();
</script>
</body>
</html>
`

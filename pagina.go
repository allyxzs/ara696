package main

// Página do ARA 696: bolo de aniversário com velas acesas (clique para
// apagar/acender) e cartões de parabéns ao redor. Sem CDN.
const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 696 · Automações Sociais</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,'Times New Roman',serif;
background:#fdf3e3;color:#5b3a1e}
main{max-width:1100px;margin:0 auto;padding:28px 18px 44px}
h1{margin:0;font-size:30px}.sub{color:#9a7a55;margin:8px 0 10px}
.palco{position:relative;display:grid;grid-template-columns:1fr auto 1fr;gap:18px;
align-items:center;margin-top:18px}
@media(max-width:900px){.palco{grid-template-columns:1fr}}
.coluna{display:flex;flex-direction:column;gap:16px}
.cartao{background:#fffdf6;border-radius:6px;padding:16px 18px;
box-shadow:0 6px 14px rgba(91,58,30,.18);border-top:8px solid #c94f6d}
.cartao:nth-child(odd){transform:rotate(-1.6deg)}
.cartao:nth-child(even){transform:rotate(1.4deg);border-top-color:#2e7fb8}
.cartao b{font-size:17px}.cartao .quando{color:#c94f6d;font-weight:bold}
.cartao p{margin:8px 0 0;font-size:14.5px;line-height:1.45}
.cartao small{color:#9a7a55}
.bolo{text-align:center;padding:10px 6px}
.velas{display:flex;gap:26px;justify-content:center;margin-bottom:-6px}
.vela{cursor:pointer;background:none;border:none;padding:0}
.chama{width:16px;height:26px;margin:0 auto;border-radius:50% 50% 50% 50%/62% 62% 38% 38%;
background:radial-gradient(circle at 50% 72%,#fff3b0 0 26%,#f2b13c 55%,#e07b39 100%);
box-shadow:0 0 18px 6px rgba(242,177,60,.55);animation:tremula .5s infinite alternate}
@keyframes tremula{from{transform:scale(1) rotate(-2deg)}to{transform:scale(1.08,1.14) rotate(2deg)}}
.apagada .chama{background:#cbbd9c;box-shadow:none;animation:none;height:10px}
.pavio{width:3px;height:10px;background:#5b3a1e;margin:0 auto}
.corpo-vela{width:16px;height:64px;margin:0 auto;border-radius:4px;
background:repeating-linear-gradient(45deg,#fff 0 8px,#f2b8c6 8px 16px)}
.cobertura{width:330px;max-width:86vw;height:54px;margin:0 auto;background:#fff7ee;
border-radius:26px 26px 12px 12px;box-shadow:inset 0 -12px 0 #f6d9e2;position:relative}
.cobertura i{position:absolute;width:14px;height:22px;background:#fff7ee;border-radius:0 0 8px 8px}
.camada{width:330px;max-width:86vw;height:78px;margin:0 auto;
background:repeating-linear-gradient(90deg,#8a4b2a 0 46px,#7c4225 46px 48px)}
.camada.meio{width:372px;background:repeating-linear-gradient(90deg,#c94f6d 0 46px,#b8435f 46px 48px)}
.camada.base{width:414px;height:88px;background:repeating-linear-gradient(90deg,#e8a13c 0 46px,#d9932f 46px 48px);
border-radius:0 0 14px 14px}
.prato{width:470px;max-width:94vw;height:22px;margin:6px auto 0;background:#d9c6a5;border-radius:50%}
.dica{color:#9a7a55;font-style:italic;margin-top:14px}
.painel{background:#fffdf6;border-radius:12px;padding:20px 24px;margin-top:28px;
box-shadow:0 6px 14px rgba(91,58,30,.14);white-space:pre-wrap;
font-family:'Courier New',monospace;font-size:14px;line-height:1.55}
</style></head><body><main>
<h1>🎂 ARA 696 · Automações Sociais</h1>
<p class="sub">Aniversários, mensagens e encontros nunca esquecidos — os cartões
são sugestões para você copiar; <b>nada é enviado</b> a ninguém.</p>
<div class="palco">
 <div class="coluna" id="esquerda"></div>
 <div class="bolo">
  <div class="velas" id="velas"></div>
  <div class="cobertura"><i style="left:36px"></i><i style="left:120px;height:30px"></i>
   <i style="left:210px"></i><i style="left:282px;height:28px"></i></div>
  <div class="camada"></div><div class="camada meio"></div><div class="camada base"></div>
  <div class="prato"></div>
  <p class="dica">clique numa vela para apagar — clique de novo para reacender 🕯️</p>
 </div>
 <div class="coluna" id="direita"></div>
</div>
<div class="painel" id="painel">Carregando a agenda social…</div>
<p class="sub">100% local em 127.0.0.1:6960 · sem rede externa · seus contatos ficam na sua máquina</p>
</main>
<script>
const velas=document.getElementById('velas');
for(let i=0;i<5;i++){
 const v=document.createElement('button');v.className='vela';v.title='apagar/acender';
 v.innerHTML='<div class="chama"></div><div class="pavio"></div><div class="corpo-vela"></div>';
 v.onclick=()=>v.classList.toggle('apagada');velas.appendChild(v);}
fetch('/api/demo').then(r=>r.json()).then(d=>{
 document.getElementById('painel').textContent=d.texto;
 d.aniversarios.forEach((a,i)=>{
  const c=document.createElement('article');c.className='cartao';
  const quando=a.em_dias===0?'HOJE! 🎉':(a.em_dias===1?'amanhã':'em '+a.em_dias+' dias');
  c.innerHTML='<b></b> <span class="quando"></span><p></p>'+
   '<small>sugestão de mensagem — nada foi enviado</small>';
  c.querySelector('b').textContent='🎂 '+a.nome+(a.faz_anos?' · faz '+a.faz_anos+' anos':'');
  c.querySelector('.quando').textContent=a.data+' ('+quando+')';
  c.querySelector('p').textContent=a.sugestao_mensagem;
  document.getElementById(i%2?'direita':'esquerda').appendChild(c);});
});
</script></body></html>
`

package main

// pagina.go — a MESA DE PROVA do ateliê de letreiros: tampo de papel
// kraft com régua de metal na borda, folha de prova presa com fita,
// carimbo de madeira, potes de tinta e o leque de amostras aberto.
// Trocar nome/cor/harmonia e "carimbar" regenera tudo via API local.

func paginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 804 · Design de Marcas — mesa de prova</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; color: #3d2c17;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(0deg, rgba(90,67,38,.05) 0 2px, transparent 2px 7px),
      repeating-linear-gradient(90deg, rgba(90,67,38,.04) 0 2px, transparent 2px 9px),
      radial-gradient(ellipse at 30% 20%, #d9bc8c, #c8a878 55%, #b08d58);
    padding: 0 18px 34px;
  }
  /* régua de metal na borda superior da mesa */
  .regua {
    height: 34px; margin: 0 -18px 20px; position: relative;
    background: linear-gradient(#e8e2d2, #cfc6ae 60%, #b7ab8d);
    border-bottom: 2px solid #8a7a58; box-shadow: 0 3px 8px rgba(61,44,23,.35);
    background-image:
      repeating-linear-gradient(90deg, #6d5c3d 0 1px, transparent 1px 12px),
      repeating-linear-gradient(90deg, #6d5c3d 0 1.6px, transparent 1.6px 60px),
      linear-gradient(#e8e2d2, #cfc6ae 60%, #b7ab8d);
    background-size: 100% 11px, 100% 20px, 100% 100%;
    background-repeat: no-repeat;
  }
  .regua span { position: absolute; top: 20px; font-size: 10px; color: #6d5c3d; font-family: monospace; }
  header { text-align: center; margin-bottom: 16px; }
  header h1 { margin: 0; font-size: 34px; letter-spacing: .04em; text-shadow: 0 1px 0 #ecd9ae; }
  header p { margin: 4px 0 0; font-style: italic; color: #5a4326; }
  .mesa { display: flex; gap: 26px; align-items: flex-start; justify-content: center; flex-wrap: wrap; max-width: 1180px; margin: 0 auto; }
  /* folha de prova presa com fita crepe */
  .folha {
    position: relative; width: 430px; max-width: 94vw; padding: 34px 34px 26px;
    background: linear-gradient(#fdf8ec, #f7efdb);
    box-shadow: 0 14px 30px rgba(61,44,23,.4), 0 2px 0 #e4d5b4;
    transform: rotate(-.7deg);
  }
  .folha::before, .folha::after {
    content: ""; position: absolute; width: 110px; height: 28px; top: -13px;
    background: rgba(232,214,160,.75); border-left: 1px dashed rgba(138,107,66,.5);
    border-right: 1px dashed rgba(138,107,66,.5);
  }
  .folha::before { left: 26px; transform: rotate(-38deg); }
  .folha::after { right: 26px; transform: rotate(38deg); }
  .folha .carimbo-topo {
    display: inline-block; border: 2px solid #a33b22; color: #a33b22; border-radius: 4px;
    padding: 2px 10px; font-family: monospace; font-size: 12px; letter-spacing: .18em;
    transform: rotate(-3deg); opacity: .85;
  }
  #monograma { width: 240px; height: 240px; margin: 10px auto 2px; display: block; }
  #monograma svg { width: 100%; height: 100%; }
  .folha h2 { text-align: center; margin: 4px 0 0; font-size: 30px; }
  .folha .slogan { text-align: center; font-style: italic; color: #5a4326; margin: 4px 0 12px; }
  .folha .ficha { font-family: monospace; font-size: 12.5px; border-top: 1px dashed #b39b6d; padding-top: 10px; line-height: 1.7; }
  .escala { margin-top: 10px; border-top: 1px dashed #b39b6d; padding-top: 8px; }
  .escala div { display: flex; align-items: baseline; gap: 12px; }
  .escala small { font-family: monospace; color: #8a6b42; width: 118px; flex: none; }
  /* coluna da direita: leque + potes + formulário no bloco de pedidos */
  .lado { width: 430px; max-width: 94vw; }
  .leque { position: relative; height: 300px; margin-bottom: 6px; }
  .amostra {
    position: absolute; left: 50%; bottom: 8px; width: 92px; height: 252px; margin-left: -46px;
    border-radius: 9px 9px 4px 4px; border: 1.5px solid rgba(61,44,23,.55);
    transform-origin: 50% 96%; box-shadow: 3px 6px 14px rgba(61,44,23,.35);
    transition: transform .45s ease; cursor: pointer;
  }
  .amostra .rotulo { background: #f7f0df; border-radius: 8px 8px 0 0; padding: 7px 6px; text-align: center; }
  .amostra .rotulo b { display: block; font-size: 11.5px; line-height: 1.25; }
  .amostra .rotulo code { font-size: 11px; }
  .amostra .rotulo small { display: block; color: #5a4326; font-size: 10.5px; }
  .rebite {
    position: absolute; left: 50%; bottom: 2px; width: 30px; height: 30px; margin-left: -15px;
    border-radius: 50%; background: radial-gradient(circle at 38% 34%, #d9c08a, #8a6b42 70%);
    border: 2px solid #5a4326; z-index: 9;
  }
  .potes { display: flex; gap: 14px; justify-content: center; margin: 2px 0 16px; }
  .pote { width: 52px; text-align: center; font-size: 10.5px; font-family: monospace; color: #5a4326; }
  .pote i {
    display: block; width: 46px; height: 38px; margin: 0 auto 3px; border-radius: 6px 6px 9px 9px;
    border: 2px solid rgba(61,44,23,.6); box-shadow: inset 0 7px 0 rgba(255,255,255,.35), 0 4px 8px rgba(61,44,23,.3);
  }
  .bloco {
    background: repeating-linear-gradient(#fdf6e3 0 30px, #e7d9b8 30px 31px);
    border: 1px solid #b39b6d; box-shadow: 0 10px 22px rgba(61,44,23,.35);
    padding: 16px 20px 18px; transform: rotate(.5deg);
  }
  .bloco h3 { margin: 0 0 10px; font-size: 17px; letter-spacing: .06em; }
  .bloco label { display: block; font-size: 13px; margin: 10px 0 3px; color: #5a4326; }
  .bloco input[type=text], .bloco select {
    width: 100%; padding: 8px 10px; font: inherit; font-size: 16px; color: #3d2c17;
    background: rgba(255,255,255,.55); border: none; border-bottom: 2px solid #a33b22; outline: none;
  }
  .linha-cor { display: flex; gap: 12px; align-items: flex-end; }
  .linha-cor .cresce { flex: 1; }
  input[type=color] { width: 58px; height: 42px; border: 2px solid #8a6b42; border-radius: 8px; background: #f7f0df; padding: 3px; cursor: pointer; }
  button.carimbar {
    margin-top: 16px; width: 100%; padding: 13px; cursor: pointer;
    font: inherit; font-size: 18px; letter-spacing: .14em; color: #fdf8ec;
    background: linear-gradient(#8a5a33, #6d4423); border: none; border-radius: 8px;
    box-shadow: 0 5px 0 #4c2f16, 0 9px 16px rgba(61,44,23,.4);
  }
  button.carimbar:active { transform: translateY(4px); box-shadow: 0 1px 0 #4c2f16; }
  .acoes { display: flex; gap: 10px; margin-top: 10px; }
  .acoes button {
    flex: 1; padding: 8px; font: inherit; font-size: 13.5px; cursor: pointer;
    background: transparent; border: 1.5px dashed #8a6b42; border-radius: 6px; color: #5a4326;
  }
  #nomes { margin: 12px 0 0; padding: 0; list-style: none; font-size: 14px; line-height: 1.55; }
  #nomes b { color: #7c2d16; }
  #erro { color: #a33b22; font-style: italic; min-height: 1.2em; margin: 8px 0 0; }
  footer { text-align: center; margin-top: 24px; color: #5a4326; font-size: 13px; font-style: italic; }
</style>
</head>
<body>
<div class="regua" id="regua"></div>
<header>
  <h1>ARA 804 · Design de Marcas</h1>
  <p>mesa de prova do ateliê de letreiros — da ideia ao letreiro, sem sair da mesa</p>
</header>
<main class="mesa">
  <section class="folha" aria-label="Folha de prova da marca">
    <span class="carimbo-topo">PROVA Nº 804</span>
    <div id="monograma"></div>
    <h2 id="nome-marca">Café Aurora</h2>
    <p class="slogan" id="slogan"></p>
    <div class="ficha" id="ficha"></div>
    <div class="escala" id="escala"></div>
  </section>
  <section class="lado">
    <div class="leque" id="leque" aria-label="Leque de amostras de tinta"></div>
    <div class="potes" id="potes"></div>
    <form class="bloco" id="pedido">
      <h3>BLOCO DE PEDIDOS</h3>
      <label for="nome">Nome da marca</label>
      <input type="text" id="nome" value="Café Aurora" maxlength="60" autocomplete="off">
      <div class="linha-cor">
        <div class="cresce">
          <label for="cor">Cor base (tinta)</label>
          <input type="text" id="cor" value="#C7512C" maxlength="7" autocomplete="off" spellcheck="false">
        </div>
        <input type="color" id="cor-picker" value="#C7512C" aria-label="Escolher cor">
      </div>
      <label for="harmonia">Harmonia do leque</label>
      <select id="harmonia">
        <option value="analoga">Análoga (vizinhas ±30°)</option>
        <option value="complementar">Complementar (oposta 180°)</option>
        <option value="triadica">Triádica (120° / 240°)</option>
      </select>
      <button class="carimbar" type="submit">CARIMBAR IDENTIDADE</button>
      <div class="acoes">
        <button type="button" id="baixar-folha">baixar folha de marca (.svg)</button>
        <button type="button" id="baixar-logo">baixar monograma (.svg)</button>
      </div>
      <p id="erro"></p>
      <ul id="nomes"></ul>
    </form>
  </section>
</main>
<footer>ferramenta local e privada — a ideia não sai desta máquina · porta 8040</footer>
<script>
"use strict";
const $ = id => document.getElementById(id);
let atual = null;
// números da régua
for (let i = 0; i <= 20; i++) {
  const s = document.createElement("span");
  s.textContent = i; s.style.left = (i * 60 + 2) + "px";
  $("regua").appendChild(s);
}
function baixar(nome, conteudo) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([conteudo], { type: "image/svg+xml" }));
  a.download = nome; a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 4000);
}
function mostrar(id) {
  atual = id;
  $("monograma").innerHTML = id.monograma_svg;
  $("nome-marca").textContent = id.nome;
  $("slogan").textContent = id.sugestoes[0].slogan;
  $("ficha").innerHTML =
    "iniciais <b>" + id.iniciais + "</b> · forma <b>" + id.forma.nome + "</b><br>" +
    id.forma.descricao + "<br>" +
    "tinta base <b>" + id.cor_base + "</b> (" + id.nome_da_cor + ") · harmonia " + id.harmonia;
  $("escala").innerHTML = id.tipografia.map(d =>
    "<div><small>" + d.nome + " " + d.px.toFixed(1) + "px</small>" +
    "<span style='font-size:" + Math.min(d.px, 34) + "px'>Ag " + id.iniciais + "</span></div>").join("");
  const angulos = [-52, -26, 0, 26, 52];
  $("leque").innerHTML = id.paleta.map((a, i) =>
    "<div class='amostra' title='usar como cor base' data-hex='" + a.hex + "' style='background:" + a.hex +
    ";transform:rotate(" + angulos[i] + "deg);z-index:" + (5 - Math.abs(i - 2)) + "'>" +
    "<div class='rotulo'><b>" + a.nome + "</b><code>" + a.hex + "</code>" +
    "<small>contraste " + a.contraste_sobre_branco.toFixed(2) + " · " + a.nivel_sobre_branco + "</small></div></div>"
  ).join("") + "<div class='rebite'></div>";
  document.querySelectorAll(".amostra").forEach(el =>
    el.addEventListener("click", () => { $("cor").value = el.dataset.hex; $("cor-picker").value = el.dataset.hex; carimbar(); }));
  $("potes").innerHTML = id.paleta.map(a =>
    "<div class='pote'><i style='background:" + a.hex + "'></i>" + a.papel + "</div>").join("");
  $("nomes").innerHTML = id.sugestoes.map(s =>
    "<li><b>" + s.nome + "</b> — " + s.slogan + "</li>").join("");
}
async function carimbar() {
  $("erro").textContent = "";
  try {
    const r = await fetch("/api/marca", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ nome: $("nome").value, cor: $("cor").value, harmonia: $("harmonia").value })
    });
    const dados = await r.json();
    if (!r.ok) throw new Error(dados.erro || "a mesa recusou o pedido");
    mostrar(dados);
  } catch (e) { $("erro").textContent = e.message; }
}
$("pedido").addEventListener("submit", ev => { ev.preventDefault(); carimbar(); });
$("cor-picker").addEventListener("input", ev => { $("cor").value = ev.target.value.toUpperCase(); });
$("harmonia").addEventListener("change", carimbar);
$("baixar-folha").addEventListener("click", () => atual && baixar("folha-de-marca.svg", atual.folha_svg));
$("baixar-logo").addEventListener("click", () => atual && baixar("monograma.svg", atual.monograma_svg));
fetch("/api/demo").then(r => r.json()).then(mostrar)
  .catch(() => { $("erro").textContent = "não consegui ler a prova da demo"; });
</script>
</body>
</html>`
}

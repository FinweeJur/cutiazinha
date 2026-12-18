// Teste ponta a ponta da Cutiazinha: core real (com LLM falso) + interface + axe-core.
// Uso: npm run build && npm run test:e2e
// Variáveis: CAPTURAS=pasta (salva screenshots em 2x), MANTER=1 (não apaga os dados).
import { spawn, execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
import { mkdtempSync, readFileSync, statSync, readdirSync, rmSync, mkdirSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { randomBytes } from 'node:crypto';
import { createServer } from 'node:http';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');
const caminhoAxe = require.resolve('axe-core/axe.min.js');

const aqui = dirname(fileURLToPath(import.meta.url));
const raiz = resolve(aqui, '..', '..');
const dist = resolve(aqui, '..', 'dist');
const dados = mkdtempSync(join(tmpdir(), 'cutiazinha-e2e-'));
const binario = join(dados, 'cutiazinha-core');
const porta = 18000 + Math.floor(Math.random() * 1000);
const token = randomBytes(24).toString('hex');
const base = `http://127.0.0.1:${porta}`;
const capturas = process.env.CAPTURAS ? resolve(process.env.CAPTURAS) : '';
const SEGREDO = 'mensagem secreta e2e 7f3a';

let falhas = 0;
let total = 0;
async function caso(nome, fn) {
  total++;
  try {
    await fn();
    console.log(`  ✅ ${nome}`);
  } catch (e) {
    falhas++;
    console.log(`  ❌ ${nome}\n     ${String(e?.stack ?? e).split('\n').slice(0, 14).join('\n     ')}`);
  }
}
function confere(cond, msg) {
  if (!cond) throw new Error(msg);
}

async function axe(page, contexto, rotulo) {
  if (!(await page.evaluate(() => typeof window.axe !== 'undefined'))) await page.addScriptTag({ path: caminhoAxe });
  const r = await page.evaluate(async (ctx) => {
    // eslint-disable-next-line no-undef
    const res = await window.axe.run(ctx ?? document, { resultTypes: ['violations'] });
    return res.violations.map((v) => ({ id: v.id, impacto: v.impact, alvos: v.nodes.slice(0, 3).map((n) => n.target.join(' ')) }));
  }, contexto);
  const graves = r.filter((v) => v.impacto === 'serious' || v.impacto === 'critical');
  const leves = r.filter((v) => !graves.includes(v));
  if (leves.length) console.log(`     (axe ${rotulo}: avisos menores: ${leves.map((v) => v.id).join(', ')})`);
  confere(graves.length === 0, `axe ${rotulo}: ${JSON.stringify(graves, null, 1)}`);
}

async function captura(page, nome) {
  if (!capturas) return;
  mkdirSync(capturas, { recursive: true });
  await page.screenshot({ path: join(capturas, `${nome}.png`) });
}

// Ollama falso: responde versão, lista de modelos e um download com progresso.
const modelosFalsos = [];
const ollamaFalso = createServer((req, res) => {
  if (req.url === '/api/version') return res.end('{"version":"0.9.0"}');
  if (req.url === '/api/tags') return res.end(JSON.stringify({ models: modelosFalsos.map((name) => ({ name, size: 2e9 })) }));
  if (req.url === '/api/pull' && req.method === 'POST') {
    let corpo = '';
    req.on('data', (d) => (corpo += d));
    req.on('end', async () => {
      const { model } = JSON.parse(corpo);
      res.writeHead(200, { 'Content-Type': 'application/x-ndjson' });
      for (const completed of [0, 30, 60, 100]) {
        res.write(JSON.stringify({ status: 'pulling abc123', total: 100, completed }) + '\n');
        await new Promise((r) => setTimeout(r, 80));
      }
      modelosFalsos.push(model);
      res.end(JSON.stringify({ status: 'success' }) + '\n');
    });
    return;
  }
  res.writeHead(404).end();
});
await new Promise((r) => ollamaFalso.listen(0, '127.0.0.1', r));
const urlOllamaFalso = `http://127.0.0.1:${ollamaFalso.address().port}`;

console.log('🔨 Compilando o core…');
execFileSync('go', ['build', '-o', binario, './core'], { cwd: raiz, stdio: 'inherit' });

console.log(`🦝 Subindo o core em ${base} (LLM falso)…`);
const core = spawn(binario, [], {
  env: {
    ...process.env,
    CUTIAZINHA_MOCK: '1',
    CUTIAZINHA_DADOS: dados,
    CUTIAZINHA_UI_DIR: dist,
    CUTIAZINHA_TOKEN: token,
    CUTIAZINHA_PORT: String(porta),
    CUTIAZINHA_HOST: '127.0.0.1',
  },
  stdio: ['ignore', 'pipe', 'pipe'],
});
let logCore = '';
core.stdout.on('data', (d) => (logCore += d));
core.stderr.on('data', (d) => (logCore += d));

let subiu = false;
for (let i = 0; i < 100 && !subiu; i++) {
  try {
    subiu = (await fetch(`${base}/api/health`)).ok;
  } catch {
    /* ainda subindo */
  }
  if (!subiu) await new Promise((r) => setTimeout(r, 100));
}
if (!subiu) {
  core.kill('SIGTERM');
  throw new Error(`o core não subiu em 10 s:\n${logCore}`);
}

// O E2E não depende da porta 11434: aponta o Ollama para uma porta fechada.
const fechado = createServer();
await new Promise((r) => fechado.listen(0, '127.0.0.1', r));
const urlFechada = `http://127.0.0.1:${fechado.address().port}`;
await new Promise((r) => fechado.close(r));
{
  const r = await fetch(`${base}/api/config`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
    body: JSON.stringify({ ollama_base_url: urlFechada }),
  });
  if (!r.ok) throw new Error(`não consegui configurar o Ollama fechado: ${r.status}`);
}

const navegador = await chromium.launch();
// bypassCSP só para injetar o axe-core: a CSP real é conferida num caso separado.
const contexto = await navegador.newContext({ viewport: { width: 1280, height: 800 }, deviceScaleFactor: capturas ? 2 : 1, bypassCSP: true });
const page = await contexto.newPage();
const errosConsole = [];
page.on('console', (m) => m.type() === 'error' && errosConsole.push(m.text()));
page.on('pageerror', (e) => errosConsole.push(String(e)));
const respostasRuins = [];
page.on('response', (r) => {
  if (r.url().includes('/api/') && r.status() >= 400) respostasRuins.push(`${r.request().method()} ${new URL(r.url()).pathname} → ${r.status()}`);
});

try {
  console.log('🧪 Casos:');

  await caso('API sem token responde 401', async () => {
    const r = await fetch(`${base}/api/config`);
    confere(r.status === 401, `status ${r.status}`);
  });

  await caso('abre a interface com token no fragmento e limpa a URL', async () => {
    await page.goto(`${base}/#token=${token}`);
    await page.getByRole('heading', { name: /Boas-vindas/ }).waitFor();
    confere((await page.title()) === 'Cutiazinha', 'título');
    confere((await page.getAttribute('html', 'lang')) === 'pt-BR', 'lang');
    confere(!page.url().includes(token), 'token ficou na URL');
  });

  await caso('primeiro uso: sem Ollama explica a instalação; com Ollama baixa um modelo', async () => {
    const d = page.getByRole('dialog', { name: 'Vamos preparar a IA no seu computador' });
    await d.waitFor();
    await d.getByText(/Ainda não encontrei o Ollama/).waitFor();
    await d.getByRole('heading', { name: 'Como instalar o Ollama' }).waitFor();
    const comecarDesligado = d.getByRole('button', { name: 'Começar a conversar' });
    confere((await comecarDesligado.getAttribute('aria-disabled')) === 'true', 'Começar deveria estar desligado sem Ollama');
    confere(await page.evaluate(() => !!document.activeElement?.hasAttribute('data-foco-inicial')), 'foco inicial deveria estar no texto de introdução');
    for (const tema of ['claro', 'alto-contraste']) {
      await page.evaluate((t) => (document.documentElement.dataset.tema = t), tema);
      await axe(page, '[role="dialog"]', `primeiro-uso/${tema}`);
    }
    await page.evaluate(() => (document.documentElement.dataset.tema = 'claro'));
    await captura(page, 'primeiro-uso-sem-ollama');

    // "Outro computador da casa": aponta para o Ollama falso.
    await d.getByText('O Ollama está em outro computador da sua casa?').click();
    await d.getByLabel('Endereço do Ollama').fill(urlOllamaFalso);
    confere((await d.getByLabel('Endereço do Ollama').inputValue()) === urlOllamaFalso, 'endereço não preenchido');
    await d.getByRole('button', { name: 'Usar este endereço' }).click();
    await d.getByText(/Encontrei o Ollama \(versão 0\.9\.0\)/).waitFor();
    await d.getByText(/ainda não tem nenhum modelo/).waitFor();
    await axe(page, '[role="dialog"]', 'primeiro-uso/com-ollama');

    await d.getByRole('button', { name: 'Baixar llama3.2:3b' }).click();
    await d.getByRole('radio', { name: 'llama3.2:3b' }).waitFor();
    const comecar = d.getByRole('button', { name: 'Começar a conversar' });
    await page.waitForFunction(() => {
      const b = [...document.querySelectorAll('[role="dialog"] button')].find((x) => x.textContent === 'Começar a conversar');
      return b?.getAttribute('aria-disabled') === 'false';
    });
    await captura(page, 'primeiro-uso-pronto');
    await comecar.click();
    await d.waitFor({ state: 'detached' });
    await page.waitForFunction(() => document.activeElement?.id === 'campo-mensagem');

    const h = { Authorization: `Bearer ${token}` };
    const cfg = await (await fetch(`${base}/api/config`, { headers: h })).json();
    confere(cfg.modelo_local === 'llama3.2:3b', `modelo_local: ${cfg.modelo_local}`);
    confere(cfg.primeiro_uso_concluido === '1', 'primeiro uso não ficou concluído');
    confere(cfg.roteamento_modo !== 'auto' && cfg.roteamento_modo !== 'remoto', `modo mudou sem escolha: ${cfg.roteamento_modo}`);
    const est = await (await fetch(`${base}/api/local/estado`, { headers: h })).json();
    confere(est.concluido && est.pronto, `estado: ${JSON.stringify(est)}`);
  });

  await caso('cabeçalhos de segurança na UI (CSP, nosniff)', async () => {
    const r = await fetch(`${base}/`);
    const csp = r.headers.get('content-security-policy') ?? '';
    confere(csp.includes("default-src 'self'"), `CSP: ${csp}`);
    confere(r.headers.get('x-content-type-options') === 'nosniff', 'nosniff');
  });

  for (const tema of ['claro', 'escuro', 'alto-contraste']) {
    await caso(`axe sem violações graves — tela inicial, tema ${tema}`, async () => {
      await page.evaluate((t) => (document.documentElement.dataset.tema = t), tema);
      await axe(page, null, `inicial/${tema}`);
      await captura(page, `inicio-${tema}`);
    });
  }
  await page.evaluate(() => (document.documentElement.dataset.tema = 'claro'));

  await caso('teclado: 1º Tab mostra "Pular para a conversa" e Enter leva ao conteúdo', async () => {
    // Recarrega para começar do topo; o assistente de primeiro uso não volta.
    const estadoVeio = page.waitForResponse((r) => r.url().includes('/api/local/estado'));
    await page.reload();
    await page.getByRole('heading', { name: /Boas-vindas/ }).waitFor();
    await estadoVeio;
    await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
    confere((await page.getByRole('dialog').count()) === 0, 'o assistente de primeiro uso reapareceu');
    await page.keyboard.press('Tab');
    const ativo = await page.evaluate(() => document.activeElement?.textContent);
    confere(ativo === 'Pular para a conversa', `foco em: ${ativo}`);
    await page.keyboard.press('Enter');
    const id = await page.evaluate(() => document.activeElement?.id);
    confere(id === 'conteudo', `foco em #${id}`);
  });

  await caso('conversa: envia com Enter, recebe resposta em streaming e anuncia uma vez', async () => {
    await page.keyboard.press('Control+/');
    await page.keyboard.type(SEGREDO);
    await page.keyboard.press('Enter');
    const resposta = page.getByRole('article', { name: 'Cutiazinha respondeu' });
    await resposta.getByText(SEGREDO).first().waitFor({ timeout: 10000 });
    await page.getByRole('button', { name: 'Enviar mensagem' }).waitFor();
    await resposta.getByText(/Respondido por Demo local/).waitFor();
    const anuncio = await page.getByTestId('anunciador').textContent();
    confere(anuncio.includes('Resposta pronta.'), `anúncio: ${anuncio}`);
    await page.getByText(/tokens enviados/).waitFor();
  });

  await caso('axe sem violações graves — conversa com resposta (claro e alto contraste)', async () => {
    await axe(page, null, 'conversa/claro');
    await captura(page, 'conversa-claro');
    await page.evaluate(() => (document.documentElement.dataset.tema = 'alto-contraste'));
    await axe(page, null, 'conversa/alto-contraste');
    await captura(page, 'conversa-alto-contraste');
    await page.evaluate(() => (document.documentElement.dataset.tema = 'claro'));
  });

  await caso('histórico persiste depois de recarregar e reabre a conversa', async () => {
    await page.reload();
    const nav = page.getByRole('navigation', { name: 'Conversas' });
    await nav.getByRole('button', { name: SEGREDO.slice(0, 20), exact: false }).first().click();
    await page.getByRole('article', { name: 'Cutiazinha respondeu' }).first().waitFor();
    const n = await page.getByRole('article').count();
    confere(n === 2, `mensagens: ${n}`);
  });

  await caso('renomeia a conversa pelo teclado', async () => {
    await page.getByRole('button', { name: /^Renomear conversa/ }).first().click();
    const campo = page.getByLabel('Novo título da conversa');
    await campo.fill('Teste de acessibilidade');
    await page.keyboard.press('Enter');
    await page.getByRole('button', { name: 'Teste de acessibilidade', exact: true }).waitFor();
  });

  await caso('Configurações: Ctrl+, abre diálogo; abas com setas; axe em cada aba; Esc fecha e devolve foco', async () => {
    await page.getByRole('button', { name: 'Abrir configurações' }).focus();
    await page.keyboard.press('Control+,');
    const dialogo = page.getByRole('dialog', { name: 'Configurações' });
    await dialogo.waitFor();
    const abas = ['Geral', 'Provedores de IA', 'Ferramentas', 'Acessibilidade', 'Privacidade'];
    await dialogo.getByRole('tab', { name: 'Geral' }).focus();
    for (let i = 0; i < abas.length; i++) {
      if (i > 0) await page.keyboard.press('ArrowRight');
      const sel = await dialogo.getByRole('tab', { name: abas[i] }).getAttribute('aria-selected');
      confere(sel === 'true', `aba ${abas[i]} não selecionada`);
      await dialogo.getByRole('tabpanel').waitFor();
      await axe(page, '[role="dialog"]', `config/${abas[i]}`);
      if (abas[i] === 'Acessibilidade') await captura(page, 'config-acessibilidade');
    }
    await page.keyboard.press('Escape');
    await dialogo.waitFor({ state: 'detached' });
    const foco = await page.evaluate(() => document.activeElement?.getAttribute('aria-label'));
    confere(foco === 'Abrir configurações', `foco voltou para: ${foco}`);
  });

  await caso('chaves de API ficam mascaradas e cifradas', async () => {
    const h = { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' };
    const r = await fetch(`${base}/api/config`, { method: 'POST', headers: h, body: JSON.stringify({ deepseek_api_key: 'sk-e2e-segredo-123456' }) });
    confere(r.ok, `salvar: ${r.status}`);
    const cfg = await (await fetch(`${base}/api/config`, { headers: h })).json();
    confere(cfg.deepseek_api_key && !cfg.deepseek_api_key.includes('segredo'), `não mascarou: ${cfg.deepseek_api_key}`);
  });

  await caso('preferências: fonte 200% e alto contraste aplicados sem rolagem horizontal', async () => {
    await page.keyboard.press('Control+,');
    const dialogo = page.getByRole('dialog', { name: 'Configurações' });
    await dialogo.getByRole('tab', { name: 'Acessibilidade' }).click();
    await dialogo.getByLabel('Tema de cores').selectOption('alto-contraste');
    await dialogo.getByLabel(/Tamanho do texto/).fill('200');
    await dialogo.getByLabel(/fonte de alta legibilidade/).check();
    await page.keyboard.press('Escape');
    const estado = await page.evaluate(() => ({
      tema: document.documentElement.dataset.tema,
      escala: document.documentElement.style.getPropertyValue('--escala-fonte'),
      legivel: document.documentElement.classList.contains('fonte-legivel'),
      rola: document.documentElement.scrollWidth > window.innerWidth,
    }));
    confere(estado.tema === 'alto-contraste' && estado.escala === '2' && estado.legivel, JSON.stringify(estado));
    confere(!estado.rola, 'rolagem horizontal em 200%');
    await axe(page, null, 'fonte200/alto-contraste');
    await captura(page, 'fonte-200-alto-contraste');
    await page.reload();
    await page.waitForFunction(() => document.documentElement.dataset.tema === 'alto-contraste', null, { timeout: 5000 }).catch(() => undefined);
    const tema = await page.evaluate(() => document.documentElement.dataset.tema);
    confere(tema === 'alto-contraste', `preferência não persistiu: ${tema}; respostas com erro: ${respostasRuins.join(', ')}`);
  });

  await caso('celular (320 px): sem rolagem horizontal; menu abre e fecha', async () => {
    const cel = await navegador.newPage({ viewport: { width: 320, height: 640 } });
    await cel.goto(`${base}/#token=${token}`);
    const abrir = cel.getByRole('button', { name: 'Abrir menu de conversas' });
    confere((await abrir.getAttribute('aria-expanded')) === 'false', 'menu deveria começar fechado no celular');
    await abrir.click();
    const nav = cel.getByRole('navigation', { name: 'Conversas' });
    await nav.waitFor();
    // Foco preso no menu sobreposto: Tab não sai dele.
    for (let i = 0; i < 6; i++) await cel.keyboard.press('Tab');
    const dentro = await cel.evaluate(() => !!document.activeElement?.closest('#menu-conversas'));
    confere(dentro, 'foco escapou do menu sobreposto');
    // Esc fecha e o foco volta ao botão do menu.
    await cel.keyboard.press('Escape');
    await nav.waitFor({ state: 'detached' });
    const foco = await cel.evaluate(() => document.activeElement?.getAttribute('aria-label'));
    confere(foco === 'Abrir menu de conversas', `foco depois de fechar: ${foco}`);
    await abrir.click();
    await nav.getByRole('button', { name: 'Fechar menu de conversas' }).click();
    await nav.waitFor({ state: 'detached' });
    await cel.getByRole('textbox', { name: 'Mensagem para a Cutiazinha' }).waitFor();
    const rola = await cel.evaluate(() => document.documentElement.scrollWidth > window.innerWidth);
    confere(!rola, 'rolagem horizontal em 320px');
    await cel.close();
  });

  await caso('modo padrão é local: a nuvem fica de fora da comparação', async () => {
    const h = { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' };
    const r = await fetch(`${base}/api/comparar`, { method: 'POST', headers: h, body: JSON.stringify({ prompt: 'oi' }) });
    confere(r.status >= 400, `comparar no modo local deveria recusar (só 1 provedor local), veio ${r.status}`);
    const s = await fetch(`${base}/api/config`, { method: 'POST', headers: h, body: JSON.stringify({ roteamento_modo: 'auto' }) });
    confere(s.ok, `mudar para auto: ${s.status}`);
  });

  await caso('comparar sem ver os nomes: duas respostas, voto revela os nomes', async () => {
    await page.evaluate(() => (document.documentElement.dataset.tema = 'claro'));
    await page.getByRole('button', { name: 'Comparar modelos' }).click();
    const d = page.getByRole('dialog', { name: 'Comparar modelos sem ver os nomes' });
    await d.getByLabel('Pergunta para comparar').fill('Diga oi');
    await d.getByRole('button', { name: 'Comparar', exact: true }).click();
    await d.getByRole('button', { name: 'Votar na resposta A' }).waitFor();
    await page.waitForFunction(() => !document.querySelector('[role="dialog"] [aria-busy="true"]'));
    await axe(page, '[role="dialog"]', 'comparar');
    await d.getByRole('button', { name: 'Votar na resposta A' }).click();
    await d.getByText(/— Demo (local|remoto)/).first().waitFor();
    await d.getByRole('heading', { name: 'Placar' }).waitFor();
    await page.keyboard.press('Escape');
  });

  await caso('atalhos globais não agem por trás de um diálogo aberto', async () => {
    await page.keyboard.press('Control+,');
    const d = page.getByRole('dialog', { name: 'Configurações' });
    await d.waitFor();
    await page.keyboard.press('Control+/');
    const dentro = await page.evaluate(() => !!document.activeElement?.closest('[role="dialog"]'));
    confere(dentro, 'Ctrl+/ tirou o foco do diálogo');
    await page.keyboard.press('Escape');
    await d.waitFor({ state: 'detached' });
  });

  await caso('atalho "?" abre a ajuda de atalhos', async () => {
    await page.getByRole('heading', { name: /Cutiazinha/, level: 1 }).click();
    await page.keyboard.press('?');
    await page.getByRole('dialog', { name: 'Atalhos de teclado' }).waitFor();
    await page.keyboard.press('Escape');
  });

  await caso('apaga a conversa com confirmação', async () => {
    await page.getByRole('button', { name: /^Apagar conversa/ }).first().click();
    await page.getByRole('button', { name: 'Sim, apagar' }).click();
    await page.getByText('Nenhuma conversa ainda').waitFor();
  });

  await caso('sem erros no console do navegador', async () => {
    const relevantes = errosConsole.filter((e) => !/favicon/i.test(e));
    confere(relevantes.length === 0, relevantes.join('\n'));
  });
} finally {
  ollamaFalso.close();
  await navegador.close();
  core.kill('SIGTERM');
  await new Promise((r) => core.once('exit', r));
}

// Verificações em disco (depois de fechar o core).
await caso('banco SQLite não tem a mensagem nem a chave em texto puro', async () => {
  for (const f of readdirSync(dados).filter((n) => n.includes('.db'))) {
    const bruto = readFileSync(join(dados, f)).toString('latin1');
    confere(!bruto.includes('secreta e2e'), `mensagem em texto puro em ${f}`);
    confere(!bruto.includes('sk-e2e-segredo'), `chave em texto puro em ${f}`);
  }
});
await caso('chave.mestra tem permissão 0600', async () => {
  const modo = statSync(join(dados, 'chave.mestra')).mode & 0o777;
  confere(modo === 0o600, `modo ${modo.toString(8)}`);
});

if (!process.env.MANTER) rmSync(dados, { recursive: true, force: true });
console.log(`\n${falhas === 0 ? '🎉' : '💥'} ${total - falhas}/${total} casos passaram.`);
if (falhas) {
  console.log('--- log do core ---\n' + logCore.slice(-3000));
  process.exit(1);
}

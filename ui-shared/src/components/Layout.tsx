import { useCallback, useEffect, useRef, useState } from 'react';
import { useAppStore, type Tema } from '../store/useAppStore';
import { useChat } from '../hooks/useChat';
import { useConfig, useSalvarPrefs } from '../hooks/useConfig';
import { useA11y } from '../hooks/useA11y';
import { useT } from '../i18n';
import { estadoLocal } from '../api/api';
import { Anunciador } from './Anunciador';
import { AprovacaoFerramenta } from './AprovacaoFerramenta';
import { AtalhosAjuda } from './AtalhosAjuda';
import { ChatArea } from './ChatArea';
import { Comparar } from './Comparar';
import { ConfigModal } from './ConfigModal';
import { InputBar, type InputBarRef } from './InputBar';
import { PrimeiroUso } from './PrimeiroUso';
import { Sidebar } from './Sidebar';
import { VLibras } from './VLibras';

const ordemTemas: Tema[] = ['sistema', 'claro', 'escuro', 'alto-contraste'];
const iconeTema: Record<Tema, string> = { sistema: '🖥️', claro: '☀️', escuro: '🌙', 'alto-contraste': '◐' };

function campoDeTexto(el: EventTarget | null): boolean {
  if (!(el instanceof HTMLElement)) return false;
  return el.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName);
}

export function Layout() {
  useConfig();
  useA11y();
  const t = useT();
  const { enviar, parar, abrir } = useChat();
  const salvarPrefs = useSalvarPrefs();

  const sidebarAberto = useAppStore((s) => s.sidebarAberto);
  const setSidebarAberto = useAppStore((s) => s.setSidebarAberto);
  const tema = useAppStore((s) => s.prefs.tema);
  const novaConversa = useAppStore((s) => s.novaConversa);
  const erroConexao = useAppStore((s) => s.erroConexao);
  const vlibras = useAppStore((s) => s.config.vlibras_ativo === '1');
  const anunciar = useAppStore((s) => s.anunciar);
  const atalhosSimples = useAppStore((s) => s.prefs.atalhosSimples);
  const menuRef = useRef<HTMLButtonElement>(null);

  const [configAberta, setConfigAberta] = useState(false);
  const [abaConfig, setAbaConfig] = useState('geral');
  const [primeiroUsoAberto, setPrimeiroUsoAberto] = useState(false);
  const [compararAberto, setCompararAberto] = useState(false);
  const [atalhosAbertos, setAtalhosAbertos] = useState(false);
  const entradaRef = useRef<InputBarRef>(null);
  const mainRef = useRef<HTMLElement>(null);

  const nova = useCallback(() => {
    if (useAppStore.getState().estaEnviando) parar();
    novaConversa();
    anunciar(t('conversa.nova'));
    if (window.innerWidth < 768) setSidebarAberto(false);
    setTimeout(() => entradaRef.current?.focar(), 0);
  }, [parar, novaConversa, anunciar, t, setSidebarAberto]);

  const abrirConversa = useCallback(async (id: string) => {
    try {
      await abrir(id);
      if (window.innerWidth < 768) setSidebarAberto(false);
      mainRef.current?.focus();
    } catch (e) {
      anunciar((e as Error).message);
    }
  }, [abrir, setSidebarAberto, anunciar]);

  const trocarTema = () => {
    const prox = ordemTemas[(ordemTemas.indexOf(tema) + 1) % ordemTemas.length];
    salvarPrefs({ tema: prox });
    anunciar(`${t('a11y.tema')}: ${t(`tema.${prox}`)}`);
  };

  // Primeiro uso: se ninguém concluiu o assistente, ele abre sozinho uma vez.
  useEffect(() => {
    let vivo = true;
    estadoLocal()
      // Só abre se ninguém começou a usar a página (foco ainda no corpo):
      // não rouba o foco de quem já pulou para o conteúdo ou está digitando.
      .then((e) => {
        const ocioso = !document.activeElement || document.activeElement === document.body;
        if (vivo && !e.concluido && ocioso) setPrimeiroUsoAberto(true);
      })
      .catch(() => undefined);
    return () => {
      vivo = false;
    };
  }, []);

  const abrirConfig = (aba = 'geral') => {
    setAbaConfig(aba);
    setConfigAberta(true);
  };

  const algumModal = configAberta || compararAberto || atalhosAbertos || primeiroUsoAberto;

  // Atalhos de teclado globais.
  useEffect(() => {
    const onTecla = (e: KeyboardEvent) => {
      const ctrl = e.ctrlKey || e.metaKey;
      // Com um diálogo aberto, os atalhos globais não agem por trás dele.
      if (algumModal || useAppStore.getState().aprovacao) return;
      if (ctrl && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        nova();
      } else if (ctrl && e.key === '/') {
        e.preventDefault();
        entradaRef.current?.focar();
      } else if (ctrl && e.key === ',') {
        e.preventDefault();
        abrirConfig();
      } else if (e.key === 'Escape' && useAppStore.getState().estaEnviando) {
        parar();
      } else if (e.key === '?' && !ctrl && atalhosSimples && !campoDeTexto(e.target)) {
        e.preventDefault();
        setAtalhosAbertos(true);
      }
    };
    window.addEventListener('keydown', onTecla);
    return () => window.removeEventListener('keydown', onTecla);
  }, [nova, parar, algumModal, atalhosSimples]);

  const botaoTopo = 'alvo flex items-center justify-center rounded-lg text-xl hover:bg-superficie-2';

  return (
    <div className="flex h-screen flex-col bg-fundo text-texto">
      <a href="#conteudo" className="pular-link">{t('pular.conteudo')}</a>
      <a href="#campo-mensagem" className="pular-link" onClick={(e) => { e.preventDefault(); entradaRef.current?.focar(); }}>{t('pular.mensagem')}</a>
      <Anunciador />

      <header className="flex flex-wrap items-center gap-1 border-b border-borda-suave bg-superficie px-2 py-1">
        <button ref={menuRef} type="button" className={botaoTopo} onClick={() => setSidebarAberto(!sidebarAberto)}
          aria-expanded={sidebarAberto} aria-controls="menu-conversas"
          aria-label={sidebarAberto ? t('menu.fechar') : t('menu.abrir')} title={sidebarAberto ? t('menu.fechar') : t('menu.abrir')}>
          <span aria-hidden="true">☰</span>
        </button>
        <h1 className="flex min-w-0 flex-1 basis-40 items-center gap-2 text-lg font-bold">
          <span aria-hidden="true">🦝</span> {t('app.nome')}
        </h1>
        <div className="flex flex-wrap items-center gap-1">
        <button type="button" className={botaoTopo} onClick={() => setCompararAberto(true)} aria-label={t('topo.comparar')} title={t('topo.comparar')}>
          <span aria-hidden="true">⚖️</span>
        </button>
        <button type="button" className={botaoTopo} onClick={trocarTema}
          aria-label={t('topo.tema', { tema: t(`tema.${tema}`) })} title={t('topo.tema', { tema: t(`tema.${tema}`) })}>
          <span aria-hidden="true">{iconeTema[tema]}</span>
        </button>
        <button type="button" className={botaoTopo} onClick={() => setAtalhosAbertos(true)} aria-label={t('topo.atalhos')} title={t('topo.atalhos')}>
          <span aria-hidden="true">⌨️</span>
        </button>
        <button type="button" className={botaoTopo} onClick={() => abrirConfig()} aria-label={t('topo.config')} title={t('topo.config')}>
          <span aria-hidden="true">⚙️</span>
        </button>
        </div>
      </header>

      {erroConexao && (
        <p role="alert" className="border-b-2 border-perigo bg-aviso-fundo px-4 py-2 text-aviso-texto">{erroConexao}</p>
      )}

      <div className="flex min-h-0 flex-1">
        <Sidebar onNova={nova} onAbrir={abrirConversa} onFechar={() => { setSidebarAberto(false); menuRef.current?.focus(); }} />
        <main id="conteudo" ref={mainRef} tabIndex={-1} className="flex min-w-0 flex-1 flex-col focus:outline-none">
          <h2 className="sr-only">{t('conversa.titulo.regiao')}</h2>
          <div className="flex-1 overflow-y-auto">
            <ChatArea onEscolherSugestao={(p) => entradaRef.current?.preencher(p)} />
          </div>
          <InputBar ref={entradaRef} onEnviar={enviar} onParar={parar} />
        </main>
      </div>

      <ConfigModal aberto={configAberta} onFechar={() => setConfigAberta(false)} abaInicial={abaConfig}
        onAbrirAssistente={() => { setConfigAberta(false); setPrimeiroUsoAberto(true); }} />
      <PrimeiroUso aberto={primeiroUsoAberto}
        onFechar={() => { setPrimeiroUsoAberto(false); setTimeout(() => entradaRef.current?.focar(), 0); }}
        onUsarNuvem={() => { setPrimeiroUsoAberto(false); abrirConfig('provedores'); }} />
      <Comparar aberto={compararAberto} onFechar={() => setCompararAberto(false)} />
      <AtalhosAjuda aberto={atalhosAbertos} onFechar={() => setAtalhosAbertos(false)} />
      <AprovacaoFerramenta />
      {vlibras && <VLibras />}
    </div>
  );
}

import { useEffect, useId, useRef, useState } from 'react';
import { useFocusTrap } from '../a11y/useFocusTrap';
import { apagarConversa, listarConversas, renomearConversa } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { useT } from '../i18n';
import type { Conversa } from '../types';

interface Props {
  onNova: () => void;
  onAbrir: (id: string) => void;
  onFechar: () => void;
}

/** true em telas estreitas (o menu vira painel sobreposto). */
function useTelaEstreita() {
  const consulta = '(max-width: 767px)';
  const [estreita, setEstreita] = useState(() => typeof window !== 'undefined' && window.matchMedia?.(consulta).matches);
  useEffect(() => {
    const mq = window.matchMedia?.(consulta);
    if (!mq) return;
    const muda = () => setEstreita(mq.matches);
    mq.addEventListener('change', muda);
    return () => mq.removeEventListener('change', muda);
  }, []);
  return estreita;
}

const focaNovaConversa = () => document.getElementById('botao-nova-conversa')?.focus();

function ItemConversa({ c, atual, onAbrir }: { c: Conversa; atual: boolean; onAbrir: (id: string) => void }) {
  const t = useT();
  const setConversas = useAppStore((s) => s.setConversas);
  const novaConversa = useAppStore((s) => s.novaConversa);
  const anunciar = useAppStore((s) => s.anunciar);
  const [modo, setModo] = useState<'ver' | 'renomear' | 'apagar'>('ver');
  const [titulo, setTitulo] = useState(c.titulo);
  const idCampo = useId();
  const abrirRef = useRef<HTMLButtonElement>(null);
  const modoAnterior = useRef(modo);
  // Ao sair de "renomear" ou "apagar" (cancelando), o foco volta para a conversa.
  useEffect(() => {
    if (modoAnterior.current !== 'ver' && modo === 'ver') abrirRef.current?.focus();
    modoAnterior.current = modo;
  }, [modo]);

  const recarregar = () => listarConversas().then(setConversas).catch(() => undefined);

  const salvar = async () => {
    if (!titulo.trim()) return;
    await renomearConversa(c.id, titulo.trim()).catch(() => undefined);
    setModo('ver');
    recarregar();
  };

  const apagar = async () => {
    await apagarConversa(c.id).catch(() => undefined);
    if (atual) novaConversa();
    anunciar(t('conversa.apagada', { titulo: c.titulo }));
    focaNovaConversa();
    recarregar();
  };

  const botaoIcone = 'alvo shrink-0 rounded-lg text-lg hover:bg-superficie-2';

  if (modo === 'renomear') {
    return (
      <li className="rounded-lg border-2 border-primaria p-2">
        <form onSubmit={(e) => { e.preventDefault(); salvar(); }}>
          <label htmlFor={idCampo} className="text-sm font-bold">{t('conversa.novo.titulo')}</label>
          <input id={idCampo} autoFocus value={titulo} maxLength={120} onChange={(e) => setTitulo(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Escape') { e.stopPropagation(); setModo('ver'); } }}
            className="mt-1 w-full rounded border-2 border-borda bg-superficie px-2 py-1 text-texto" />
          <div className="mt-2 flex gap-2">
            <button type="submit" className="alvo flex-1 rounded-lg bg-primaria px-2 font-bold text-primaria-texto">{t('conversa.salvar')}</button>
            <button type="button" onClick={() => setModo('ver')} className="alvo flex-1 rounded-lg border-2 border-borda px-2">{t('conversa.cancelar')}</button>
          </div>
        </form>
      </li>
    );
  }

  if (modo === 'apagar') {
    return (
      <li className="rounded-lg border-2 border-perigo p-2" role="group" aria-label={t('conversa.apagar', { titulo: c.titulo })}>
        <p className="text-sm">{t('conversa.apagar.confirmar', { titulo: c.titulo })}</p>
        <div className="mt-2 flex gap-2">
          <button type="button" autoFocus onClick={() => setModo('ver')} className="alvo flex-1 rounded-lg border-2 border-borda px-2">{t('conversa.cancelar')}</button>
          <button type="button" onClick={apagar} className="alvo flex-1 rounded-lg border-2 border-perigo px-2 font-bold text-perigo">{t('conversa.apagar.sim')}</button>
        </div>
      </li>
    );
  }

  return (
    <li className={`group flex items-center gap-1 rounded-lg ${atual ? 'bg-superficie-2 ring-2 ring-primaria' : ''}`}>
      <button ref={abrirRef} type="button" onClick={() => onAbrir(c.id)} aria-current={atual ? 'page' : undefined}
        className="alvo min-w-0 flex-1 truncate rounded-lg px-2 text-left hover:bg-superficie-2">
        {c.titulo || t('conversa.nova')}
      </button>
      <button type="button" className={botaoIcone} onClick={() => setModo('renomear')}
        aria-label={t('conversa.renomear', { titulo: c.titulo })} title={t('conversa.renomear', { titulo: c.titulo })}>
        <span aria-hidden="true">✏️</span>
      </button>
      <button type="button" className={botaoIcone} onClick={() => setModo('apagar')}
        aria-label={t('conversa.apagar', { titulo: c.titulo })} title={t('conversa.apagar', { titulo: c.titulo })}>
        <span aria-hidden="true">🗑️</span>
      </button>
    </li>
  );
}

export function Sidebar({ onNova, onAbrir, onFechar }: Props) {
  const t = useT();
  const conversas = useAppStore((s) => s.conversas);
  const conversaAtual = useAppStore((s) => s.conversaAtual);
  const aberto = useAppStore((s) => s.sidebarAberto);
  const estreita = useTelaEstreita();
  const navRef = useRef<HTMLElement>(null);
  // No celular, o menu cobre a tela: vira um diálogo com foco preso e Esc.
  useFocusTrap(navRef, aberto && estreita, onFechar);

  if (!aberto) return null;

  return (
    <>
      <div className="fixed inset-0 z-30 bg-black/50 md:hidden" aria-hidden="true" onClick={onFechar} />
      <nav id="menu-conversas" ref={navRef} aria-label={t('menu.conversas')}
        className="fixed inset-y-0 left-0 z-40 flex w-72 max-w-[85vw] flex-col border-r border-borda-suave bg-superficie md:static md:z-auto">
        <div className="flex items-center gap-2 border-b border-borda-suave p-3">
          <h2 className="flex-1 font-bold">{t('menu.conversas')}</h2>
          <button type="button" onClick={onFechar} className="alvo rounded-lg text-xl hover:bg-superficie-2 md:hidden"
            aria-label={t('menu.fechar')}>
            <span aria-hidden="true">×</span>
          </button>
        </div>
        <div className="p-3">
          <button id="botao-nova-conversa" type="button" onClick={onNova}
            className="alvo w-full rounded-lg bg-primaria px-3 font-bold text-primaria-texto hover:bg-primaria-forte">
            <span aria-hidden="true">＋ </span>{t('conversa.nova')}
          </button>
        </div>
        {conversas.length === 0 ? (
          <p className="px-3 text-sm text-texto-suave">{t('conversa.nenhuma')}</p>
        ) : (
          <ul className="flex-1 space-y-1 overflow-y-auto px-2 pb-3">
            {conversas.map((c) => (
              <ItemConversa key={c.id} c={c} atual={c.id === conversaAtual} onAbrir={onAbrir} />
            ))}
          </ul>
        )}
      </nav>
    </>
  );
}

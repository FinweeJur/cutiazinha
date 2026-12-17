import { useEffect, useId, useRef, useState } from 'react';
import { placar as buscarPlacar, streamSSE, votar } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { useT } from '../i18n';
import type { Placar } from '../types';
import { Markdown } from './Markdown';
import { Modal } from './Modal';

interface Resposta {
  texto: string;
  pronta: boolean;
  erro?: string;
}

/** Comparação anônima entre modelos (ideia do Odysseus): nomes só aparecem depois do voto. */
export function Comparar({ aberto, onFechar }: { aberto: boolean; onFechar: () => void }) {
  const t = useT();
  const anunciar = useAppStore((s) => s.anunciar);
  const [pergunta, setPergunta] = useState('');
  const [id, setId] = useState('');
  const [respostas, setRespostas] = useState<Record<string, Resposta>>({});
  const [rodando, setRodando] = useState(false);
  const [revelacao, setRevelacao] = useState<Record<string, string> | null>(null);
  const [placar, setPlacar] = useState<Placar[]>([]);
  const [erro, setErro] = useState('');
  const cancelar = useRef<(() => void) | null>(null);
  const reveladoRef = useRef<HTMLHeadingElement>(null);
  const idCampo = useId();

  useEffect(() => {
    if (aberto) buscarPlacar().then(setPlacar).catch(() => setPlacar([]));
    return () => cancelar.current?.();
  }, [aberto]);

  const comparar = () => {
    if (!pergunta.trim() || rodando) return;
    setRespostas({});
    setRevelacao(null);
    setErro('');
    setRodando(true);
    anunciar(t('status.respondendo'));
    cancelar.current = streamSSE(
      '/api/comparar',
      { prompt: pergunta.trim() },
      ({ tipo, dados }) => {
        const d = (dados ?? {}) as Record<string, unknown>;
        const r = String(d.rotulo ?? '');
        if (tipo === 'comparacao') {
          setId(String(d.id ?? ''));
          const inicial: Record<string, Resposta> = {};
          for (const rot of (d.rotulos as string[]) ?? []) inicial[rot] = { texto: '', pronta: false };
          setRespostas(inicial);
        } else if (tipo === 'delta') {
          setRespostas((a) => ({ ...a, [r]: { ...(a[r] ?? { pronta: false }), texto: (a[r]?.texto ?? '') + String(d.texto ?? '') } }));
        } else if (tipo === 'erro') {
          setRespostas((a) => ({ ...a, [r]: { ...(a[r] ?? { texto: '' }), pronta: true, erro: String(d.mensagem ?? '') } }));
        } else if (tipo === 'fim') {
          setRespostas((a) => ({ ...a, [r]: { ...(a[r] ?? { texto: '' }), pronta: true } }));
        }
      },
      (msg) => setErro(msg),
      () => {
        setRodando(false);
        cancelar.current = null;
        anunciar(t('status.respondeu'));
      },
    );
  };

  const onVotar = async (rotulo: string) => {
    try {
      const r = await votar(id, rotulo);
      setRevelacao(r.revelacao);
      // Os botões de voto somem: o foco vai para o aviso de nomes revelados.
      setTimeout(() => reveladoRef.current?.focus(), 0);
      anunciar(Object.entries(r.revelacao).map(([k, v]) => t('comparar.revelacao', { rotulo: k, nome: v })).join('. '));
      buscarPlacar().then(setPlacar).catch(() => undefined);
    } catch (e) {
      setErro((e as Error).message);
    }
  };

  const rotulos = Object.keys(respostas).sort();

  return (
    <Modal aberto={aberto} titulo={t('comparar.titulo')} onFechar={onFechar} largura="max-w-6xl">
      <p className="text-texto-suave">{t('comparar.ajuda')}</p>
      <form className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-end" onSubmit={(e) => { e.preventDefault(); comparar(); }}>
        <div className="flex-1">
          <label htmlFor={idCampo} className="font-bold">{t('comparar.pergunta')}</label>
          <textarea id={idCampo} data-foco-inicial value={pergunta} onChange={(e) => setPergunta(e.target.value)} rows={2}
            className="mt-1 w-full rounded-lg border-2 border-borda bg-superficie px-3 py-2 text-texto" />
        </div>
        <button type="submit" disabled={rodando || !pergunta.trim()}
          className="alvo rounded-lg bg-primaria px-4 font-bold text-primaria-texto disabled:opacity-50">
          {t('comparar.enviar')}
        </button>
      </form>
      {erro && <p role="alert" className="mt-2 text-perigo">{erro}</p>}

      {revelacao && (
        <h3 ref={reveladoRef} tabIndex={-1} className="mt-4 font-bold">{t('comparar.revelado')}</h3>
      )}
      {rotulos.length > 0 && (
        <div className="mt-4 grid gap-3 md:grid-cols-3" aria-busy={rodando}>
          {rotulos.map((r) => (
            <section key={r} aria-label={t('comparar.resposta', { rotulo: r })} className="flex flex-col rounded-xl border-2 border-borda p-3">
              <h3 className="font-bold">
                {t('comparar.resposta', { rotulo: r })}
                {revelacao?.[r] && <span className="ml-2 font-normal text-texto-suave">— {revelacao[r]}</span>}
              </h3>
              <div className="mt-2 flex-1">
                {respostas[r].erro ? <p className="text-perigo">{respostas[r].erro}</p> : <Markdown texto={respostas[r].texto} />}
              </div>
              {!revelacao && (
                <button type="button" disabled={rodando} onClick={() => onVotar(r)}
                  className="alvo mt-2 rounded-lg border-2 border-primaria px-3 font-bold disabled:opacity-50">
                  {t('comparar.votar', { rotulo: r })}
                </button>
              )}
            </section>
          ))}
        </div>
      )}
      {rotulos.length > 0 && !revelacao && (
        <div className="mt-3 flex flex-wrap items-center gap-2">
          {rodando && <p className="text-sm text-texto-suave">{t('comparar.aguarde')}</p>}
          <button type="button" disabled={rodando} onClick={() => onVotar('empate')}
            className="alvo rounded-lg border-2 border-borda px-3 disabled:opacity-50">
            {t('comparar.empate')}
          </button>
        </div>
      )}

      {placar.length > 0 && (
        <section className="mt-5" aria-labelledby="titulo-placar">
          <h3 id="titulo-placar" className="font-bold">{t('comparar.placar')}</h3>
          <ul className="mt-1 list-disc pl-6">
            {placar.map((p) => (
              <li key={p.provedor}>{t('comparar.vitorias', { nome: p.provedor, v: p.vitorias, d: p.disputas })}</li>
            ))}
          </ul>
        </section>
      )}
    </Modal>
  );
}

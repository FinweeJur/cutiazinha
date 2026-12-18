import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { estadoLocal, streamSSE } from '../api/api';
import { useSalvarConfig } from '../hooks/useConfig';
import { useT } from '../i18n';
import type { ChaveTexto } from '../i18n/pt-BR';
import { useAppStore } from '../store/useAppStore';
import type { EstadoLocal } from '../types';
import { Modal } from './Modal';
import { CampoTexto, botaoPrimario, botaoSecundario } from './config/Campos';

// Modelos leves, livres para baixar pelo Ollama. O primeiro é o padrão do core.
const recomendados: { nome: string; texto: ChaveTexto }[] = [
  { nome: 'llama3.2:3b', texto: 'pu.modelo.llama' },
  { nome: 'qwen2.5:3b', texto: 'pu.modelo.qwen' },
  { nome: 'gemma3:4b', texto: 'pu.modelo.gemma' },
];

const comandoLinux = 'curl -fsSL https://ollama.com/install.sh | sh';
const INTERVALO_VERIFICACAO = 5000;

type Sistema = 'windows' | 'mac' | 'linux' | 'celular';

function sistemaAtual(): Sistema {
  const ua = navigator.userAgent;
  if (/Android|iPhone|iPad/i.test(ua)) return 'celular';
  if (/Windows/i.test(ua)) return 'windows';
  if (/Mac/i.test(ua)) return 'mac';
  return 'linux';
}

function mesmoModelo(a: string, b: string): boolean {
  const n = (s: string) => {
    const t = s.trim().toLowerCase();
    return t && !t.includes(':') ? `${t}:latest` : t;
  };
  return n(a) !== '' && n(a) === n(b);
}

interface Props {
  aberto: boolean;
  /** Fecha o assistente (já marcado como concluído). */
  onFechar: () => void;
  /** A pessoa preferiu a nuvem: abrir as Configurações na aba Provedores. */
  onUsarNuvem: () => void;
}

/**
 * Assistente de primeiro uso: encontra o Ollama, ensina a instalar e ajuda a
 * baixar um modelo, para que o modo "Sempre no computador" funcione.
 */
export function PrimeiroUso({ aberto, onFechar, onUsarNuvem }: Props) {
  const t = useT();
  const anunciar = useAppStore((s) => s.anunciar);
  const salvarConfig = useSalvarConfig();
  const idIntro = useId();
  const idProgresso = useId();

  const [estado, setEstado] = useState<EstadoLocal | null>(null);
  const [endereco, setEndereco] = useState('');
  const [instalado, setInstalado] = useState('');
  const [paraBaixar, setParaBaixar] = useState(recomendados[0].nome);
  const [baixando, setBaixando] = useState(false);
  const [pct, setPct] = useState(0);
  const [statusDownload, setStatusDownload] = useState('');
  const [aviso, setAviso] = useState('');
  const [salvando, setSalvando] = useState(false);
  const cancelarRef = useRef<(() => void) | null>(null);
  const rodavaRef = useRef(false);
  const ultimoAnuncioPct = useRef(0);
  const sistema = sistemaAtual();

  const verificar = useCallback(async () => {
    try {
      const e = await estadoLocal();
      setEstado(e);
      setEndereco((atual) => atual || e.ollama.url);
      // Anuncia só a mudança de "não achei" para "achei" (sem repetir a cada 5 s).
      if (e.ollama.rodando && !rodavaRef.current) anunciar(t('pu.ollama.achado.anuncio'));
      rodavaRef.current = e.ollama.rodando;
      setInstalado((atual) => {
        if (atual && e.ollama.modelos.some((m) => m.nome === atual)) return atual;
        const configurado = e.ollama.modelos.find((m) => mesmoModelo(m.nome, e.ollama.modelo_configurado));
        return configurado?.nome ?? e.ollama.modelos[0]?.nome ?? '';
      });
    } catch (err) {
      setAviso((err as Error).message);
    }
  }, [anunciar, t]);

  // Ao abrir, verifica; enquanto o Ollama não aparece, verifica a cada 5 s.
  useEffect(() => {
    if (!aberto) return;
    const id = window.setTimeout(verificar, 0);
    return () => window.clearTimeout(id);
  }, [aberto, verificar]);

  const rodando = estado?.ollama.rodando ?? false;
  useEffect(() => {
    if (!aberto || rodando || baixando) return;
    const id = window.setInterval(verificar, INTERVALO_VERIFICACAO);
    return () => window.clearInterval(id);
  }, [aberto, rodando, baixando, verificar]);

  // Ao fechar, cancela um download em andamento.
  useEffect(() => () => cancelarRef.current?.(), []);

  const marcarConcluido = async (extra: Record<string, string> = {}) => {
    setSalvando(true);
    try {
      await salvarConfig({ primeiro_uso_concluido: '1', ...extra });
      return true;
    } catch (err) {
      setAviso((err as Error).message);
      return false;
    } finally {
      setSalvando(false);
    }
  };

  const fazerDepois = async () => {
    cancelarRef.current?.();
    if (await marcarConcluido()) {
      anunciar(t('pu.reabrir'));
      onFechar();
    }
  };

  const comecar = async () => {
    if (await marcarConcluido({ modelo_local: instalado })) {
      anunciar(t('pu.pronto'));
      onFechar();
    }
  };

  const usarNuvem = async () => {
    cancelarRef.current?.();
    if (await marcarConcluido({ roteamento_modo: 'auto' })) {
      anunciar(t('pu.nuvem.anuncio'));
      onUsarNuvem();
    }
  };

  const salvarEndereco = async () => {
    setAviso('');
    try {
      await salvarConfig({ ollama_base_url: endereco.trim() });
      rodavaRef.current = false;
      await verificar();
    } catch (err) {
      setAviso((err as Error).message);
    }
  };

  const copiar = async () => {
    try {
      await navigator.clipboard.writeText(comandoLinux);
      anunciar(t('pu.copiado'));
    } catch {
      anunciar(t('msg.copiar.falhou'));
    }
  };

  const baixar = () => {
    const modelo = paraBaixar;
    setBaixando(true);
    setPct(0);
    setAviso('');
    setStatusDownload('');
    ultimoAnuncioPct.current = 0;
    anunciar(t('pu.baixando', { m: modelo }));
    let terminou = false;
    cancelarRef.current = streamSSE(
      '/api/local/baixar',
      { modelo },
      (ev) => {
        const d = ev.dados as { status?: string; completo?: number; total?: number; mensagem?: string };
        if (ev.tipo === 'progresso') {
          setStatusDownload(d.status ?? '');
          if (d.total && d.total > 0) {
            const p = Math.min(100, Math.floor(((d.completo ?? 0) / d.total) * 100));
            setPct(p);
            // Leitor de tela: avisa a cada 25%, não a cada pedacinho.
            const marco = Math.floor(p / 25) * 25;
            if (marco > ultimoAnuncioPct.current && marco < 100) {
              ultimoAnuncioPct.current = marco;
              anunciar(t('pu.progresso', { p: marco }));
            }
          }
        } else if (ev.tipo === 'fim') {
          terminou = true;
          setPct(100);
          setInstalado(modelo);
          anunciar(t('pu.baixado', { m: modelo }));
          verificar();
        } else if (ev.tipo === 'erro') {
          terminou = true;
          setAviso(d.mensagem ?? t('erro.generico'));
          anunciar(d.mensagem ?? t('erro.generico'));
        }
      },
      (msg) => {
        terminou = true;
        setAviso(msg);
        anunciar(msg);
      },
      () => {
        if (!terminou) anunciar(t('pu.cancelado'));
        cancelarRef.current = null;
        setBaixando(false);
      },
    );
  };

  const modelos = estado?.ollama.modelos ?? [];
  const podeComecar = rodando && instalado !== '' && !baixando;

  const rodape = (
    <>
      <button type="button" className={botaoSecundario} onClick={fazerDepois} disabled={salvando}>{t('pu.depois')}</button>
      <button type="button" className={botaoSecundario} onClick={usarNuvem} disabled={salvando}>{t('pu.nuvem')}</button>
      <button type="button" className={botaoPrimario} onClick={comecar} disabled={!podeComecar || salvando}>{t('pu.comecar')}</button>
    </>
  );

  return (
    <Modal aberto={aberto} titulo={t('pu.titulo')} onFechar={fazerDepois} rodape={rodape} descricaoId={idIntro}>
      <p id={idIntro} className="mb-4">{t('pu.intro')}</p>

      <section aria-labelledby={`${idIntro}-p1`} className="mb-4 rounded-lg border-2 border-borda-suave p-3">
        <h3 id={`${idIntro}-p1`} className="mb-2 font-bold">{t('pu.passo1')}</h3>
        {!estado ? (
          <p>{t('pu.procurando')}</p>
        ) : rodando ? (
          <p><span aria-hidden="true">✅ </span>{t('pu.ollama.achado', { v: estado.ollama.versao || '?' })}</p>
        ) : (
          <>
            <p className="mb-2"><span aria-hidden="true">🔎 </span>{t('pu.ollama.ausente', { url: estado.ollama.url })}</p>
            <h4 className="mb-1 font-bold">{t('pu.instalar.titulo')}</h4>
            {sistema === 'celular' ? (
              <p className="mb-2">{t('pu.instalar.celular')}</p>
            ) : (
              <ol className="mb-2 list-decimal space-y-1 pl-6">
                {sistema === 'linux' ? (
                  <li>
                    {t('pu.instalar.linux')}
                    <div className="mt-1 flex flex-wrap items-center gap-2">
                      <code className="rounded bg-superficie-2 px-2 py-1 break-all">{comandoLinux}</code>
                      <button type="button" className={botaoSecundario} onClick={copiar}>{t('pu.copiar')}</button>
                    </div>
                  </li>
                ) : (
                  <>
                    <li>
                      <a href="https://ollama.com/download" target="_blank" rel="noopener noreferrer" className="underline">
                        {t('pu.instalar.baixar')}
                      </a>
                    </li>
                    <li>{t('pu.instalar.abrir')}</li>
                  </>
                )}
                <li>{t('pu.instalar.voltar')}</li>
              </ol>
            )}
            <button type="button" className={botaoSecundario} onClick={verificar}>{t('pu.verificar')}</button>
          </>
        )}

        {estado && (
          <details className="mt-3" open={sistema === 'celular'}>
            <summary className="alvo cursor-pointer py-2 font-bold underline">{t('pu.outro.computador')}</summary>
            <div className="mt-2">
              <CampoTexto rotulo={t('pu.endereco')} valor={endereco} onMudar={setEndereco} ajuda={t('pu.endereco.ajuda')} tipo="url" />
              <button type="button" className={botaoSecundario} onClick={salvarEndereco} disabled={!endereco.trim()}>{t('pu.endereco.salvar')}</button>
            </div>
          </details>
        )}
        {estado && !estado.ollama.local && (
          <p role="note" className="mt-2 font-bold"><span aria-hidden="true">⚠️ </span>{t('pu.ollama.remoto')}</p>
        )}
      </section>

      {rodando && (
        <section aria-labelledby={`${idIntro}-p2`} className="rounded-lg border-2 border-borda-suave p-3">
          <h3 id={`${idIntro}-p2`} className="mb-2 font-bold">{t('pu.passo2')}</h3>
          {modelos.length > 0 ? (
            <fieldset className="mb-3">
              <legend className="mb-1 font-bold">{t('pu.modelos.instalados')}</legend>
              {modelos.map((m) => (
                <label key={m.nome} className="alvo flex items-center gap-2">
                  <input type="radio" name="modelo-instalado" value={m.nome} checked={instalado === m.nome}
                    onChange={() => setInstalado(m.nome)} className="h-5 w-5" />
                  {m.nome}
                </label>
              ))}
            </fieldset>
          ) : (
            <p className="mb-2">{t('pu.modelos.nenhum')}</p>
          )}

          <fieldset className="mb-3" disabled={baixando}>
            <legend className="mb-1 font-bold">{t('pu.modelos.baixar')}</legend>
            {recomendados.map((m) => (
              <label key={m.nome} className="alvo flex items-start gap-2 py-1">
                <input type="radio" name="modelo-baixar" value={m.nome} checked={paraBaixar === m.nome}
                  onChange={() => setParaBaixar(m.nome)} className="mt-1 h-5 w-5 shrink-0" />
                <span>{t(m.texto)}</span>
              </label>
            ))}
          </fieldset>

          {baixando ? (
            <div>
              <label htmlFor={idProgresso} className="font-bold">{t('pu.baixando', { m: paraBaixar })}</label>
              <progress id={idProgresso} max={100} value={pct} className="mt-1 block h-4 w-full" />
              <p className="text-sm" aria-hidden="true">{t('pu.progresso', { p: pct })}{statusDownload ? ` · ${statusDownload}` : ''}</p>
              <button type="button" className={`${botaoSecundario} mt-2`} onClick={() => cancelarRef.current?.()}>{t('pu.cancelar')}</button>
            </div>
          ) : (
            <button type="button" className={botaoPrimario} onClick={baixar}>{t('pu.baixar', { m: paraBaixar })}</button>
          )}
        </section>
      )}

      {aviso && <p role="alert" className="mt-3 font-bold text-perigo">{aviso}</p>}
      <p className="mt-3 text-sm text-texto-suave">{t('pu.reabrir')}</p>
    </Modal>
  );
}

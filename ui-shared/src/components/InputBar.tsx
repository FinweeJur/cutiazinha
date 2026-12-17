import { forwardRef, useCallback, useId, useImperativeHandle, useRef, useState, type KeyboardEvent } from 'react';
import { uploadArquivo } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { useAudio } from '../hooks/useAudio';
import { useT } from '../i18n';
import type { Anexo } from '../types';
import { IndicadorContexto } from './IndicadorContexto';

export interface InputBarRef {
  focar: () => void;
  preencher: (texto: string) => void;
}

interface Props {
  onEnviar: (texto: string, anexos: Anexo[]) => void;
  onParar: () => void;
}

export const InputBar = forwardRef<InputBarRef, Props>(function InputBar({ onEnviar, onParar }, ref) {
  const t = useT();
  const estaEnviando = useAppStore((s) => s.estaEnviando);
  const presets = useAppStore((s) => s.presets);
  const presetAtual = useAppStore((s) => s.presetAtual);
  const setPresetAtual = useAppStore((s) => s.setPresetAtual);
  const anunciar = useAppStore((s) => s.anunciar);

  const [texto, setTexto] = useState('');
  const [anexos, setAnexos] = useState<Anexo[]>([]);
  const [erro, setErro] = useState('');
  const [enviandoArquivo, setEnviandoArquivo] = useState(false);
  const areaRef = useRef<HTMLTextAreaElement>(null);
  const arquivoRef = useRef<HTMLInputElement>(null);
  const idPreset = useId();
  const idErro = useId();
  const idDica = useId();

  useImperativeHandle(ref, () => ({
    focar: () => areaRef.current?.focus(),
    preencher: (v: string) => {
      setTexto(v);
      areaRef.current?.focus();
    },
  }));

  const onTextoVoz = useCallback((v: string) => {
    setTexto((atual) => (atual ? `${atual} ${v}` : v));
    areaRef.current?.focus();
    anunciar(t('entrada.transcrito'));
  }, [anunciar, t]);
  // O erro aparece num role="alert": não anunciamos duas vezes.
  const onErroVoz = useCallback((m: string) => setErro(m), []);
  const audio = useAudio(onTextoVoz, onErroVoz);

  const enviar = () => {
    if (estaEnviando || (!texto.trim() && anexos.length === 0)) return;
    onEnviar(texto, anexos);
    setTexto('');
    setAnexos([]);
    setErro('');
  };

  const onTecla = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault();
      enviar();
    }
  };

  const anexar = async (lista: FileList | null) => {
    if (!lista) return;
    setErro('');
    setEnviandoArquivo(true);
    for (const f of Array.from(lista)) {
      try {
        const r = await uploadArquivo(f);
        setAnexos((a) => [...a, { nome: r.nome, tipo: r.tipo, tamanho: f.size, texto: r.texto }]);
        anunciar(r.preview);
      } catch (e) {
        setErro((e as Error).message);
      }
    }
    setEnviandoArquivo(false);
    if (arquivoRef.current) arquivoRef.current.value = '';
  };

  const botao = 'alvo flex items-center justify-center rounded-lg border-2 border-borda text-xl hover:border-primaria disabled:opacity-50';

  return (
    <div className="border-t border-borda-suave bg-superficie px-3 py-3 sm:px-6">
      <div className="mx-auto max-w-4xl">
        <div className="mb-2 flex flex-wrap items-center gap-2 text-sm">
          <label htmlFor={idPreset} className="font-bold">{t('entrada.preset')}</label>
          <select id={idPreset} value={presetAtual} onChange={(e) => setPresetAtual(e.target.value)}
            className="alvo rounded-lg border-2 border-borda bg-superficie px-2 text-texto">
            <option value="">{t('entrada.preset.nenhum')}</option>
            {presets.map((p) => (
              <option key={p.id} value={p.id}>{p.nome}</option>
            ))}
          </select>
          <span className="flex-1" />
          <IndicadorContexto />
        </div>

        {anexos.length > 0 && (
          <ul className="mb-2 flex flex-wrap gap-2" aria-label={t('entrada.anexos')}>
            {anexos.map((a, i) => (
              <li key={`${a.nome}-${i}`} className="flex items-center gap-1 rounded-lg border border-borda px-2 text-sm">
                {a.nome}
                <button type="button" className="alvo rounded hover:bg-superficie-2"
                  aria-label={t('entrada.remover.anexo', { nome: a.nome })}
                  onClick={() => setAnexos((l) => l.filter((_, j) => j !== i))}>
                  <span aria-hidden="true">×</span>
                </button>
              </li>
            ))}
          </ul>
        )}

        {erro && <p id={idErro} role="alert" className="mb-2 text-sm text-perigo">{erro}</p>}
        {audio.estado !== 'parado' && (
          <p role="status" className="mb-2 text-sm text-texto-suave">
            {audio.estado === 'gravando' ? t('entrada.gravando') : t('entrada.transcrevendo')}
          </p>
        )}

        <p id={idDica} className="mb-1 text-sm text-texto-suave">{t('entrada.dica')}</p>
        <div className="flex flex-wrap items-end gap-2 sm:flex-nowrap">
          <input ref={arquivoRef} type="file" className="sr-only" tabIndex={-1} aria-hidden="true"
            accept="image/*,application/pdf,audio/*" multiple onChange={(e) => anexar(e.target.files)} />
          <button type="button" className={botao} onClick={() => arquivoRef.current?.click()}
            disabled={enviandoArquivo} aria-label={t('entrada.anexar')} title={t('entrada.anexar')}>
            <span aria-hidden="true">📎</span>
          </button>
          <button type="button" className={botao}
            onClick={audio.estado === 'gravando' ? audio.parar : audio.iniciar}
            disabled={audio.estado === 'transcrevendo'}
            aria-label={audio.estado === 'gravando' ? t('entrada.parar.gravacao') : t('entrada.gravar')}
            title={audio.estado === 'gravando' ? t('entrada.parar.gravacao') : t('entrada.gravar')}>
            <span aria-hidden="true">{audio.estado === 'gravando' ? '⏹️' : '🎤'}</span>
          </button>

          <label htmlFor="campo-mensagem" className="sr-only">{t('entrada.rotulo')}</label>
          <textarea
            id="campo-mensagem"
            ref={areaRef}
            value={texto}
            onChange={(e) => setTexto(e.target.value)}
            onKeyDown={onTecla}
            rows={2}
            placeholder={t('entrada.placeholder')}
            aria-describedby={erro ? `${idDica} ${idErro}` : idDica}
            className="order-first min-h-[44px] w-full min-w-0 flex-1 basis-full resize-y rounded-lg sm:order-none sm:basis-0 border-2 border-borda bg-superficie px-3 py-2 text-texto placeholder:text-texto-suave"
          />

          <span className="flex-1 sm:hidden" aria-hidden="true" />
          {estaEnviando ? (
            <button type="button" onClick={onParar}
              className="alvo rounded-lg border-2 border-perigo px-4 font-bold text-perigo hover:bg-superficie-2">
              <span aria-hidden="true">⏹️ </span>{t('entrada.parar')}
            </button>
          ) : (
            <button type="button" onClick={enviar} disabled={!texto.trim() && anexos.length === 0}
              className="alvo rounded-lg bg-primaria px-4 font-bold text-primaria-texto hover:bg-primaria-forte disabled:opacity-50">
              <span aria-hidden="true">➤ </span>{t('entrada.enviar')}
            </button>
          )}
        </div>
      </div>
    </div>
  );
});

import { memo, useState } from 'react';
import type { Mensagem } from '../types';
import { useT } from '../i18n';
import { Markdown } from './Markdown';

interface Props {
  mensagem: Mensagem;
  respondendo: boolean;
  falando: boolean;
  podeFalar: boolean;
  onOuvir: () => void;
  onPararOuvir: () => void;
}

function ChatBubbleBase({ mensagem, respondendo, falando, podeFalar, onOuvir, onPararOuvir }: Props) {
  const t = useT();
  const [copiado, setCopiado] = useState(false);
  const [erroCopia, setErroCopia] = useState(false);
  const ehPessoa = mensagem.papel === 'user';

  const copiar = async () => {
    try {
      await navigator.clipboard.writeText(mensagem.conteudo);
      setCopiado(true);
      setTimeout(() => setCopiado(false), 2000);
    } catch {
      setErroCopia(true);
    }
  };

  return (
    <article
      className={`flex ${ehPessoa ? 'justify-end' : 'justify-start'}`}
      aria-label={ehPessoa ? t('msg.voce') : t('msg.cutia')}
      aria-busy={respondendo || undefined}
    >
      <div
        className={`max-w-[92%] rounded-2xl border px-4 py-3 sm:max-w-[80%] ${
          ehPessoa
            ? 'rounded-br-sm border-transparent bg-balao-usuario text-balao-usuario-texto'
            : 'rounded-bl-sm border-borda-suave bg-superficie text-texto'
        }`}
      >
        <h2 className="sr-only">{ehPessoa ? t('msg.voce') : t('msg.cutia')}</h2>

        {mensagem.anexos && mensagem.anexos.length > 0 && (
          <ul className="mb-2 flex flex-wrap gap-1" aria-label={t('entrada.anexos')}>
            {mensagem.anexos.map((a) => (
              <li key={a.nome} className="rounded border border-current px-2 py-0.5 text-sm">
                {t('msg.anexo', { nome: a.nome })}
              </li>
            ))}
          </ul>
        )}

        {ehPessoa ? (
          <p className="whitespace-pre-wrap break-words">{mensagem.conteudo}</p>
        ) : mensagem.conteudo ? (
          <Markdown texto={mensagem.conteudo} />
        ) : respondendo ? (
          <p className="text-texto-suave">
            <span aria-hidden="true" className="inline-block animate-pulse">●●●</span>
            <span className="sr-only">{t('status.respondendo')}</span>
          </p>
        ) : null}

        {mensagem.erro && (
          <p role="alert" className="mt-2 rounded-lg border-2 border-perigo px-3 py-2 text-perigo">
            <span aria-hidden="true">⚠️ </span>
            {mensagem.erro}
          </p>
        )}

        {!ehPessoa && mensagem.conteudo && !respondendo && (
          <div className="mt-2 flex flex-wrap items-center gap-2 border-t border-borda-suave pt-2 text-sm">
            {mensagem.provedor && (
              <span className="rounded-full border border-borda px-2 py-0.5 text-texto-suave">
                <span aria-hidden="true">{mensagem.provedorLocal ? '🏠 ' : '☁️ '}</span>
                {t('msg.provedor', { nome: mensagem.provedor })}
                {mensagem.provedorLocal !== undefined && ` (${mensagem.provedorLocal ? t('msg.local') : t('msg.remoto')})`}
              </span>
            )}
            <span className="flex-1" />
            {podeFalar && (
              <button type="button" onClick={falando ? onPararOuvir : onOuvir}
                className="alvo rounded-lg px-2 hover:bg-superficie-2">
                <span aria-hidden="true">{falando ? '⏹️ ' : '🔊 '}</span>
                {falando ? t('msg.parar.ouvir') : t('msg.ouvir')}
              </button>
            )}
            <button type="button" onClick={copiar} className="alvo rounded-lg px-2 hover:bg-superficie-2">
              <span aria-hidden="true">{copiado ? '✅ ' : '📋 '}</span>
              {copiado ? t('msg.copiado') : t('msg.copiar')}
            </button>
            {erroCopia && <p role="alert" className="w-full text-perigo">{t('msg.copiar.falhou')}</p>}
          </div>
        )}
      </div>
    </article>
  );
}

export const ChatBubble = memo(ChatBubbleBase);

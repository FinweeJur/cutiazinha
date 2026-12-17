import { useEffect, useId, useState } from 'react';
import { responderAprovacao } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { useT } from '../i18n';
import { Modal } from './Modal';

/** Pergunta à pessoa se a IA pode usar uma ferramenta sensível. */
export function AprovacaoFerramenta() {
  const pedido = useAppStore((s) => s.aprovacao);
  const setAprovacao = useAppStore((s) => s.setAprovacao);
  const t = useT();
  const idDesc = useId();
  const [enviando, setEnviando] = useState(false);
  const anunciar = useAppStore((s) => s.anunciar);

  // Aviso 30 s antes de expirar e explicação quando expira (WCAG 2.2.1).
  useEffect(() => {
    if (!pedido) return;
    const avisos: number[] = [];
    if (pedido.prazo > 45) {
      avisos.push(window.setTimeout(() => anunciar(t('aprovacao.aviso.tempo', { nome: pedido.ferramenta })), (pedido.prazo - 30) * 1000));
    }
    avisos.push(window.setTimeout(() => {
      anunciar(t('aprovacao.expirou', { nome: pedido.ferramenta }));
      setAprovacao(null);
    }, pedido.prazo * 1000));
    return () => avisos.forEach((a) => window.clearTimeout(a));
  }, [pedido, anunciar, setAprovacao, t]);

  if (!pedido) return null;

  const responder = async (aprovado: boolean) => {
    setEnviando(true);
    try {
      await responderAprovacao(pedido.id, aprovado);
    } catch {
      /* pedido expirado: o core já negou */
    } finally {
      setEnviando(false);
      setAprovacao(null);
    }
  };

  return (
    <Modal
      aberto
      papel="alertdialog"
      titulo={t('aprovacao.titulo')}
      descricaoId={idDesc}
      onFechar={() => responder(false)}
      largura="max-w-lg"
      rodape={
        <>
          <button type="button" data-foco-inicial disabled={enviando} onClick={() => responder(false)}
            className="alvo rounded-lg border-2 border-borda px-4 font-bold hover:bg-superficie-2">
            {t('aprovacao.negar')}
          </button>
          <button type="button" disabled={enviando} onClick={() => responder(true)}
            className="alvo rounded-lg bg-primaria px-4 font-bold text-primaria-texto hover:bg-primaria-forte">
            {t('aprovacao.permitir')}
          </button>
        </>
      }
    >
      <p id={idDesc}>{t('aprovacao.texto', { nome: pedido.ferramenta })}</p>
      {pedido.descricao && (
        <>
          <h3 className="mt-3 font-bold">{t('aprovacao.descricao.servidor')}</h3>
          <p className="text-texto-suave">{pedido.descricao}</p>
        </>
      )}
      <h3 className="mt-3 font-bold">{t('aprovacao.argumentos')}</h3>
      <pre className="mt-1 max-h-48 overflow-auto rounded-lg border border-borda-suave bg-superficie-2 p-2 text-sm whitespace-pre-wrap" tabIndex={0}>
        {pedido.argumentos || '{}'}
      </pre>
      <p className="mt-3 text-sm text-texto-suave">{t('aprovacao.prazo', { s: pedido.prazo })}</p>
    </Modal>
  );
}

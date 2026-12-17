import { useCallback, useRef } from 'react';
import { listarConversas, listarMensagens, streamSSE } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { traduz } from '../i18n';
import type { Anexo, Mensagem, PedidoAprovacao, StatusFerramenta, Uso } from '../types';
import type { EventoSSE } from '../api/sse';

let contador = 0;

/** Até ~600 caracteres, cortando no fim de uma frase ou palavra. */
export function trechoParaAnuncio(texto: string, max = 600): string {
  if (texto.length <= max) return texto;
  const corte = texto.slice(0, max);
  const fimFrase = Math.max(corte.lastIndexOf('. '), corte.lastIndexOf('! '), corte.lastIndexOf('? '));
  if (fimFrase > max / 2) return corte.slice(0, fimFrase + 1);
  const espaco = corte.lastIndexOf(' ');
  return (espaco > 0 ? corte.slice(0, espaco) : corte) + '…';
}
export const novoId = () => `${Date.now().toString(36)}-${(contador++).toString(36)}`;

/** Converte o histórico local no formato que o core espera. */
function paraCore(m: Mensagem) {
  let conteudo = m.conteudo;
  const textos = (m.anexos ?? []).filter((a) => a.texto);
  for (const a of textos) conteudo += `\n\n[Conteúdo do anexo ${a.nome}]\n${a.texto}`;
  return { role: m.papel, content: conteudo };
}

export function useChat() {
  const cancelarRef = useRef<(() => void) | null>(null);
  const textoRef = useRef('');

  const enviar = useCallback((texto: string, anexos: Anexo[] = []) => {
    const st = useAppStore.getState();
    if (st.estaEnviando || (!texto.trim() && anexos.length === 0)) return;
    const t = (c: Parameters<typeof traduz>[1], v?: Record<string, string | number>) => traduz(st.idioma, c, v);

    const pergunta: Mensagem = { id: novoId(), papel: 'user', conteudo: texto.trim(), anexos, timestamp: Date.now() };
    const resposta: Mensagem = { id: novoId(), papel: 'assistant', conteudo: '', timestamp: Date.now() };
    const historico = [...st.mensagens.filter((m) => !m.erro), pergunta];

    st.addMensagem(pergunta);
    st.addMensagem(resposta);
    st.setEstaEnviando(true);
    st.setAviso('');
    st.setFerramenta(null);
    st.anunciar(t('status.respondendo'));
    textoRef.current = '';
    let falhou = false;
    // O core manda o uso ACUMULADO desta resposta: somamos à base da conversa.
    const usoBase = { ...st.uso };

    const onEvento = ({ tipo, dados }: EventoSSE) => {
      const s = useAppStore.getState();
      const d = (dados ?? {}) as Record<string, unknown>;
      switch (tipo) {
        case 'conversa':
          if (typeof d.id === 'string') s.setConversaAtual(d.id);
          break;
        case 'provedor':
          s.atualizaUltima((m) => ({ ...m, provedor: String(d.nome ?? ''), provedorLocal: Boolean(d.local) }));
          break;
        case 'delta':
          textoRef.current += String(d.texto ?? '');
          s.atualizaUltima((m) => ({ ...m, conteudo: textoRef.current }));
          break;
        case 'uso': {
          const u = d as unknown as Uso;
          s.setUso({ entrada: usoBase.entrada + (u.entrada ?? 0), saida: usoBase.saida + (u.saida ?? 0) });
          break;
        }
        case 'aviso':
          s.setAviso(String(d.texto ?? ''));
          s.anunciar(String(d.texto ?? ''));
          break;
        case 'ferramenta': {
          const f = d as unknown as StatusFerramenta;
          s.setFerramenta(f);
          const chave = f.status === 'executando' ? 'status.ferramenta'
            : f.status === 'ok' ? 'status.ferramenta.ok'
            : f.status === 'negada' ? 'status.ferramenta.negada' : 'status.ferramenta.erro';
          s.anunciar(t(chave, { nome: f.nome }));
          break;
        }
        case 'aprovacao':
          s.setAprovacao(d as unknown as PedidoAprovacao);
          break;
        case 'erro':
          falhou = true;
          // O balão mostra o erro com role="alert": não anunciamos duas vezes.
          s.atualizaUltima((m) => ({ ...m, erro: String(d.mensagem ?? t('erro.generico')) }));
          break;
        case 'fim':
          if (typeof d.conversa_id === 'string') s.setConversaAtual(d.conversa_id);
          break;
      }
    };

    cancelarRef.current = streamSSE(
      '/api/chat/stream',
      {
        conversa_id: st.conversaAtual ?? '',
        preset_id: st.presetAtual,
        mensagens: historico.map(paraCore),
      },
      onEvento,
      (msg) => {
        falhou = true;
        useAppStore.getState().atualizaUltima((m) => ({ ...m, erro: msg || t('erro.generico') }));
      },
      () => {
        const s = useAppStore.getState();
        s.setEstaEnviando(false);
        s.setAprovacao(null);
        cancelarRef.current = null;
        if (!falhou) {
          // Anuncia a resposta UMA vez (não token a token). Com a leitura
          // automática ligada, a voz já lê tudo: anunciamos só que ficou pronta.
          s.anunciar(s.prefs.lerAuto ? t('status.respondeu') : `${t('status.respondeu')} ${trechoParaAnuncio(textoRef.current)}`);
        }
        listarConversas().then(s.setConversas).catch(() => undefined);
      },
    );
  }, []);

  const parar = useCallback(() => {
    if (cancelarRef.current) {
      cancelarRef.current();
      cancelarRef.current = null;
      const s = useAppStore.getState();
      s.setEstaEnviando(false);
      s.setAprovacao(null);
      s.anunciar(traduz(s.idioma, 'status.parou'));
    }
  }, []);

  /** Abre uma conversa salva no histórico. */
  const abrir = useCallback(async (id: string) => {
    const s = useAppStore.getState();
    if (s.estaEnviando) return;
    const salvas = await listarMensagens(id);
    let entrada = 0;
    let saida = 0;
    const msgs: Mensagem[] = salvas
      .filter((m) => m.papel === 'user' || m.papel === 'assistant')
      .map((m) => {
        entrada += m.tokensEntrada ?? 0;
        saida += m.tokensSaida ?? 0;
        return {
          id: `s${m.id}`,
          papel: m.papel,
          conteudo: m.conteudo,
          timestamp: m.enviadaEm * 1000,
          provedor: m.provedor || undefined,
        };
      });
    s.setMensagens(msgs);
    s.setConversaAtual(id);
    s.setUso({ entrada, saida });
    s.setAviso('');
    s.setFerramenta(null);
  }, []);

  return { enviar, parar, abrir };
}

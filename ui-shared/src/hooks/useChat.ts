import { useRef, useCallback } from 'react';
import { streamChat, uploadArquivo } from '../api/api';
import { useAppStore } from '../store/useAppStore';

export function useChat() {
  const {
    mensagens,
    addMensagem,
    updateLastMensagem,
    setEstaEnviando,
    config,
  } = useAppStore();

  const abortRef = useRef<(() => void) | null>(null);

  const enviarMensagem = useCallback(async (texto: string, anexos?: File[]) => {
    if (!texto.trim() && (!anexos || anexos.length === 0)) return;

    setEstaEnviando(true);

    const anexosInfo = [];
    if (anexos) {
      for (const file of anexos) {
        try {
          const info = await uploadArquivo(file);
          anexosInfo.push({ tipo: info.tipo, nome: info.nome, tamanho: file.size });
        } catch {
          // ignora falha de upload individual
        }
      }
    }

    const userMsg = {
      id: crypto.randomUUID(),
      papel: 'user' as const,
      conteudo: texto,
      timestamp: Date.now(),
      anexos: anexosInfo,
    };
    addMensagem(userMsg);

    const assistantMsg = {
      id: crypto.randomUUID(),
      papel: 'assistant' as const,
      conteudo: '',
      timestamp: Date.now(),
    };
    addMensagem(assistantMsg);

    const historico = mensagens.concat(userMsg).map((m) => ({
      role: m.papel,
      content: m.conteudo,
    }));

    const modelo = config.modelo_remoto || 'deepseek-chat';

    abortRef.current = streamChat(
      historico,
      modelo,
      (delta) => updateLastMensagem(delta),
      () => setEstaEnviando(false),
      (err) => {
        updateLastMensagem(`\n\nErro: ${err}`);
        setEstaEnviando(false);
      }
    );
  }, [mensagens, addMensagem, updateLastMensagem, setEstaEnviando, config]);

  const cancelar = useCallback(() => {
    if (abortRef.current) {
      abortRef.current();
      abortRef.current = null;
      setEstaEnviando(false);
    }
  }, [setEstaEnviando]);

  return { enviarMensagem, cancelar };
}

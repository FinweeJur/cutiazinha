import { useEffect, useRef } from 'react';
import { useAppStore } from '../store/useAppStore';
import { ChatBubble } from './ChatBubble';
import { InputBar } from './InputBar';
import { SugestoesIniciais } from './SugestoesIniciais';
import { useChat } from '../hooks/useChat';

export function ChatArea() {
  const { mensagens, sugestoes, estaEnviando } = useAppStore();
  const { enviarMensagem, cancelar } = useChat();
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [mensagens]);

  const handleSugestao = (prompt: string) => {
    enviarMensagem(prompt, []);
  };

  return (
    <div className="flex h-full flex-col">
      <div className="flex-1 overflow-y-auto p-4">
        {mensagens.length === 0 ? (
          <SugestoesIniciais sugestoes={sugestoes} onSelecionar={handleSugestao} />
        ) : (
          <div className="mx-auto flex max-w-3xl flex-col gap-4">
            {mensagens.map((m) => (
              <ChatBubble key={m.id} mensagem={m} />
            ))}
            <div ref={bottomRef} />
          </div>
        )}
      </div>
      <InputBar onEnviar={enviarMensagem} estaEnviando={estaEnviando} onCancelar={cancelar} />
    </div>
  );
}

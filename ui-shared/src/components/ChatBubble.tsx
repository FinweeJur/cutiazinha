import type { Mensagem } from '../types';
import { ProviderBadge } from './ProviderBadge';

interface Props {
  mensagem: Mensagem;
}

export function ChatBubble({ mensagem }: Props) {
  const isUser = mensagem.papel === 'user';
  const isSystem = mensagem.papel === 'system';

  if (isSystem) return null;

  return (
    <div className={`flex w-full ${isUser ? 'justify-end' : 'justify-start'}`}>
      <div
        className={`max-w-[85%] md:max-w-[70%] rounded-2xl px-4 py-3 ${
          isUser
            ? 'bg-cutia-600 text-white rounded-br-none'
            : 'bg-gray-100 text-gray-900 dark:bg-gray-800 dark:text-gray-100 rounded-bl-none'
        }`}
      >
        <div className="whitespace-pre-wrap text-sm md:text-base">{mensagem.conteudo}</div>
        {mensagem.anexos && mensagem.anexos.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-2">
            {mensagem.anexos.map((a, i) => (
              <span
                key={i}
                className="inline-flex items-center rounded-full bg-white/20 px-2 py-1 text-xs"
              >
                📎 {a.nome}
              </span>
            ))}
          </div>
        )}
        <div className="mt-1 flex justify-end">
          <ProviderBadge provedor={mensagem.provedor} />
        </div>
      </div>
    </div>
  );
}

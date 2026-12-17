import { useEffect, useRef } from 'react';
import { useAppStore } from '../store/useAppStore';
import { useFala } from '../hooks/useFala';
import { useT } from '../i18n';
import { ChatBubble } from './ChatBubble';
import { SugestoesIniciais } from './SugestoesIniciais';

export function ChatArea({ onEscolherSugestao }: { onEscolherSugestao: (p: string) => void }) {
  const mensagens = useAppStore((s) => s.mensagens);
  const estaEnviando = useAppStore((s) => s.estaEnviando);
  const aviso = useAppStore((s) => s.aviso);
  const ferramentas = useAppStore((s) => s.ferramentas);
  const lerAuto = useAppStore((s) => s.prefs.lerAuto);
  const fala = useFala();
  const t = useT();
  const fimRef = useRef<HTMLDivElement>(null);
  const ultimaLida = useRef<string | null>(null);

  // Só acompanha o fim se a pessoa já estiver perto dele: quem subiu para
  // reler (ou usa lupa) não é puxado de volta a cada pedaço da resposta.
  useEffect(() => {
    const fim = fimRef.current;
    const rolagem = fim?.closest('.overflow-y-auto');
    if (!fim || !rolagem) return;
    const distancia = rolagem.scrollHeight - rolagem.scrollTop - rolagem.clientHeight;
    if (distancia < 160) fim.scrollIntoView({ block: 'end' });
  }, [mensagens]);

  // Leitura automática da resposta pronta (opcional).
  const ultima = mensagens[mensagens.length - 1];
  const { falar, disponivel } = fala;
  useEffect(() => {
    if (!lerAuto || !disponivel || estaEnviando || !ultima || ultima.papel !== 'assistant' || !ultima.conteudo) return;
    if (ultimaLida.current === ultima.id) return;
    ultimaLida.current = ultima.id;
    falar(ultima.id, ultima.conteudo);
  }, [lerAuto, disponivel, estaEnviando, ultima, falar]);

  if (mensagens.length === 0) return <SugestoesIniciais onEscolher={onEscolherSugestao} />;

  return (
    <div className="mx-auto flex max-w-4xl flex-col gap-4 px-3 py-4 sm:px-6">
      {aviso && (
        <p className="rounded-lg border-2 border-aviso-texto bg-aviso-fundo px-3 py-2 text-aviso-texto">
          <span aria-hidden="true">ℹ️ </span>
          {aviso}
        </p>
      )}
      {mensagens.map((m, i) => (
        <ChatBubble
          key={m.id}
          mensagem={m}
          respondendo={estaEnviando && i === mensagens.length - 1}
          falando={fala.falandoId === m.id}
          podeFalar={fala.disponivel}
          onOuvir={() => fala.falar(m.id, m.conteudo)}
          onPararOuvir={fala.parar}
        />
      ))}
      {ferramentas.length > 0 && (
        <ul className="text-sm text-texto-suave" aria-label={t('ferramentas.lista')}>
          {ferramentas.map((f) => (
            <li key={f.id}>
              <span aria-hidden="true">🔧 </span>
              {f.status === 'executando' ? t('status.ferramenta', { nome: f.nome })
                : f.status === 'ok' ? t('status.ferramenta.ok', { nome: f.nome })
                : f.status === 'negada' ? t('status.ferramenta.negada', { nome: f.nome })
                : t('status.ferramenta.erro', { nome: f.nome })}
            </li>
          ))}
        </ul>
      )}
      <div ref={fimRef} />
    </div>
  );
}

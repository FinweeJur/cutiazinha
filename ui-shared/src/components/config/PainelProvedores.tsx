import { useEffect, useState } from 'react';
import { fetchProviders } from '../../api/api';
import { useT } from '../../i18n';
import type { Config, ProviderInfo } from '../../types';
import { CampoMarcar, CampoSelect, CampoTexto, botaoSecundario } from './Campos';

interface Props {
  rascunho: Config;
  mudar: (chave: string, valor: string) => void;
  original: Config;
  onAbrirAssistente?: () => void;
}

export function PainelProvedores({ rascunho, mudar, original, onAbrirAssistente }: Props) {
  const t = useT();
  const [provedores, setProvedores] = useState<ProviderInfo[]>([]);
  useEffect(() => {
    fetchProviders().then(setProvedores).catch(() => setProvedores([]));
  }, []);

  // Campos secretos: o core devolve só a máscara (••••1234). Deixar vazio = manter.
  const segredo = (chave: string, rotulo: string) => (
    <CampoTexto key={chave} rotulo={rotulo} tipo="password" autoComplete="off"
      valor={rascunho[chave] === original[chave] ? '' : (rascunho[chave] ?? '')}
      placeholder={original[chave] ? `${original[chave]} (${t('config.chave.definida')})` : ''}
      onMudar={(v) => mudar(chave, v === '' ? original[chave] ?? '' : v)} ajuda={t('config.chave.ajuda')} />
  );

  return (
    <div>
      {onAbrirAssistente && (
        <div className="mb-4">
          <button type="button" className={botaoSecundario} onClick={onAbrirAssistente} aria-describedby="ajuda-assistente">
            <span aria-hidden="true">🧭 </span>{t('pu.abrir')}
          </button>
          <p id="ajuda-assistente" className="mt-1 text-sm text-texto-suave">{t('pu.abrir.ajuda')}</p>
        </div>
      )}
      {provedores.length > 0 && (
        <section className="mb-4 rounded-lg border-2 border-borda-suave p-3" aria-labelledby="titulo-ativos">
          <h3 id="titulo-ativos" className="font-bold">{t('config.provedores.ativos')}</h3>
          <ul className="mt-1 list-disc pl-6">
            {provedores.map((p) => (
              <li key={p.nome}>
                {p.nome} — {p.tipo === 'local' ? t('msg.local') : t('msg.remoto')}
                {p.principal && ` (${t('config.provedores.principal')})`}
              </li>
            ))}
          </ul>
        </section>
      )}
      <CampoMarcar rotulo={t('config.fallback')} marcado={rascunho.fallback_ativo !== '0'}
        onMudar={(v) => mudar('fallback_ativo', v ? '1' : '0')} ajuda={t('config.fallback.ajuda')} />

      <h3 className="mb-2 mt-4 text-lg font-bold">{t('config.secao.local')}</h3>
      <CampoTexto rotulo={t('config.ollama')} tipo="url" valor={rascunho.ollama_base_url ?? ''} placeholder="http://localhost:11434"
        onMudar={(v) => mudar('ollama_base_url', v)} />
      <CampoTexto rotulo={t('config.modelo.local')} valor={rascunho.modelo_local ?? ''} placeholder="llama3.2:3b"
        onMudar={(v) => mudar('modelo_local', v)} />
      <CampoTexto rotulo={t('config.llamacpp')} tipo="url" valor={rascunho.llamacpp_base_url ?? ''} placeholder="http://localhost:8081"
        onMudar={(v) => mudar('llamacpp_base_url', v)} />

      <h3 className="mb-2 mt-4 text-lg font-bold">{t('config.secao.nuvem')}</h3>
      <CampoSelect rotulo={t('config.provedor.remoto')} valor={rascunho.provedor_remoto ?? ''} onMudar={(v) => mudar('provedor_remoto', v)}
        opcoes={[
          { valor: '', rotulo: t('config.automatico') },
          { valor: 'maritaca', rotulo: t('config.maritaca.opcao') },
          { valor: 'deepseek', rotulo: 'DeepSeek' },
        ]} />
      {segredo('maritaca_api_key', t('config.maritaca'))}
      {segredo('deepseek_api_key', t('config.deepseek'))}
      <CampoTexto rotulo={t('config.modelo.remoto')} valor={rascunho.modelo_remoto ?? ''} onMudar={(v) => mudar('modelo_remoto', v)} />
      <CampoTexto rotulo={t('config.generico')} tipo="url" valor={rascunho.generico_base_url ?? ''} onMudar={(v) => mudar('generico_base_url', v)} />
      {segredo('generico_api_key', t('config.generico.chave'))}
    </div>
  );
}

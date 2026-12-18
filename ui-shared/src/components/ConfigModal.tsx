import { useEffect, useState } from 'react';
import { useAppStore } from '../store/useAppStore';
import { useSalvarConfig } from '../hooks/useConfig';
import { idiomasDisponiveis, useT } from '../i18n';
import type { Config } from '../types';
import { Modal } from './Modal';
import { Abas } from './config/Abas';
import { CampoSelect, botaoPrimario, botaoSecundario } from './config/Campos';
import { PainelAcessibilidade } from './config/PainelAcessibilidade';
import { PainelFerramentas } from './config/PainelFerramentas';
import { PainelPrivacidade } from './config/PainelPrivacidade';
import { PainelProvedores } from './config/PainelProvedores';

export function ConfigModal({ aberto, onFechar, abaInicial = 'geral', onAbrirAssistente }: {
  aberto: boolean; onFechar: () => void; abaInicial?: string; onAbrirAssistente?: () => void;
}) {
  const t = useT();
  const config = useAppStore((s) => s.config);
  const anunciar = useAppStore((s) => s.anunciar);
  const salvarConfig = useSalvarConfig();
  const [rascunho, setRascunho] = useState<Config>(config);
  const [aba, setAba] = useState(abaInicial);
  const [erro, setErro] = useState('');
  const [salvando, setSalvando] = useState(false);

  useEffect(() => {
    if (aberto) {
      setRascunho(config);
      setErro('');
      setAba(abaInicial);
    }
    // Reinicia o rascunho só ao abrir.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [aberto]);

  const mudar = (chave: string, valor: string) => setRascunho((r) => ({ ...r, [chave]: valor }));

  const salvar = async () => {
    const mudancas: Config = {};
    for (const [k, v] of Object.entries(rascunho)) {
      if (k.startsWith('a11y_')) continue; // já salvas na hora
      if (config[k] !== v) mudancas[k] = v;
    }
    setSalvando(true);
    setErro('');
    try {
      if (Object.keys(mudancas).length > 0) await salvarConfig(mudancas);
      anunciar(t('config.salvo'));
      onFechar();
    } catch (e) {
      setErro((e as Error).message);
    } finally {
      setSalvando(false);
    }
  };

  const geral = (
    <div>
      <CampoSelect rotulo={t('config.idioma')} valor={rascunho.idioma || 'pt-BR'} onMudar={(v) => mudar('idioma', v)}
        opcoes={idiomasDisponiveis.map((i) => ({ valor: i.codigo, rotulo: i.nome }))} />
      <CampoSelect rotulo={t('config.roteamento')} valor={rascunho.roteamento_modo || 'local'} onMudar={(v) => mudar('roteamento_modo', v)}
        ajuda={t('config.roteamento.ajuda')}
        opcoes={[
          { valor: 'local', rotulo: t('config.roteamento.local') },
          { valor: 'auto', rotulo: t('config.roteamento.auto') },
          { valor: 'remoto', rotulo: t('config.roteamento.remoto') },
        ]} />
    </div>
  );

  return (
    <Modal aberto={aberto} titulo={t('config.titulo')} onFechar={onFechar} largura="max-w-3xl"
      rodape={
        <>
          {erro && <p role="alert" className="mr-auto self-center text-perigo">{erro}</p>}
          <button type="button" className={botaoSecundario} onClick={onFechar}>{t('config.cancelar')}</button>
          <button type="button" className={botaoPrimario} onClick={salvar} disabled={salvando}>{t('config.salvar')}</button>
        </>
      }>
      <Abas ativa={aba} onTrocar={setAba} abas={[
        { id: 'geral', rotulo: t('config.aba.geral'), conteudo: geral },
        { id: 'provedores', rotulo: t('config.aba.provedores'), conteudo: <PainelProvedores rascunho={rascunho} mudar={mudar} original={config} onAbrirAssistente={onAbrirAssistente} /> },
        { id: 'ferramentas', rotulo: t('config.aba.ferramentas'), conteudo: <PainelFerramentas rascunho={rascunho} mudar={mudar} /> },
        { id: 'acessibilidade', rotulo: t('config.aba.acessibilidade'), conteudo: <PainelAcessibilidade rascunho={rascunho} mudar={mudar} /> },
        { id: 'privacidade', rotulo: t('config.aba.privacidade'), conteudo: <PainelPrivacidade rascunho={rascunho} mudar={mudar} /> },
      ]} />
    </Modal>
  );
}

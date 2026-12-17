import { useId, useState } from 'react';
import { exportarConversas, importarConversas, listarConversas } from '../../api/api';
import { useAppStore } from '../../store/useAppStore';
import { useT } from '../../i18n';
import type { Config } from '../../types';
import { CampoMarcar, CampoTexto, botaoPrimario, botaoSecundario } from './Campos';

// AGPL-3.0, seção 13: quem usa pela rede precisa achar o código-fonte.
const CODIGO_FONTE = 'https://github.com/FinweeJur/cutiazinha';

interface Props {
  rascunho: Config;
  mudar: (chave: string, valor: string) => void;
}

export function PainelPrivacidade({ rascunho, mudar }: Props) {
  const t = useT();
  const setConversas = useAppStore((s) => s.setConversas);
  const anunciar = useAppStore((s) => s.anunciar);
  const [senhaExp, setSenhaExp] = useState('');
  const [senhaImp, setSenhaImp] = useState('');
  const [arquivo, setArquivo] = useState<File | null>(null);
  const [status, setStatus] = useState('');
  const idArquivo = useId();

  const avisar = (m: string) => {
    setStatus(m);
    anunciar(m);
  };

  const exportar = async () => {
    try {
      const dados = await exportarConversas(senhaExp);
      const blob = new Blob([JSON.stringify(dados, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = senhaExp ? 'cutiazinha-conversas-protegido.json' : 'cutiazinha-conversas.json';
      a.click();
      URL.revokeObjectURL(url);
      avisar(t('priv.exportado'));
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  const importar = async () => {
    if (!arquivo) return;
    try {
      const dados = JSON.parse(await arquivo.text());
      const r = await importarConversas(dados, senhaImp);
      avisar(t('priv.importado', { n: r.importadas, i: r.ignoradas }));
      listarConversas().then(setConversas).catch(() => undefined);
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  return (
    <div>
      <CampoMarcar rotulo={t('priv.historico')} marcado={rascunho.criptografar_historico !== '0'}
        onMudar={(v) => mudar('criptografar_historico', v ? '1' : '0')} ajuda={t('priv.historico.ajuda')} />

      <fieldset className="mb-4 rounded-lg border-2 border-borda-suave p-3">
        <legend className="px-1 font-bold">{t('priv.exportar')}</legend>
        <CampoTexto rotulo={t('priv.exportar.senha')} valor={senhaExp} tipo="password" autoComplete="new-password" onMudar={setSenhaExp} />
        <button type="button" className={botaoPrimario} onClick={exportar} disabled={senhaExp.length > 0 && senhaExp.length < 8}>
          {t('priv.exportar')}
        </button>
      </fieldset>

      <fieldset className="rounded-lg border-2 border-borda-suave p-3">
        <legend className="px-1 font-bold">{t('priv.importar')}</legend>
        <label htmlFor={idArquivo} className="font-bold">{t('priv.importar.arquivo')}</label>
        <input id={idArquivo} type="file" accept="application/json,.json" onChange={(e) => setArquivo(e.target.files?.[0] ?? null)}
          className="alvo mt-1 mb-4 block w-full" />
        <CampoTexto rotulo={t('priv.importar.senha')} valor={senhaImp} tipo="password" autoComplete="current-password" onMudar={setSenhaImp} />
        <button type="button" className={botaoSecundario} onClick={importar} disabled={!arquivo}>{t('priv.importar')}</button>
      </fieldset>
      <p role="status" aria-live="polite" className="mt-3 text-sm">{status}</p>
      <p className="mt-3 text-sm text-texto-suave">{t('priv.sobre')}</p>
      <p className="mt-3 text-sm text-texto-suave">{t('sobre.licenca')}</p>
      <p className="mt-1 text-sm">
        <a href={CODIGO_FONTE} target="_blank" rel="noopener noreferrer" className="underline">{t('sobre.codigo')}</a>
      </p>
    </div>
  );
}

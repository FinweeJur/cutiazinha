import { useAppStore, type Tema } from '../../store/useAppStore';
import { useSalvarPrefs } from '../../hooks/useConfig';
import { useT } from '../../i18n';
import type { Config } from '../../types';
import { CampoMarcar, CampoSelect } from './Campos';
import { useId } from 'react';

interface Props {
  rascunho: Config;
  mudar: (chave: string, valor: string) => void;
}

/** Preferências aplicadas na hora (sem precisar salvar), para a pessoa ver o efeito. */
export function PainelAcessibilidade({ rascunho, mudar }: Props) {
  const t = useT();
  const prefs = useAppStore((s) => s.prefs);
  const salvar = useSalvarPrefs();
  const idFonte = useId();
  const idVel = useId();

  const temas: Tema[] = ['sistema', 'claro', 'escuro', 'alto-contraste'];

  return (
    <div>
      <CampoSelect rotulo={t('a11y.tema')} valor={prefs.tema} onMudar={(v) => salvar({ tema: v as Tema })}
        opcoes={temas.map((x) => ({ valor: x, rotulo: t(`tema.${x}`) }))} />

      <div className="mb-4">
        <label htmlFor={idFonte} className="font-bold">{t('a11y.fonte')}: {prefs.fonte}%</label>
        <input id={idFonte} type="range" min={100} max={200} step={10} value={prefs.fonte}
          aria-valuetext={`${prefs.fonte}%`} onChange={(e) => salvar({ fonte: Number(e.target.value) })}
          className="alvo mt-1 w-full accent-[var(--primaria)]" />
      </div>

      <CampoMarcar rotulo={t('a11y.fonte.legivel')} marcado={prefs.fonteLegivel} onMudar={(v) => salvar({ fonteLegivel: v })} />

      <CampoSelect rotulo={t('a11y.espacamento')} valor={prefs.espacamento}
        onMudar={(v) => salvar({ espacamento: v as typeof prefs.espacamento })}
        opcoes={[
          { valor: 'normal', rotulo: t('a11y.espacamento.normal') },
          { valor: 'amplo', rotulo: t('a11y.espacamento.amplo') },
          { valor: 'muito', rotulo: t('a11y.espacamento.muito') },
        ]} />

      <CampoMarcar rotulo={t('a11y.movimento')} marcado={prefs.reduzirMovimento} onMudar={(v) => salvar({ reduzirMovimento: v })} />

      <div className="mb-4">
        <label htmlFor={idVel} className="font-bold">{t('a11y.tts.velocidade')}: {prefs.ttsVelocidade.toFixed(1)}×</label>
        <input id={idVel} type="range" min={0.5} max={2} step={0.1} value={prefs.ttsVelocidade}
          aria-valuetext={t('a11y.tts.valor', { v: prefs.ttsVelocidade.toFixed(1) })} onChange={(e) => salvar({ ttsVelocidade: Number(e.target.value) })}
          className="alvo mt-1 w-full accent-[var(--primaria)]" />
      </div>

      <CampoMarcar rotulo={t('a11y.ler.auto')} marcado={prefs.lerAuto} onMudar={(v) => salvar({ lerAuto: v })} />

      <CampoMarcar rotulo={t('a11y.atalhos.simples')} marcado={prefs.atalhosSimples}
        onMudar={(v) => salvar({ atalhosSimples: v })} ajuda={t('a11y.atalhos.simples.ajuda')} />

      <CampoMarcar rotulo={t('config.linguagem.simples')} marcado={rascunho.linguagem_simples === '1'}
        onMudar={(v) => mudar('linguagem_simples', v ? '1' : '0')} ajuda={t('config.linguagem.simples.ajuda')} />

      <CampoMarcar rotulo={t('a11y.vlibras')} marcado={rascunho.vlibras_ativo === '1'}
        onMudar={(v) => mudar('vlibras_ativo', v ? '1' : '0')} ajuda={t('a11y.vlibras.ajuda')} />

      <p className="mt-4 rounded-lg border-2 border-borda-suave p-3 text-sm">{t('a11y.sobre')}</p>
    </div>
  );
}

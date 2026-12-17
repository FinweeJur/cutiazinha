import { useEffect, useState } from 'react';
import { apagarMCP, ativarSkill, listarMCP, listarSkills, salvarMCP, testarMCP } from '../../api/api';
import { useAppStore } from '../../store/useAppStore';
import { useT } from '../../i18n';
import type { Config, ServidorMCP, Skill } from '../../types';
import { CampoMarcar, CampoSelect, CampoTexto, botaoPrimario, botaoSecundario } from './Campos';

interface Props {
  rascunho: Config;
  mudar: (chave: string, valor: string) => void;
}

const vazio: ServidorMCP = { nome: '', tipo: 'stdio', comando: '', args: [], url: '', confiavel: false, ativo: true };

export function PainelFerramentas({ rascunho, mudar }: Props) {
  const t = useT();
  const anunciar = useAppStore((s) => s.anunciar);
  const [skills, setSkills] = useState<Skill[]>([]);
  const [servidores, setServidores] = useState<ServidorMCP[]>([]);
  const [novo, setNovo] = useState<ServidorMCP>(vazio);
  const [args, setArgs] = useState('');
  const [status, setStatus] = useState('');

  useEffect(() => {
    listarSkills().then(setSkills).catch(() => setSkills([]));
    listarMCP().then(setServidores).catch(() => setServidores([]));
  }, []);

  const avisar = (m: string) => {
    setStatus(m);
    anunciar(m);
  };

  const alternarSkill = async (s: Skill, ativa: boolean) => {
    try {
      await ativarSkill(s.nome, ativa);
      setSkills((l) => l.map((x) => (x.nome === s.nome ? { ...x, ativa } : x)));
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  const adicionar = async () => {
    try {
      const s = await salvarMCP({ ...novo, args: args.trim() ? args.trim().split(/\s+/) : [] });
      setServidores((l) => [...l.filter((x) => x.nome !== s.nome), s]);
      setNovo(vazio);
      setArgs('');
      avisar(t('config.mcp.salvo', { nome: s.nome }));
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  const testar = async (nome: string) => {
    avisar(t('config.mcp.testando', { nome }));
    try {
      const r = await testarMCP(nome);
      avisar(t('config.mcp.ok', { nome, n: r.ferramentas.length }));
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  const remover = async (nome: string) => {
    try {
      await apagarMCP(nome);
      setServidores((l) => l.filter((x) => x.nome !== nome));
    } catch (e) {
      avisar((e as Error).message);
    }
  };

  return (
    <div>
      <CampoMarcar rotulo={t('config.ferramentas.ativas')} marcado={rascunho.ferramentas_ativas !== '0'}
        onMudar={(v) => mudar('ferramentas_ativas', v ? '1' : '0')} ajuda={t('config.ferramentas.ativas.ajuda')} />
      <CampoMarcar rotulo={t('config.busca')} marcado={rascunho.busca_web_ativa === '1'}
        onMudar={(v) => mudar('busca_web_ativa', v ? '1' : '0')} ajuda={t('config.busca.ajuda')} />
      <CampoSelect rotulo={t('config.busca.provedor')} valor={rascunho.busca_provedor || 'duckduckgo'}
        onMudar={(v) => mudar('busca_provedor', v)}
        opcoes={[{ valor: 'duckduckgo', rotulo: t('config.busca.ddg') }, { valor: 'searxng', rotulo: t('config.busca.searxng') }]} />
      {rascunho.busca_provedor === 'searxng' && (
        <CampoTexto rotulo={t('config.searxng')} valor={rascunho.searxng_url ?? ''} tipo="url"
          placeholder="http://localhost:8888" onMudar={(v) => mudar('searxng_url', v)} />
      )}
      <CampoTexto rotulo={t('config.whisper')} valor={rascunho.whisper_url ?? ''} tipo="url"
        placeholder="http://localhost:8082" onMudar={(v) => mudar('whisper_url', v)} ajuda={t('config.whisper.ajuda')} />

      <fieldset className="mb-6 rounded-lg border-2 border-borda-suave p-3">
        <legend className="px-1 font-bold">{t('config.skills')}</legend>
        <p className="mb-3 text-sm text-texto-suave">{t('config.skills.ajuda')}</p>
        {skills.map((s) => (
          <CampoMarcar key={s.nome} rotulo={s.nome} marcado={s.ativa} onMudar={(v) => alternarSkill(s, v)} ajuda={s.descricao} />
        ))}
      </fieldset>

      <fieldset className="rounded-lg border-2 border-borda-suave p-3">
        <legend className="px-1 font-bold">{t('config.mcp')}</legend>
        <p className="mb-3 text-sm text-texto-suave">{t('config.mcp.ajuda')}</p>
        {servidores.length === 0 ? (
          <p className="mb-3">{t('config.mcp.nenhum')}</p>
        ) : (
          <ul className="mb-4 space-y-2">
            {servidores.map((s) => (
              <li key={s.nome} className="flex flex-wrap items-center gap-2 rounded-lg border border-borda-suave p-2">
                <span className="flex-1 font-bold">
                  {s.nome} <span className="font-normal text-texto-suave">({s.tipo}{s.confiavel ? `, ${t('config.mcp.estado.confiavel')}` : ''}{s.ativo ? '' : `, ${t('config.mcp.estado.inativo')}`})</span>
                </span>
                <button type="button" className={botaoSecundario} onClick={() => testar(s.nome)}>{t('config.mcp.testar', { nome: s.nome })}</button>
                <button type="button" className={botaoSecundario} onClick={() => remover(s.nome)}>{t('config.mcp.remover', { nome: s.nome })}</button>
              </li>
            ))}
          </ul>
        )}
        <h3 className="mb-2 font-bold">{t('config.mcp.adicionar')}</h3>
        <CampoTexto rotulo={t('config.mcp.nome')} valor={novo.nome} onMudar={(v) => setNovo({ ...novo, nome: v })} placeholder="arquivos" />
        <CampoSelect rotulo={t('config.mcp.tipo')} valor={novo.tipo} onMudar={(v) => setNovo({ ...novo, tipo: v as ServidorMCP['tipo'] })}
          opcoes={[{ valor: 'stdio', rotulo: t('config.mcp.tipo.stdio') }, { valor: 'http', rotulo: t('config.mcp.tipo.http') }]} />
        {novo.tipo === 'stdio' ? (
          <>
            <CampoTexto rotulo={t('config.mcp.comando')} valor={novo.comando ?? ''} onMudar={(v) => setNovo({ ...novo, comando: v })} />
            <CampoTexto rotulo={t('config.mcp.args')} valor={args} onMudar={setArgs} />
          </>
        ) : (
          <CampoTexto rotulo={t('config.mcp.url')} valor={novo.url ?? ''} tipo="url" onMudar={(v) => setNovo({ ...novo, url: v })} />
        )}
        <CampoMarcar rotulo={t('config.mcp.confiavel')} marcado={novo.confiavel} onMudar={(v) => setNovo({ ...novo, confiavel: v })} />
        <button type="button" className={botaoPrimario} onClick={adicionar} disabled={!novo.nome.trim()}>
          {t('config.mcp.adicionar')}
        </button>
      </fieldset>
      <p role="status" aria-live="polite" className="mt-3 text-sm">{status}</p>
    </div>
  );
}

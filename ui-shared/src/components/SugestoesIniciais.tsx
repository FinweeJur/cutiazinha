import { useAppStore } from '../store/useAppStore';
import { useT } from '../i18n';

export function SugestoesIniciais({ onEscolher }: { onEscolher: (prompt: string) => void }) {
  const sugestoes = useAppStore((s) => s.sugestoes);
  const t = useT();
  return (
    <section className="mx-auto flex max-w-3xl flex-col items-center px-4 py-8 text-center" aria-labelledby="titulo-inicio">
      <div className="mb-3 text-6xl" aria-hidden="true">🦝</div>
      <h2 id="titulo-inicio" className="text-2xl font-bold">{t('inicio.titulo')}</h2>
      <p className="mt-1 text-texto-suave">{t('inicio.sub')}</p>
      {sugestoes.length > 0 && (
        <ul className="mt-6 grid w-full gap-3 sm:grid-cols-2">
          {sugestoes.map((s) => (
            <li key={s.id}>
              <button type="button" onClick={() => onEscolher(s.prompt)}
                className="alvo h-full w-full rounded-xl border-2 border-borda-suave bg-superficie p-4 text-left hover:border-primaria">
                <span className="mr-2 text-xl" aria-hidden="true">{s.icone}</span>
                <span className="font-bold">{s.titulo}</span>
                <span className="mt-1 block text-sm text-texto-suave">{s.descricao}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

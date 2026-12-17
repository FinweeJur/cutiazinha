import { useId, useRef, type KeyboardEvent, type ReactNode } from 'react';

export interface Aba {
  id: string;
  rotulo: string;
  conteudo: ReactNode;
}

/** Abas acessíveis (padrão WAI-ARIA): setas, Home e End trocam de aba. */
export function Abas({ abas, ativa, onTrocar }: { abas: Aba[]; ativa: string; onTrocar: (id: string) => void }) {
  const base = useId();
  const refs = useRef<Record<string, HTMLButtonElement | null>>({});

  const onTecla = (e: KeyboardEvent, i: number) => {
    let novo = -1;
    if (e.key === 'ArrowRight' || e.key === 'ArrowDown') novo = (i + 1) % abas.length;
    else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') novo = (i - 1 + abas.length) % abas.length;
    else if (e.key === 'Home') novo = 0;
    else if (e.key === 'End') novo = abas.length - 1;
    if (novo < 0) return;
    e.preventDefault();
    onTrocar(abas[novo].id);
    refs.current[abas[novo].id]?.focus();
  };

  return (
    <div>
      <div role="tablist" aria-orientation="horizontal" className="mb-4 flex flex-wrap gap-1 border-b-2 border-borda-suave">
        {abas.map((a, i) => (
          <button key={a.id} ref={(el) => { refs.current[a.id] = el; }} type="button" role="tab"
            id={`${base}-aba-${a.id}`} aria-selected={a.id === ativa} aria-controls={`${base}-painel-${a.id}`}
            tabIndex={a.id === ativa ? 0 : -1} onClick={() => onTrocar(a.id)} onKeyDown={(e) => onTecla(e, i)}
            className={`alvo -mb-[2px] rounded-t-lg border-b-4 px-3 ${a.id === ativa ? 'border-primaria font-bold' : 'border-transparent text-texto-suave hover:text-texto'}`}>
            {a.rotulo}
          </button>
        ))}
      </div>
      {abas.map((a) => (
        <div key={a.id} role="tabpanel" id={`${base}-painel-${a.id}`} aria-labelledby={`${base}-aba-${a.id}`}
          hidden={a.id !== ativa} tabIndex={0}>
          {a.id === ativa && a.conteudo}
        </div>
      ))}
    </div>
  );
}

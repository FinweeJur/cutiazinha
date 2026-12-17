import { useId, type ReactNode } from 'react';

const campo = 'mt-1 w-full rounded-lg border-2 border-borda bg-superficie px-3 py-2 text-texto';

export function CampoTexto({ rotulo, valor, onMudar, tipo = 'text', ajuda, placeholder, autoComplete = 'off' }: {
  rotulo: string; valor: string; onMudar: (v: string) => void; tipo?: string; ajuda?: string; placeholder?: string; autoComplete?: string;
}) {
  const id = useId();
  const idAjuda = useId();
  return (
    <div className="mb-4">
      <label htmlFor={id} className="font-bold">{rotulo}</label>
      <input id={id} type={tipo} value={valor} placeholder={placeholder} autoComplete={autoComplete} spellCheck={false}
        onChange={(e) => onMudar(e.target.value)} aria-describedby={ajuda ? idAjuda : undefined} className={campo} />
      {ajuda && <p id={idAjuda} className="mt-1 text-sm text-texto-suave">{ajuda}</p>}
    </div>
  );
}

export function CampoSelect({ rotulo, valor, onMudar, opcoes, ajuda }: {
  rotulo: string; valor: string; onMudar: (v: string) => void; opcoes: { valor: string; rotulo: string }[]; ajuda?: string;
}) {
  const id = useId();
  const idAjuda = useId();
  return (
    <div className="mb-4">
      <label htmlFor={id} className="font-bold">{rotulo}</label>
      <select id={id} value={valor} onChange={(e) => onMudar(e.target.value)} aria-describedby={ajuda ? idAjuda : undefined}
        className={`${campo} alvo`}>
        {opcoes.map((o) => <option key={o.valor} value={o.valor}>{o.rotulo}</option>)}
      </select>
      {ajuda && <p id={idAjuda} className="mt-1 text-sm text-texto-suave">{ajuda}</p>}
    </div>
  );
}

export function CampoMarcar({ rotulo, marcado, onMudar, ajuda }: {
  rotulo: string; marcado: boolean; onMudar: (v: boolean) => void; ajuda?: ReactNode;
}) {
  const id = useId();
  const idAjuda = useId();
  return (
    <div className="mb-4">
      <div className="flex items-center gap-3">
        <input id={id} type="checkbox" checked={marcado} onChange={(e) => onMudar(e.target.checked)}
          aria-describedby={ajuda ? idAjuda : undefined} className="h-6 w-6 shrink-0 accent-[var(--primaria)]" />
        <label htmlFor={id} className="alvo flex items-center font-bold">{rotulo}</label>
      </div>
      {ajuda && <p id={idAjuda} className="ml-9 text-sm text-texto-suave">{ajuda}</p>}
    </div>
  );
}

export const botaoPrimario = 'alvo rounded-lg bg-primaria px-4 font-bold text-primaria-texto hover:bg-primaria-forte disabled:opacity-50';
export const botaoSecundario = 'alvo rounded-lg border-2 border-borda px-4 hover:bg-superficie-2 disabled:opacity-50';

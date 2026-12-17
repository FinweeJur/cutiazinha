import { useId, useRef, type ReactNode } from 'react';
import { useFocusTrap } from '../a11y/useFocusTrap';
import { useT } from '../i18n';

interface Props {
  aberto: boolean;
  titulo: string;
  onFechar: () => void;
  children: ReactNode;
  rodape?: ReactNode;
  largura?: string;
  /** alertdialog para decisões que exigem resposta (ex.: aprovação). */
  papel?: 'dialog' | 'alertdialog';
  descricaoId?: string;
}

/** Diálogo acessível: role=dialog, aria-modal, foco preso, Esc fecha, foco volta. */
export function Modal({ aberto, titulo, onFechar, children, rodape, largura = 'max-w-2xl', papel = 'dialog', descricaoId }: Props) {
  const ref = useRef<HTMLDivElement>(null);
  const idTitulo = useId();
  const t = useT();
  useFocusTrap(ref, aberto, onFechar);
  if (!aberto) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-2 sm:p-4">
      <div className="absolute inset-0 bg-black/60" aria-hidden="true" onClick={onFechar} />
      <div
        ref={ref}
        role={papel}
        aria-modal="true"
        aria-labelledby={idTitulo}
        aria-describedby={descricaoId}
        tabIndex={-1}
        className={`relative flex max-h-[92vh] w-full ${largura} flex-col rounded-xl border-2 border-borda bg-superficie text-texto shadow-2xl`}
      >
        <div className="flex items-center justify-between gap-2 border-b border-borda-suave px-4 py-2">
          <h2 id={idTitulo} className="text-lg font-bold">{titulo}</h2>
          <button type="button" onClick={onFechar} className="alvo rounded-lg text-2xl hover:bg-superficie-2" aria-label={t('fechar')}>
            <span aria-hidden="true">×</span>
          </button>
        </div>
        <div className="flex-1 overflow-y-auto px-4 py-3">{children}</div>
        {rodape && <div className="flex flex-wrap justify-end gap-2 border-t border-borda-suave px-4 py-3">{rodape}</div>}
      </div>
    </div>
  );
}

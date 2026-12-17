import { useAppStore } from '../store/useAppStore';

/**
 * Região viva para leitores de tela. Anuncia início, fim e erros da resposta
 * uma única vez (nunca token a token, que seria cansativo de ouvir).
 */
export function Anunciador() {
  const anuncio = useAppStore((s) => s.anuncio);
  return (
    <div className="sr-only" role="status" aria-live="polite" aria-atomic="true" data-testid="anunciador">
      {anuncio}
    </div>
  );
}

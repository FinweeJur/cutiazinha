import { useAppStore } from '../store/useAppStore';
import { useT } from '../i18n';

/** Mostra quantos tokens a conversa já usou (equivalente ao /context). */
export function IndicadorContexto() {
  const uso = useAppStore((s) => s.uso);
  const t = useT();
  const idioma = useAppStore((s) => s.idioma);
  if (uso.entrada === 0 && uso.saida === 0) return null;
  const fmt = (n: number) => n.toLocaleString(idioma);
  return (
    <p className="text-sm text-texto-suave" title={t('uso.titulo')}>
      <span className="sr-only">{t('uso.titulo')}: </span>
      {t('uso.tokens', { entrada: fmt(uso.entrada), saida: fmt(uso.saida) })}
    </p>
  );
}

import { useEffect } from 'react';
import { useAppStore } from '../store/useAppStore';

/** Aplica as preferências de acessibilidade no elemento <html>. */
export function useA11y() {
  const prefs = useAppStore((s) => s.prefs);
  const idioma = useAppStore((s) => s.idioma);

  useEffect(() => {
    const html = document.documentElement;
    html.dataset.tema = prefs.tema;
    html.style.setProperty('--escala-fonte', String(prefs.fonte / 100));
    const entrelinha = { normal: '1.5', amplo: '1.8', muito: '2.1' }[prefs.espacamento];
    html.style.setProperty('--entrelinha', entrelinha);
    html.classList.toggle('fonte-legivel', prefs.fonteLegivel);
    html.classList.toggle('sem-movimento', prefs.reduzirMovimento);
  }, [prefs]);

  useEffect(() => {
    document.documentElement.lang = idioma === 'es' ? 'es' : 'pt-BR';
  }, [idioma]);
}

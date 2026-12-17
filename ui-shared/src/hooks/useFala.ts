import { useCallback, useEffect, useState } from 'react';
import { useAppStore } from '../store/useAppStore';

/** Texto sem marcação Markdown, para leitura em voz alta. */
export function textoParaFala(md: string): string {
  return md
    .replace(/```[\s\S]*?```/g, ' (bloco de código) ')
    .replace(/`([^`]*)`/g, '$1')
    .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
    .replace(/[*_#>]+/g, '')
    .replace(/\s+/g, ' ')
    .trim();
}

/** Leitura em voz alta com a síntese de voz do próprio sistema (sem nuvem). */
export function useFala() {
  const velocidade = useAppStore((s) => s.prefs.ttsVelocidade);
  const idioma = useAppStore((s) => s.idioma);
  const [falandoId, setFalandoId] = useState<string | null>(null);
  const disponivel = typeof window !== 'undefined' && 'speechSynthesis' in window;

  const parar = useCallback(() => {
    if (disponivel) window.speechSynthesis.cancel();
    setFalandoId(null);
  }, [disponivel]);

  const falar = useCallback(
    (id: string, texto: string) => {
      if (!disponivel) return;
      window.speechSynthesis.cancel();
      const u = new SpeechSynthesisUtterance(textoParaFala(texto));
      u.lang = idioma === 'es' ? 'es-ES' : 'pt-BR';
      u.rate = velocidade;
      u.onend = () => setFalandoId((atual) => (atual === id ? null : atual));
      u.onerror = u.onend;
      setFalandoId(id);
      window.speechSynthesis.speak(u);
    },
    [disponivel, idioma, velocidade],
  );

  useEffect(() => () => {
    if (disponivel) window.speechSynthesis.cancel();
  }, [disponivel]);

  return { disponivel, falandoId, falar, parar };
}

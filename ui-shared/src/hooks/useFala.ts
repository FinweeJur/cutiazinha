import { useCallback, useEffect, useState } from 'react';
import { useAppStore } from '../store/useAppStore';
import { traduz } from '../i18n';

/** Texto sem marcação Markdown, para leitura em voz alta. */
export function textoParaFala(md: string, bloco = 'bloco de código'): string {
  return md
    .replace(/```[\s\S]*?```/g, ` (${bloco}) `)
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
      const u = new SpeechSynthesisUtterance(textoParaFala(texto, traduz(idioma, 'md.bloco').toLowerCase()));
      u.lang = idioma === 'es' ? 'es-ES' : 'pt-BR';
      // Prefere vozes instaladas no sistema (localService): vozes "online"
      // mandariam o texto para um serviço externo.
      const prefixo = idioma === 'es' ? 'es' : 'pt';
      const vozes = window.speechSynthesis.getVoices().filter((v) => v.lang.toLowerCase().startsWith(prefixo));
      const local = vozes.find((v) => v.localService && v.lang === u.lang) ?? vozes.find((v) => v.localService);
      if (local) u.voice = local;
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

import { useState, useRef, useCallback } from 'react';

export function useAudio() {
  const [gravando, setGravando] = useState(false);
  const mediaRecorderRef = useRef<MediaRecorder | null>(null);
  const chunksRef = useRef<Blob[]>([]);

  const iniciarGravacao = useCallback(async () => {
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const recorder = new MediaRecorder(stream);
      chunksRef.current = [];

      recorder.ondataavailable = (e) => {
        if (e.data.size > 0) chunksRef.current.push(e.data);
      };

      recorder.onstop = () => {
        const _blob = new Blob(chunksRef.current, { type: 'audio/webm' });
        // Aqui a UI pode enviar o _blob como File para o backend.
        void _blob;
        stream.getTracks().forEach((t) => t.stop());
      };

      recorder.start();
      mediaRecorderRef.current = recorder;
      setGravando(true);
    } catch {
      setGravando(false);
    }
  }, []);

  const pararGravacao = useCallback(() => {
    mediaRecorderRef.current?.stop();
    setGravando(false);
  }, []);

  const falar = useCallback((texto: string) => {
    if ('speechSynthesis' in window) {
      const utterance = new SpeechSynthesisUtterance(texto);
      utterance.lang = 'pt-BR';
      window.speechSynthesis.speak(utterance);
    }
  }, []);

  return { gravando, iniciarGravacao, pararGravacao, falar };
}

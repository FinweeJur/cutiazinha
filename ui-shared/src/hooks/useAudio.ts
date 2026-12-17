import { useCallback, useRef, useState } from 'react';
import { transcreverAudio } from '../api/api';
import { useAppStore } from '../store/useAppStore';
import { traduz } from '../i18n';

export type EstadoAudio = 'parado' | 'gravando' | 'transcrevendo';

/**
 * Grava a voz no navegador e envia ao core para transcrever
 * com o whisper.cpp local (nenhum áudio vai para a nuvem).
 */
export function useAudio(onTexto: (texto: string) => void, onErro: (msg: string) => void) {
  const [estado, setEstado] = useState<EstadoAudio>('parado');
  const gravador = useRef<MediaRecorder | null>(null);
  const pedacos = useRef<Blob[]>([]);

  const iniciar = useCallback(async () => {
    if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === 'undefined') {
      onErro(traduz(useAppStore.getState().idioma, 'erro.audio.navegador'));
      return;
    }
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const rec = new MediaRecorder(stream);
      pedacos.current = [];
      rec.ondataavailable = (e) => {
        if (e.data.size > 0) pedacos.current.push(e.data);
      };
      rec.onstop = async () => {
        stream.getTracks().forEach((t) => t.stop());
        const audio = new Blob(pedacos.current, { type: rec.mimeType || 'audio/webm' });
        setEstado('transcrevendo');
        try {
          const texto = await transcreverAudio(audio);
          if (texto.trim()) onTexto(texto.trim());
        } catch (e) {
          onErro((e as Error).message);
        } finally {
          setEstado('parado');
        }
      };
      gravador.current = rec;
      rec.start();
      setEstado('gravando');
    } catch {
      onErro(traduz(useAppStore.getState().idioma, 'erro.microfone'));
      setEstado('parado');
    }
  }, [onTexto, onErro]);

  const parar = useCallback(() => {
    if (gravador.current && gravador.current.state !== 'inactive') gravador.current.stop();
  }, []);

  return { estado, iniciar, parar };
}

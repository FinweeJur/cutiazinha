import { describe, expect, it } from 'vitest';
import { configDePrefs, prefsDeConfig, prefsPadrao, useAppStore } from '../store/useAppStore';

describe('preferências de acessibilidade', () => {
  it('ida e volta pela config', () => {
    const p = { ...prefsPadrao, tema: 'alto-contraste' as const, fonte: 150, fonteLegivel: true, lerAuto: true };
    expect(prefsDeConfig(configDePrefs(p))).toEqual(p);
  });

  it('valores inválidos voltam ao padrão ou ao limite', () => {
    const p = prefsDeConfig({ a11y_tema: 'roxo', a11y_fonte: '999', a11y_tts_velocidade: 'x', a11y_espacamento: '<b>' });
    expect(p.tema).toBe('sistema');
    expect(p.fonte).toBe(200);
    expect(p.ttsVelocidade).toBe(1);
    expect(p.espacamento).toBe('normal');
  });
});

describe('store', () => {
  it('anunciar repete o mesmo texto (para o leitor de tela falar de novo)', () => {
    const s = useAppStore.getState();
    s.anunciar('oi');
    const a = useAppStore.getState().anuncio;
    s.anunciar('oi');
    const b = useAppStore.getState().anuncio;
    expect(a).not.toBe(b);
    expect(a.replace('\u200b', '')).toBe('oi');
  });

  it('atualizaUltima e novaConversa', () => {
    const s = useAppStore.getState();
    s.addMensagem({ id: '1', papel: 'assistant', conteudo: '', timestamp: 0 });
    s.atualizaUltima((m) => ({ ...m, conteudo: 'olá' }));
    expect(useAppStore.getState().mensagens.at(-1)?.conteudo).toBe('olá');
    s.novaConversa();
    expect(useAppStore.getState().mensagens).toEqual([]);
    expect(useAppStore.getState().conversaAtual).toBeNull();
  });
});

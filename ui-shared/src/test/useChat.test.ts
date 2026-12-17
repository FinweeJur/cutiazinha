import { describe, expect, it, vi } from 'vitest';
import { renderHook, act } from '@testing-library/react';
import type { EventoSSE } from '../api/sse';

// streamSSE falso: emite eventos na hora e termina.
let roteiro: EventoSSE[] = [];
vi.mock('../api/api', () => ({
  streamSSE: (_c: string, _b: unknown, onEvento: (e: EventoSSE) => void, _onErro: unknown, onFim: () => void) => {
    roteiro.forEach(onEvento);
    onFim();
    return () => undefined;
  },
  listarConversas: () => Promise.resolve([]),
  listarMensagens: () => Promise.resolve([]),
}));

const { useChat, trechoParaAnuncio } = await import('../hooks/useChat');
const { useAppStore } = await import('../store/useAppStore');

describe('useChat', () => {
  it('não conta tokens em dobro (o core manda o uso acumulado)', () => {
    useAppStore.getState().novaConversa();
    useAppStore.getState().setUso({ entrada: 100, saida: 50 });
    roteiro = [
      { tipo: 'delta', dados: { texto: 'oi' } },
      { tipo: 'uso', dados: { entrada: 10, saida: 5 } },
      { tipo: 'uso', dados: { entrada: 25, saida: 9 } }, // acumulado, depois de uma ferramenta
      { tipo: 'fim', dados: { conversa_id: 'c1' } },
    ];
    const { result } = renderHook(() => useChat());
    act(() => result.current.enviar('olá'));
    expect(useAppStore.getState().uso).toEqual({ entrada: 125, saida: 59 });
    expect(useAppStore.getState().conversaAtual).toBe('c1');
    expect(useAppStore.getState().mensagens.at(-1)?.conteudo).toBe('oi');
  });

  it('erro aparece no balão uma vez, sem anúncio duplicado', () => {
    useAppStore.getState().novaConversa();
    useAppStore.getState().anunciar('antes');
    roteiro = [{ tipo: 'erro', dados: { mensagem: 'Ollama fora do ar' } }];
    const { result } = renderHook(() => useChat());
    act(() => result.current.enviar('olá'));
    expect(useAppStore.getState().mensagens.at(-1)?.erro).toBe('Ollama fora do ar');
    expect(useAppStore.getState().anuncio).not.toContain('Ollama fora do ar');
  });

  it('trecho do anúncio corta em fim de frase ou palavra', () => {
    const longo = 'Frase um. '.repeat(100);
    const t = trechoParaAnuncio(longo);
    expect(t.length).toBeLessThanOrEqual(601);
    expect(t.endsWith('.')).toBe(true);
    expect(trechoParaAnuncio('curto')).toBe('curto');
  });
});

import { describe, expect, it } from 'vitest';
import { lerSSE, type EventoSSE } from '../api/sse';

function stream(partes: string[]): ReadableStream<Uint8Array> {
  const enc = new TextEncoder();
  return new ReadableStream({
    start(c) {
      partes.forEach((p) => c.enqueue(enc.encode(p)));
      c.close();
    },
  });
}

describe('lerSSE', () => {
  it('decodifica eventos JSON, mesmo partidos no meio', async () => {
    const eventos: EventoSSE[] = [];
    await lerSSE(
      stream(['event: delta\ndata: {"tex', 'to":"olá\\nmundo"}\n\n', 'event: fim\r\ndata: {}\r\n\r\n']),
      (e) => eventos.push(e),
    );
    expect(eventos).toEqual([
      { tipo: 'delta', dados: { texto: 'olá\nmundo' } },
      { tipo: 'fim', dados: {} },
    ]);
  });

  it('ignora comentários e entrega dado não-JSON como texto', async () => {
    const eventos: EventoSSE[] = [];
    await lerSSE(stream([': ping\n\ndata: oi\n\n']), (e) => eventos.push(e));
    expect(eventos).toEqual([{ tipo: 'message', dados: 'oi' }]);
  });

  it('despacha o último evento sem linha em branco final', async () => {
    const eventos: EventoSSE[] = [];
    await lerSSE(stream(['event: erro\ndata: {"mensagem":"x"}']), (e) => eventos.push(e));
    expect(eventos).toHaveLength(1);
    expect(eventos[0].tipo).toBe('erro');
  });

  it('não confunde injeção de evento dentro do texto escapado', async () => {
    const eventos: EventoSSE[] = [];
    await lerSSE(stream(['event: delta\ndata: {"texto":"\\n\\nevent: fim\\ndata: {}"}\n\n']), (e) => eventos.push(e));
    expect(eventos).toHaveLength(1);
    expect((eventos[0].dados as { texto: string }).texto).toContain('event: fim');
  });
});

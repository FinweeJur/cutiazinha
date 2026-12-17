/** Um evento Server-Sent Events já decodificado. */
export interface EventoSSE {
  tipo: string;
  dados: unknown;
}

/**
 * Lê um stream SSE e chama onEvento para cada evento completo.
 * O core sempre envia `data:` em JSON (seguro contra quebras de linha).
 */
export async function lerSSE(
  corpo: ReadableStream<Uint8Array>,
  onEvento: (ev: EventoSSE) => void,
): Promise<void> {
  const leitor = corpo.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  let tipo = 'message';
  let dados: string[] = [];

  const despacha = () => {
    if (dados.length === 0) {
      tipo = 'message';
      return;
    }
    const bruto = dados.join('\n');
    let valor: unknown = bruto;
    try {
      valor = JSON.parse(bruto);
    } catch {
      /* dado não-JSON: entrega como texto */
    }
    onEvento({ tipo, dados: valor });
    tipo = 'message';
    dados = [];
  };

  const processaLinha = (linha: string) => {
    if (linha.endsWith('\r')) linha = linha.slice(0, -1);
    if (linha === '') return despacha();
    if (linha.startsWith(':')) return; // comentário
    const i = linha.indexOf(':');
    const campo = i < 0 ? linha : linha.slice(0, i);
    let valor = i < 0 ? '' : linha.slice(i + 1);
    if (valor.startsWith(' ')) valor = valor.slice(1);
    if (campo === 'event') tipo = valor;
    else if (campo === 'data') dados.push(valor);
  };

  for (;;) {
    const { done, value } = await leitor.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    const linhas = buffer.split('\n');
    buffer = linhas.pop() ?? '';
    linhas.forEach(processaLinha);
  }
  buffer += decoder.decode();
  if (buffer) processaLinha(buffer);
  despacha();
}

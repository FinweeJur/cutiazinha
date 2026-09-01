import type { Config, Sugestao, ProviderInfo } from '../types';

async function apiBase(): Promise<string> {
  return window.__CUTIAZINHA_API_BASE__ || '';
}

async function fetchJSON<T>(url: string, options?: RequestInit): Promise<T> {
  const base = await apiBase();
  const resp = await fetch(`${base}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!resp.ok) {
    const err = await resp.json().catch(() => ({ erro: 'Erro desconhecido' }));
    throw new Error(err.erro || `HTTP ${resp.status}`);
  }
  return resp.json();
}

export async function fetchConfig(): Promise<Config> {
  return fetchJSON<Config>('/api/config');
}

export async function saveConfig(config: Config): Promise<void> {
  await fetchJSON('/api/config', {
    method: 'POST',
    body: JSON.stringify(config),
  });
}

export async function fetchSugestoes(idioma: string): Promise<Sugestao[]> {
  return fetchJSON<Sugestao[]>(`/api/sugestoes?idioma=${encodeURIComponent(idioma)}`);
}

export async function fetchProviders(): Promise<ProviderInfo[]> {
  return fetchJSON<ProviderInfo[]>('/api/providers');
}

export async function uploadArquivo(file: File): Promise<{ nome: string; tipo: string; preview: string }> {
  const base = await apiBase();
  const formData = new FormData();
  formData.append('arquivo', file);
  const resp = await fetch(`${base}/api/upload`, {
    method: 'POST',
    body: formData,
  });
  if (!resp.ok) {
    const err = await resp.json().catch(() => ({ erro: 'Erro no upload' }));
    throw new Error(err.erro || `HTTP ${resp.status}`);
  }
  return resp.json();
}

export function streamChat(
  mensagens: { role: string; content: string }[],
  modelo: string,
  onDelta: (delta: string) => void,
  onDone: () => void,
  onError: (err: string) => void
): () => void {
  const abort = new AbortController();

  const base = await apiBase();
  fetch(`${base}/api/chat/stream`, {
    method: 'POST',
    signal: abort.signal,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ modelo, mensagens }),
  }).then(async (resp) => {
    if (!resp.ok) {
      const err = await resp.json().catch(() => ({ erro: 'Erro no chat' }));
      onError(err.erro || `HTTP ${resp.status}`);
      return;
    }
    const reader = resp.body?.getReader();
    if (!reader) {
      onError('stream não disponível');
      return;
    }

    const decoder = new TextDecoder();
    let buffer = '';

    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop() || '';

      for (const line of lines) {
        if (line.startsWith('data: ')) {
          const data = line.slice(6);
          if (data === '[DONE]') {
            onDone();
            return;
          }
          onDelta(data);
        } else if (line.startsWith('event: erro')) {
          // próxima linha terá data: erro
        } else if (line.startsWith('data:')) {
          const data = line.slice(5).trim();
          if (data && data !== '[DONE]') {
            onError(data);
            return;
          }
        }
      }
    }
    onDone();
  }).catch((err) => {
    if (err.name !== 'AbortError') {
      onError(err.message);
    }
  });

  return () => abort.abort();
}

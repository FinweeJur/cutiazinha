import type {
  Config, Conversa, EstadoLocal, MensagemSalva, Placar, Preset, ProviderInfo, ServidorMCP, Skill, Sugestao,
} from '../types';
import { lerSSE, type EventoSSE } from './sse';
import { pegaToken } from './wails';

export class ErroAPI extends Error {
  status: number;
  constructor(mensagem: string, status: number) {
    super(mensagem);
    this.status = status;
  }
}

function base(): string {
  return window.__CUTIAZINHA_API_BASE__ || '';
}

function cabecalhos(extra?: HeadersInit): Headers {
  const h = new Headers(extra);
  const token = pegaToken();
  if (token) h.set('Authorization', `Bearer ${token}`);
  return h;
}

async function erroDaResposta(resp: Response): Promise<ErroAPI> {
  const corpo = await resp.json().catch(() => ({ erro: `HTTP ${resp.status}` }));
  return new ErroAPI(corpo.erro || `HTTP ${resp.status}`, resp.status);
}

async function fetchJSON<T>(url: string, options: RequestInit = {}): Promise<T> {
  const headers = cabecalhos(options.headers);
  if (options.body && !(options.body instanceof FormData)) headers.set('Content-Type', 'application/json');
  const resp = await fetch(`${base()}${url}`, { ...options, headers });
  if (!resp.ok) throw await erroDaResposta(resp);
  return resp.json() as Promise<T>;
}

const json = (corpo: unknown): RequestInit => ({ method: 'POST', body: JSON.stringify(corpo) });

// --- config ---
export const fetchConfig = () => fetchJSON<Config>('/api/config');
export const saveConfig = (c: Config) => fetchJSON('/api/config', json(c));
export const fetchSugestoes = (idioma: string) =>
  fetchJSON<Sugestao[]>(`/api/sugestoes?idioma=${encodeURIComponent(idioma)}`);
export const fetchProviders = () => fetchJSON<ProviderInfo[]>('/api/providers');
export const estadoLocal = () => fetchJSON<EstadoLocal>('/api/local/estado');

// --- conversas ---
export const listarConversas = () => fetchJSON<Conversa[]>('/api/conversas');
export const pegarConversa = (id: string) =>
  fetchJSON<Conversa & { tokensEntrada: number; tokensSaida: number; mensagens: number }>(`/api/conversas/${encodeURIComponent(id)}`);
export const listarMensagens = (id: string) =>
  fetchJSON<MensagemSalva[]>(`/api/conversas/${encodeURIComponent(id)}/mensagens`);
export const renomearConversa = (id: string, titulo: string) =>
  fetchJSON(`/api/conversas/${encodeURIComponent(id)}`, { method: 'PATCH', body: JSON.stringify({ titulo }) });
export const apagarConversa = (id: string) =>
  fetchJSON(`/api/conversas/${encodeURIComponent(id)}`, { method: 'DELETE' });
export const exportarConversas = (senha: string) => fetchJSON<unknown>('/api/exportar', json({ senha }));
export const importarConversas = (dados: unknown, senha: string) =>
  fetchJSON<{ importadas: number; ignoradas: number }>('/api/importar', json({ ...(dados as object), senha }));

// --- presets, skills, MCP ---
export const listarPresets = () => fetchJSON<Preset[]>('/api/presets');
export const listarSkills = () => fetchJSON<Skill[]>('/api/skills');
export const ativarSkill = (nome: string, ativa: boolean) =>
  fetchJSON(`/api/skills/${encodeURIComponent(nome)}`, { method: 'PATCH', body: JSON.stringify({ ativa }) });
export const listarMCP = () => fetchJSON<ServidorMCP[]>('/api/mcp');
export const salvarMCP = (s: ServidorMCP) => fetchJSON<ServidorMCP>('/api/mcp', json(s));
export const apagarMCP = (nome: string) => fetchJSON(`/api/mcp/${encodeURIComponent(nome)}`, { method: 'DELETE' });
export const testarMCP = (nome: string) => fetchJSON<{ ferramentas: string[] }>('/api/mcp/testar', json({ nome }));

// --- aprovação de ferramentas ---
export const responderAprovacao = (id: string, aprovado: boolean) =>
  fetchJSON(`/api/aprovacao/${encodeURIComponent(id)}`, json({ aprovado }));

// --- comparar ---
export const votar = (id: string, rotulo: string) =>
  fetchJSON<{ vencedor: string; revelacao: Record<string, string> }>(`/api/comparar/${encodeURIComponent(id)}/voto`, json({ rotulo }));
export const placar = () => fetchJSON<Placar[]>('/api/comparar/placar');

// --- arquivos ---
export async function uploadArquivo(file: File): Promise<{ nome: string; tipo: string; preview: string; texto?: string }> {
  const form = new FormData();
  form.append('arquivo', file);
  return fetchJSON('/api/upload', { method: 'POST', body: form });
}

export async function transcreverAudio(audio: Blob): Promise<string> {
  const form = new FormData();
  form.append('audio', audio, 'voz.webm');
  const r = await fetchJSON<{ texto: string }>('/api/transcrever', { method: 'POST', body: form });
  return r.texto;
}

/**
 * Abre um stream SSE (POST). Devolve uma função para cancelar.
 * onFim é chamado sempre ao terminar (com erro ou não).
 */
export function streamSSE(
  caminho: string,
  corpo: unknown,
  onEvento: (ev: EventoSSE) => void,
  onErro: (mensagem: string, status?: number) => void,
  onFim: () => void,
): () => void {
  const abort = new AbortController();
  (async () => {
    try {
      const resp = await fetch(`${base()}${caminho}`, {
        method: 'POST',
        signal: abort.signal,
        headers: cabecalhos({ 'Content-Type': 'application/json', Accept: 'text/event-stream' }),
        body: JSON.stringify(corpo),
      });
      if (!resp.ok) {
        const e = await erroDaResposta(resp);
        onErro(e.message, e.status);
        return;
      }
      if (!resp.body) {
        onErro('stream indisponível');
        return;
      }
      await lerSSE(resp.body, onEvento);
    } catch (err) {
      if ((err as Error).name !== 'AbortError') onErro((err as Error).message);
    } finally {
      onFim();
    }
  })();
  return () => abort.abort();
}

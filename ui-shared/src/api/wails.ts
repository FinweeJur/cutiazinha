declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          CoreURL: () => Promise<string>;
          CoreToken: () => Promise<string>;
        };
      };
    };
    __CUTIAZINHA_API_BASE__?: string;
  }
}

const CHAVE_TOKEN = 'cutiazinha.token';
let tokenAtual = '';

export function estaNoWails(): boolean {
  return typeof window.go !== 'undefined' && !!window.go?.main?.App?.CoreURL;
}

export function pegaToken(): string {
  return tokenAtual;
}

/**
 * Descobre a URL do core e o token de sessão:
 *  - no app desktop, pelo binding do Wails (nunca passa pela rede);
 *  - no navegador, pelo fragmento #token=... (o fragmento não é enviado ao
 *    servidor nem fica em logs). Guardamos no sessionStorage e limpamos a URL.
 */
export async function resolverApiBase(): Promise<string> {
  if (estaNoWails()) {
    const app = window.go!.main!.App!;
    window.__CUTIAZINHA_API_BASE__ = await app.CoreURL();
    tokenAtual = await app.CoreToken();
    return window.__CUTIAZINHA_API_BASE__;
  }
  const hash = new URLSearchParams(window.location.hash.replace(/^#/, ''));
  const doHash = hash.get('token');
  if (doHash) {
    tokenAtual = doHash;
    try {
      sessionStorage.setItem(CHAVE_TOKEN, doHash);
    } catch {
      /* armazenamento bloqueado: segue só em memória */
    }
    history.replaceState(null, '', window.location.pathname + window.location.search);
  } else {
    try {
      tokenAtual = sessionStorage.getItem(CHAVE_TOKEN) ?? '';
    } catch {
      tokenAtual = '';
    }
  }
  return window.__CUTIAZINHA_API_BASE__ || '';
}

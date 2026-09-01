declare global {
  interface Window {
    runtime?: {
      EventsOn: (event: string, callback: (...args: any[]) => void) => void;
      EventsOff: (event: string) => void;
    };
    go?: {
      main?: {
        App?: {
          CoreURL: () => Promise<string>;
        };
      };
    };
    __CUTIAZINHA_API_BASE__?: string;
  }
}

export function estaNoWails(): boolean {
  return typeof window.go !== 'undefined' && !!window.go?.main?.App?.CoreURL;
}

export async function resolverApiBase(): Promise<string> {
  if (window.__CUTIAZINHA_API_BASE__) {
    return window.__CUTIAZINHA_API_BASE__;
  }
  if (estaNoWails()) {
    const url = await window.go!.main!.App!.CoreURL();
    window.__CUTIAZINHA_API_BASE__ = url;
    return url;
  }
  return '';
}

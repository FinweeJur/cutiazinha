import { create } from 'zustand';
import type {
  Config, Conversa, Mensagem, PedidoAprovacao, Preset, StatusFerramenta, Sugestao, Uso,
} from '../types';

export type Tema = 'sistema' | 'claro' | 'escuro' | 'alto-contraste';

/** Preferências de acessibilidade (salvas no core como a11y_*). */
export interface PrefsA11y {
  tema: Tema;
  fonte: number; // porcentagem: 100 a 200
  fonteLegivel: boolean;
  espacamento: 'normal' | 'amplo' | 'muito';
  reduzirMovimento: boolean;
  ttsVelocidade: number; // 0.5 a 2
  lerAuto: boolean;
  atalhosSimples: boolean; // atalho de uma tecla ("?"), WCAG 2.1.4
}

export const prefsPadrao: PrefsA11y = {
  tema: 'sistema',
  fonte: 100,
  fonteLegivel: false,
  espacamento: 'normal',
  reduzirMovimento: false,
  ttsVelocidade: 1,
  lerAuto: false,
  atalhosSimples: true,
};

/** Converte config a11y_* do core em preferências. */
export function prefsDeConfig(c: Config): PrefsA11y {
  const num = (v: string | undefined, padrao: number, min: number, max: number) => {
    const n = Number(v);
    return Number.isFinite(n) && v !== undefined && v !== '' ? Math.min(max, Math.max(min, n)) : padrao;
  };
  const temas: Tema[] = ['sistema', 'claro', 'escuro', 'alto-contraste'];
  const espac = ['normal', 'amplo', 'muito'] as const;
  return {
    tema: temas.includes(c.a11y_tema as Tema) ? (c.a11y_tema as Tema) : prefsPadrao.tema,
    fonte: num(c.a11y_fonte, prefsPadrao.fonte, 100, 200),
    fonteLegivel: c.a11y_fonte_legivel === '1',
    espacamento: (espac as readonly string[]).includes(c.a11y_espacamento) ? (c.a11y_espacamento as PrefsA11y['espacamento']) : 'normal',
    reduzirMovimento: c.a11y_reduzir_movimento === '1',
    ttsVelocidade: num(c.a11y_tts_velocidade, 1, 0.5, 2),
    lerAuto: c.a11y_ler_auto === '1',
    atalhosSimples: c.a11y_atalhos_simples !== '0',
  };
}

export function configDePrefs(p: PrefsA11y): Config {
  return {
    a11y_tema: p.tema,
    a11y_fonte: String(p.fonte),
    a11y_fonte_legivel: p.fonteLegivel ? '1' : '0',
    a11y_espacamento: p.espacamento,
    a11y_reduzir_movimento: p.reduzirMovimento ? '1' : '0',
    a11y_tts_velocidade: String(p.ttsVelocidade),
    a11y_ler_auto: p.lerAuto ? '1' : '0',
    a11y_atalhos_simples: p.atalhosSimples ? '1' : '0',
  };
}

interface AppState {
  sidebarAberto: boolean;
  setSidebarAberto: (v: boolean) => void;

  conversas: Conversa[];
  setConversas: (c: Conversa[]) => void;
  conversaAtual: string | null;
  setConversaAtual: (id: string | null) => void;

  mensagens: Mensagem[];
  setMensagens: (m: Mensagem[]) => void;
  addMensagem: (m: Mensagem) => void;
  atualizaUltima: (f: (m: Mensagem) => Mensagem) => void;
  novaConversa: () => void;

  sugestoes: Sugestao[];
  setSugestoes: (s: Sugestao[]) => void;
  presets: Preset[];
  setPresets: (p: Preset[]) => void;
  presetAtual: string;
  setPresetAtual: (id: string) => void;

  config: Config;
  setConfig: (c: Config) => void;
  idioma: string;
  setIdioma: (i: string) => void;
  prefs: PrefsA11y;
  setPrefs: (p: Partial<PrefsA11y>) => void;

  estaEnviando: boolean;
  setEstaEnviando: (v: boolean) => void;
  uso: Uso;
  setUso: (u: Uso) => void;
  ferramentas: StatusFerramenta[];
  setFerramenta: (s: StatusFerramenta | null) => void;
  aprovacao: PedidoAprovacao | null;
  setAprovacao: (p: PedidoAprovacao | null) => void;
  aviso: string;
  setAviso: (a: string) => void;

  /** Texto para a região aria-live (leitores de tela). */
  anuncio: string;
  anunciar: (texto: string) => void;
  erroConexao: string;
  setErroConexao: (e: string) => void;
}

export const useAppStore = create<AppState>((set) => ({
  sidebarAberto: typeof window === 'undefined' || window.innerWidth >= 768,
  setSidebarAberto: (v) => set({ sidebarAberto: v }),

  conversas: [],
  setConversas: (conversas) => set({ conversas }),
  conversaAtual: null,
  setConversaAtual: (id) => set({ conversaAtual: id }),

  mensagens: [],
  setMensagens: (mensagens) => set({ mensagens }),
  addMensagem: (m) => set((s) => ({ mensagens: [...s.mensagens, m] })),
  atualizaUltima: (f) =>
    set((s) => {
      if (s.mensagens.length === 0) return s;
      const msgs = s.mensagens.slice();
      msgs[msgs.length - 1] = f({ ...msgs[msgs.length - 1] });
      return { mensagens: msgs };
    }),
  novaConversa: () => set({ mensagens: [], conversaAtual: null, uso: { entrada: 0, saida: 0 }, ferramentas: [], aviso: '' }),

  sugestoes: [],
  setSugestoes: (sugestoes) => set({ sugestoes }),
  presets: [],
  setPresets: (presets) => set({ presets }),
  presetAtual: '',
  setPresetAtual: (presetAtual) => set({ presetAtual }),

  config: {},
  setConfig: (config) => set({ config, prefs: prefsDeConfig(config) }),
  idioma: 'pt-BR',
  setIdioma: (idioma) => set({ idioma }),
  prefs: prefsPadrao,
  setPrefs: (p) => set((s) => ({ prefs: { ...s.prefs, ...p } })),

  estaEnviando: false,
  setEstaEnviando: (estaEnviando) => set({ estaEnviando }),
  uso: { entrada: 0, saida: 0 },
  setUso: (uso) => set({ uso }),
  ferramentas: [],
  setFerramenta: (st) =>
    set((s) => {
      if (!st) return { ferramentas: [] };
      const outras = s.ferramentas.filter((f) => f.id !== st.id);
      return { ferramentas: [...outras, st] };
    }),
  aprovacao: null,
  setAprovacao: (aprovacao) => set({ aprovacao }),
  aviso: '',
  setAviso: (aviso) => set({ aviso }),

  anuncio: '',
  // Alterna um caractere invisível para que o mesmo texto seja anunciado de novo.
  anunciar: (texto) => set((s) => ({ anuncio: s.anuncio.endsWith('\u200b') ? texto : texto + '\u200b' })),
  erroConexao: '',
  setErroConexao: (erroConexao) => set({ erroConexao }),
}));

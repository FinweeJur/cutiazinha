import { create } from 'zustand';
import type { Conversa, Mensagem, Sugestao, Config } from '../types';

interface AppState {
  sidebarAberto: boolean;
  toggleSidebar: () => void;

  conversas: Conversa[];
  setConversas: (conversas: Conversa[]) => void;

  conversaAtual: string | null;
  setConversaAtual: (id: string | null) => void;

  mensagens: Mensagem[];
  setMensagens: (mensagens: Mensagem[]) => void;
  addMensagem: (mensagem: Mensagem) => void;
  updateLastMensagem: (delta: string, provedor?: string) => void;
  clearMensagens: () => void;

  sugestoes: Sugestao[];
  setSugestoes: (sugestoes: Sugestao[]) => void;

  config: Config;
  setConfig: (config: Config) => void;
  updateConfig: (chave: string, valor: string) => void;

  idioma: string;
  setIdioma: (idioma: string) => void;

  temaEscuro: boolean;
  toggleTema: () => void;

  estaEnviando: boolean;
  setEstaEnviando: (valor: boolean) => void;
}

export const useAppStore = create<AppState>((set) => ({
  sidebarAberto: true,
  toggleSidebar: () => set((state) => ({ sidebarAberto: !state.sidebarAberto })),

  conversas: [],
  setConversas: (conversas) => set({ conversas }),

  conversaAtual: null,
  setConversaAtual: (id) => set({ conversaAtual: id }),

  mensagens: [],
  setMensagens: (mensagens) => set({ mensagens }),
  addMensagem: (mensagem) => set((state) => ({ mensagens: [...state.mensagens, mensagem] })),
  updateLastMensagem: (delta, provedor) => set((state) => {
    const msgs = [...state.mensagens];
    if (msgs.length === 0) return state;
    const last = msgs[msgs.length - 1];
    if (last.papel === 'assistant') {
      last.conteudo += delta;
      if (provedor) last.provedor = provedor;
    } else {
      msgs.push({
        id: crypto.randomUUID(),
        papel: 'assistant',
        conteudo: delta,
        timestamp: Date.now(),
        provedor,
      });
    }
    return { mensagens: msgs };
  }),
  clearMensagens: () => set({ mensagens: [], conversaAtual: null }),

  sugestoes: [],
  setSugestoes: (sugestoes) => set({ sugestoes }),

  config: {},
  setConfig: (config) => set({ config }),
  updateConfig: (chave, valor) => set((state) => ({
    config: { ...state.config, [chave]: valor },
  })),

  idioma: 'pt-BR',
  setIdioma: (idioma) => set({ idioma }),

  temaEscuro: false,
  toggleTema: () => set((state) => ({ temaEscuro: !state.temaEscuro })),

  estaEnviando: false,
  setEstaEnviando: (valor) => set({ estaEnviando: valor }),
}));

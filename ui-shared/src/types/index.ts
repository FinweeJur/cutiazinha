export interface Anexo {
  tipo: string;
  nome: string;
  tamanho: number;
  texto?: string;
}

export type Papel = 'system' | 'user' | 'assistant';

export interface Mensagem {
  id: string;
  papel: Papel;
  conteudo: string;
  anexos?: Anexo[];
  timestamp: number;
  provedor?: string;
  provedorLocal?: boolean;
  erro?: string;
}

export interface Conversa {
  id: string;
  titulo: string;
  criadaEm: number;
  atualizadaEm: number;
}

export interface MensagemSalva {
  id: number;
  papel: Papel;
  conteudo: string;
  provedor?: string;
  tokensEntrada?: number;
  tokensSaida?: number;
  enviadaEm: number;
}

export interface Sugestao {
  id: string;
  icone: string;
  titulo: string;
  descricao: string;
  prompt: string;
}

export interface Config {
  [chave: string]: string;
}

export interface ProviderInfo {
  nome: string;
  tipo: 'local' | 'remoto';
  principal: boolean;
}

export interface Preset {
  id: string;
  nome: string;
  descricao: string;
  promptSistema: string;
  temperatura: number;
  provedor: string;
  skills: string;
  embutido: boolean;
}

export interface Skill {
  nome: string;
  descricao: string;
  origem: 'embutida' | 'usuario';
  ativa: boolean;
}

export interface ServidorMCP {
  nome: string;
  tipo: 'stdio' | 'http';
  comando?: string;
  args?: string[];
  env?: Record<string, string>;
  url?: string;
  confiavel: boolean;
  ativo: boolean;
}

export interface Uso {
  entrada: number;
  saida: number;
}

export interface PedidoAprovacao {
  id: string;
  ferramenta: string;
  descricao: string;
  argumentos: string;
  prazo: number;
}

export interface StatusFerramenta {
  id: string;
  nome: string;
  argumentos: string;
  status: 'executando' | 'ok' | 'erro' | 'negada';
  detalhe?: string;
}

export interface Placar {
  provedor: string;
  vitorias: number;
  disputas: number;
}

export interface ModeloLocal {
  nome: string;
  tamanho: number;
}

export interface EstadoLocal {
  ollama: {
    url: string;
    rodando: boolean;
    versao?: string;
    modelos: ModeloLocal[];
    modelo_configurado: string;
    modelo_pronto: boolean;
    local: boolean;
  };
  llamacpp?: { url: string; rodando: boolean };
  modo: 'local' | 'auto' | 'remoto';
  concluido: boolean;
  pronto: boolean;
}

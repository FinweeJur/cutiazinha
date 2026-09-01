export interface Anexo {
  tipo: string;
  nome: string;
  tamanho: number;
  data?: string;
}

export interface Mensagem {
  id: string;
  papel: 'system' | 'user' | 'assistant';
  conteudo: string;
  anexos?: Anexo[];
  timestamp: number;
  provedor?: string;
}

export interface Conversa {
  id: string;
  titulo: string;
  criadaEm: number;
  atualizadaEm: number;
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
  ativo: string;
}

import { describe, expect, it } from 'vitest';
import { ptBR } from '../i18n/pt-BR';
import { es } from '../i18n/es';
import { traduz } from '../i18n';

const vars = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort();

describe('i18n', () => {
  it('espanhol tem todas as chaves, sem texto vazio', () => {
    for (const chave of Object.keys(ptBR) as (keyof typeof ptBR)[]) {
      expect(es[chave], chave).toBeTruthy();
    }
  });

  it('as variáveis {x} batem entre os idiomas', () => {
    for (const chave of Object.keys(ptBR) as (keyof typeof ptBR)[]) {
      expect(vars(es[chave]), chave).toEqual(vars(ptBR[chave]));
    }
  });

  it('troca variáveis e cai para pt-BR em idioma desconhecido', () => {
    expect(traduz('xx', 'msg.provedor', { nome: 'Ollama' })).toBe('Respondido por Ollama');
    expect(traduz('es', 'msg.provedor', { nome: 'Ollama' })).toContain('Ollama');
  });

  it('usa linguagem neutra (sem "bem-vindo/a" nem "usuário" no masculino genérico)', () => {
    const tudo = Object.values(ptBR).join(' ').toLowerCase();
    expect(tudo).not.toMatch(/bem-vind[oa]s?\b/);
    expect(tudo).not.toMatch(/\bo usuário\b/);
  });
});

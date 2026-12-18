import { describe, expect, it, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import axe from 'axe-core';
import type { EventoSSE } from '../api/sse';
import type { EstadoLocal } from '../types';

let estado: EstadoLocal;
let roteiro: EventoSSE[] = [];
const salvas: Record<string, string>[] = [];

vi.mock('../api/api', () => ({
  estadoLocal: () => Promise.resolve(estado),
  fetchConfig: () => Promise.resolve({}),
  saveConfig: (c: Record<string, string>) => {
    salvas.push(c);
    return Promise.resolve({});
  },
  streamSSE: (_c: string, _b: unknown, onEvento: (e: EventoSSE) => void, _e: unknown, onFim: () => void) => {
    roteiro.forEach(onEvento);
    onFim();
    return () => undefined;
  },
}));

const { PrimeiroUso } = await import('../components/PrimeiroUso');

function base(rodando: boolean, modelos: string[] = []): EstadoLocal {
  return {
    ollama: {
      url: 'http://localhost:11434', rodando, versao: rodando ? '0.9.0' : undefined,
      modelos: modelos.map((nome) => ({ nome, tamanho: 1 })), modelo_configurado: 'llama3.2:3b',
      modelo_pronto: modelos.includes('llama3.2:3b'), local: true,
    },
    modo: 'local', concluido: false, pronto: false,
  };
}

async function semViolacoes() {
  const r = await axe.run(document.body, { rules: { 'color-contrast': { enabled: false }, region: { enabled: false } } });
  expect(r.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
}

describe('PrimeiroUso', () => {
  beforeEach(() => {
    salvas.length = 0;
    roteiro = [];
  });

  it('sem Ollama: explica como instalar, sem violações de acessibilidade', async () => {
    estado = base(false);
    render(<PrimeiroUso aberto onFechar={() => undefined} onUsarNuvem={() => undefined} />);
    expect(screen.getByRole('dialog', { name: 'Vamos preparar a IA no seu computador' })).toBeInTheDocument();
    await screen.findByText(/Ainda não encontrei o Ollama/);
    expect(screen.getByRole('heading', { name: 'Como instalar o Ollama' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Começar a conversar' })).toBeDisabled();
    await semViolacoes();
  });

  it('com Ollama sem modelo: baixa o recomendado e libera o começo', async () => {
    const u = userEvent.setup();
    estado = base(true);
    const fechar = vi.fn();
    render(<PrimeiroUso aberto onFechar={fechar} onUsarNuvem={() => undefined} />);
    await screen.findByText(/Encontrei o Ollama/);
    await semViolacoes();

    await u.click(screen.getByRole('radio', { name: /Qwen 2.5 3B/ }));
    roteiro = [
      { tipo: 'progresso', dados: { status: 'pulling', completo: 50, total: 100 } },
      { tipo: 'fim', dados: { modelo: 'qwen2.5:3b' } },
    ];
    estado = base(true, ['qwen2.5:3b']);
    await u.click(screen.getByRole('button', { name: 'Baixar qwen2.5:3b' }));
    const comecar = await screen.findByRole('button', { name: 'Começar a conversar' });
    await vi.waitFor(() => expect(comecar).toBeEnabled());

    await u.click(comecar);
    await vi.waitFor(() => expect(fechar).toHaveBeenCalled());
    expect(salvas.at(-1)).toEqual({ primeiro_uso_concluido: '1', modelo_local: 'qwen2.5:3b' });
  });

  it('"Prefiro usar a nuvem" liga o modo automático, mas só por escolha explícita', async () => {
    const u = userEvent.setup();
    estado = base(false);
    const nuvem = vi.fn();
    render(<PrimeiroUso aberto onFechar={() => undefined} onUsarNuvem={nuvem} />);
    await u.click(screen.getByRole('button', { name: 'Prefiro usar a nuvem' }));
    await vi.waitFor(() => expect(nuvem).toHaveBeenCalled());
    expect(salvas.at(-1)).toEqual({ primeiro_uso_concluido: '1', roteamento_modo: 'auto' });
  });
});

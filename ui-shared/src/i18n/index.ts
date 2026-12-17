import { useCallback } from 'react';
import { useAppStore } from '../store/useAppStore';
import { ptBR, type ChaveTexto } from './pt-BR';
import { es } from './es';

export type { ChaveTexto };

const dicionarios: Record<string, Record<ChaveTexto, string>> = { 'pt-BR': ptBR, es };

/** Traduz uma chave, trocando {variaveis}. Cai para pt-BR se faltar algo. */
export function traduz(idioma: string, chave: ChaveTexto, vars?: Record<string, string | number>): string {
  const dic = dicionarios[idioma] ?? ptBR;
  let texto: string = dic[chave] ?? ptBR[chave] ?? chave;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      texto = texto.split(`{${k}}`).join(String(v));
    }
  }
  return texto;
}

/** Hook: const t = useT(); t('chave', { nome: 'x' }) */
export function useT() {
  const idioma = useAppStore((s) => s.idioma);
  return useCallback(
    (chave: ChaveTexto, vars?: Record<string, string | number>) => traduz(idioma, chave, vars),
    [idioma],
  );
}

export const idiomasDisponiveis = [
  { codigo: 'pt-BR', nome: 'Português (Brasil)' },
  { codigo: 'es', nome: 'Español' },
];

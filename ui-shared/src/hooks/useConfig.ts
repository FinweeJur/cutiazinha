import { useCallback, useEffect } from 'react';
import {
  fetchConfig, fetchSugestoes, listarConversas, listarPresets, saveConfig,
} from '../api/api';
import { useAppStore, configDePrefs, type PrefsA11y } from '../store/useAppStore';
import { traduz } from '../i18n';
import type { Config } from '../types';

/** Carrega config, sugestões, presets e conversas ao abrir a interface. */
export function useConfig() {
  const setConfig = useAppStore((s) => s.setConfig);
  const setIdioma = useAppStore((s) => s.setIdioma);
  const setSugestoes = useAppStore((s) => s.setSugestoes);
  const setPresets = useAppStore((s) => s.setPresets);
  const setConversas = useAppStore((s) => s.setConversas);
  const setErroConexao = useAppStore((s) => s.setErroConexao);
  const idioma = useAppStore((s) => s.idioma);

  useEffect(() => {
    let vivo = true;
    (async () => {
      try {
        const cfg = await fetchConfig();
        if (!vivo) return;
        setConfig(cfg);
        if (cfg.idioma) setIdioma(cfg.idioma);
        setErroConexao('');
        const [presets, conversas] = await Promise.all([
          listarPresets().catch(() => []),
          listarConversas().catch(() => []),
        ]);
        if (!vivo) return;
        setPresets(presets);
        setConversas(conversas);
      } catch (e) {
        const status = (e as { status?: number }).status;
        if (vivo) setErroConexao(status === 401 || status === undefined ? traduz(useAppStore.getState().idioma, 'erro.token') : (e as Error).message);
      }
    })();
    return () => {
      vivo = false;
    };
  }, [setConfig, setIdioma, setPresets, setConversas, setErroConexao]);

  useEffect(() => {
    fetchSugestoes(idioma).then(setSugestoes).catch(() => setSugestoes([]));
  }, [idioma, setSugestoes]);
}

/** Salva configurações e atualiza o estado local. */
export function useSalvarConfig() {
  const config = useAppStore((s) => s.config);
  const setConfig = useAppStore((s) => s.setConfig);
  const setIdioma = useAppStore((s) => s.setIdioma);

  return useCallback(
    async (mudancas: Config) => {
      await saveConfig(mudancas);
      const nova = await fetchConfig();
      setConfig({ ...config, ...nova });
      if (nova.idioma) setIdioma(nova.idioma);
    },
    [config, setConfig, setIdioma],
  );
}

/** Salva só as preferências de acessibilidade (aplicação imediata). */
export function useSalvarPrefs() {
  const setPrefs = useAppStore((s) => s.setPrefs);
  return useCallback(
    async (p: Partial<PrefsA11y>) => {
      setPrefs(p);
      const todas = { ...useAppStore.getState().prefs, ...p };
      await saveConfig(configDePrefs(todas)).catch(() => undefined);
    },
    [setPrefs],
  );
}

import { useEffect } from 'react';
import { fetchConfig, saveConfig, fetchProviders, fetchSugestoes } from '../api/api';
import { useAppStore } from '../store/useAppStore';

export function useConfig() {
  const { config, setConfig, idioma, setIdioma, setSugestoes } = useAppStore();

  useEffect(() => {
    fetchConfig()
      .then((cfg) => {
        setConfig(cfg);
        if (cfg.idioma) setIdioma(cfg.idioma);
      })
      .catch(() => setConfig({}));
  }, [setConfig, setIdioma]);

  useEffect(() => {
    fetchSugestoes(idioma).then(setSugestoes).catch(() => setSugestoes([]));
  }, [idioma, setSugestoes]);

  const salvar = async (novaConfig: Record<string, string>) => {
    await saveConfig(novaConfig);
    setConfig({ ...config, ...novaConfig });
    if (novaConfig.idioma) setIdioma(novaConfig.idioma);
  };

  const providers = async () => fetchProviders();

  return { config, salvar, providers, idioma };
}

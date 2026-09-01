import { useState } from 'react';
import { useConfig } from '../hooks/useConfig';

interface Props {
  aberto: boolean;
  onFechar: () => void;
}

export function ConfigModal({ aberto, onFechar }: Props) {
  const { config, salvar, idioma } = useConfig();
  const [form, setForm] = useState({ ...config });

  if (!aberto) return null;

  const handleSalvar = async () => {
    await salvar(form);
    onFechar();
  };

  const update = (chave: string, valor: string) => {
    setForm((f) => ({ ...f, [chave]: valor }));
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl dark:bg-gray-800">
        <h2 className="mb-4 text-xl font-bold text-gray-900 dark:text-white">Configurações</h2>

        <div className="space-y-4">
          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">Idioma</label>
            <select
              value={form.idioma || idioma}
              onChange={(e) => update('idioma', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            >
              <option value="pt-BR">Português (Brasil)</option>
              <option value="es">Espanhol</option>
            </select>
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">Modo de roteamento</label>
            <select
              value={form.roteamento_modo || 'auto'}
              onChange={(e) => update('roteamento_modo', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            >
              <option value="auto">Automático</option>
              <option value="local">Sempre local</option>
              <option value="remoto">Sempre remoto</option>
            </select>
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">DeepSeek API Key</label>
            <input
              type="password"
              value={form.deepseek_api_key || ''}
              onChange={(e) => update('deepseek_api_key', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">Maritaca API Key</label>
            <input
              type="password"
              value={form.maritaca_api_key || ''}
              onChange={(e) => update('maritaca_api_key', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">URL Ollama</label>
            <input
              type="text"
              value={form.ollama_base_url || 'http://localhost:11434'}
              onChange={(e) => update('ollama_base_url', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">Modelo remoto</label>
            <input
              type="text"
              value={form.modelo_remoto || 'deepseek-chat'}
              onChange={(e) => update('modelo_remoto', e.target.value)}
              className="w-full rounded-lg border border-gray-300 bg-white px-3 py-2 dark:border-gray-600 dark:bg-gray-700 dark:text-white"
            />
          </div>
        </div>

        <div className="mt-6 flex justify-end gap-2">
          <button
            onClick={onFechar}
            className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-700"
          >
            Cancelar
          </button>
          <button
            onClick={handleSalvar}
            className="rounded-lg bg-cutia-600 px-4 py-2 text-sm font-medium text-white hover:bg-cutia-700"
          >
            Salvar
          </button>
        </div>
      </div>
    </div>
  );
}

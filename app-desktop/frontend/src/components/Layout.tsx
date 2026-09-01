import { useState } from 'react';
import { Sidebar } from './Sidebar';
import { ChatArea } from './ChatArea';
import { ConfigModal } from './ConfigModal';
import { useAppStore } from '../store/useAppStore';

export function Layout() {
  const [configAberto, setConfigAberto] = useState(false);
  const { temaEscuro, toggleTema } = useAppStore();

  return (
    <div className={`flex h-screen w-full ${temaEscuro ? 'dark' : ''}`}>
      <div className="flex w-full bg-white text-gray-900 dark:bg-gray-900 dark:text-gray-100">
        <Sidebar />
        <div className="flex flex-1 flex-col">
          <header className="flex items-center justify-between border-b border-gray-200 px-4 py-3 dark:border-gray-700">
            <div className="font-medium">Cutiazinha</div>
            <div className="flex items-center gap-2">
              <button
                onClick={toggleTema}
                className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800"
              >
                {temaEscuro ? '☀️' : '🌙'}
              </button>
              <button
                onClick={() => setConfigAberto(true)}
                className="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800"
              >
                ⚙️
              </button>
            </div>
          </header>
          <main className="flex-1 overflow-hidden">
            <ChatArea />
          </main>
        </div>
      </div>
      <ConfigModal aberto={configAberto} onFechar={() => setConfigAberto(false)} />
    </div>
  );
}

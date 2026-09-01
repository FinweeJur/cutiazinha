import { useAppStore } from '../store/useAppStore';

export function Sidebar() {
  const { sidebarAberto, toggleSidebar, conversas, conversaAtual, setConversaAtual, clearMensagens } = useAppStore();

  return (
    <>
      <aside
        className={`fixed inset-y-0 left-0 z-30 transform border-r border-gray-200 bg-gray-50 transition-transform duration-200 dark:border-gray-700 dark:bg-gray-900 md:static md:translate-x-0 ${
          sidebarAberto ? 'translate-x-0 w-64' : '-translate-x-full w-0 md:w-0'
        }`}
      >
        <div className="flex h-full flex-col p-4">
          <div className="mb-4 flex items-center justify-between">
            <h1 className="text-xl font-bold text-cutia-700 dark:text-cutia-300">Cutiazinha</h1>
            <button
              onClick={toggleSidebar}
              className="rounded p-1 text-gray-500 hover:bg-gray-200 dark:text-gray-400 dark:hover:bg-gray-800 md:hidden"
            >
              ✕
            </button>
          </div>

          <button
            onClick={clearMensagens}
            className="mb-4 rounded-lg bg-cutia-600 px-4 py-2 text-sm font-medium text-white hover:bg-cutia-700"
          >
            + Nova conversa
          </button>

          <div className="flex-1 overflow-y-auto">
            {conversas.length === 0 && (
              <p className="text-sm text-gray-500 dark:text-gray-400">Nenhuma conversa ainda</p>
            )}
            {conversas.map((c) => (
              <button
                key={c.id}
                onClick={() => setConversaAtual(c.id)}
                className={`mb-1 w-full rounded-lg px-3 py-2 text-left text-sm ${
                  conversaAtual === c.id
                    ? 'bg-cutia-100 text-cutia-900 dark:bg-cutia-900 dark:text-cutia-100'
                    : 'hover:bg-gray-200 dark:hover:bg-gray-800'
                }`}
              >
                {c.titulo}
              </button>
            ))}
          </div>
        </div>
      </aside>

      {!sidebarAberto && (
        <button
          onClick={toggleSidebar}
          className="fixed left-4 top-4 z-20 rounded-full bg-white p-2 shadow dark:bg-gray-800 md:hidden"
        >
          ☰
        </button>
      )}
    </>
  );
}

import type { Sugestao } from '../types';

interface Props {
  sugestoes: Sugestao[];
  onSelecionar: (prompt: string) => void;
}

export function SugestoesIniciais({ sugestoes, onSelecionar }: Props) {
  if (sugestoes.length === 0) return null;

  return (
    <div className="mx-auto w-full max-w-3xl px-4 py-8">
      <h2 className="mb-4 text-center text-lg font-medium text-gray-700 dark:text-gray-300">
        O que você quer fazer?
      </h2>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {sugestoes.map((s) => (
          <button
            key={s.id}
            onClick={() => onSelecionar(s.prompt)}
            className="flex items-start gap-3 rounded-xl border border-gray-200 bg-white p-4 text-left shadow-sm transition hover:border-cutia-400 hover:shadow-md dark:border-gray-700 dark:bg-gray-800"
          >
            <span className="text-2xl">{s.icone}</span>
            <div>
              <div className="font-medium text-gray-900 dark:text-gray-100">{s.titulo}</div>
              <div className="text-sm text-gray-500 dark:text-gray-400">{s.descricao}</div>
            </div>
          </button>
        ))}
      </div>
    </div>
  );
}

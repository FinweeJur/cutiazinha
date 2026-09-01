import { useState, useRef, type ChangeEvent, type KeyboardEvent } from 'react';

interface Props {
  onEnviar: (texto: string, anexos: File[]) => void;
  estaEnviando: boolean;
  onCancelar: () => void;
}

export function InputBar({ onEnviar, estaEnviando, onCancelar }: Props) {
  const [texto, setTexto] = useState('');
  const [anexos, setAnexos] = useState<File[]>([]);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleEnviar = () => {
    if (estaEnviando) {
      onCancelar();
      return;
    }
    onEnviar(texto, anexos);
    setTexto('');
    setAnexos([]);
    if (textareaRef.current) textareaRef.current.style.height = 'auto';
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleEnviar();
    }
  };

  const handleInput = (e: ChangeEvent<HTMLTextAreaElement>) => {
    setTexto(e.target.value);
    e.target.style.height = 'auto';
    e.target.style.height = `${Math.min(e.target.scrollHeight, 200)}px`;
  };

  const handleFiles = (e: ChangeEvent<HTMLInputElement>) => {
    if (e.target.files) {
      setAnexos(Array.from(e.target.files));
    }
  };

  return (
    <div className="border-t border-gray-200 bg-white p-4 dark:border-gray-700 dark:bg-gray-900">
      {anexos.length > 0 && (
        <div className="mb-2 flex flex-wrap gap-2">
          {anexos.map((f, i) => (
            <span
              key={i}
              className="inline-flex items-center gap-1 rounded-full bg-cutia-100 px-3 py-1 text-xs text-cutia-800 dark:bg-cutia-900 dark:text-cutia-200"
            >
              📎 {f.name}
              <button
                onClick={() => setAnexos(anexos.filter((_, idx) => idx !== i))}
                className="ml-1 font-bold"
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}
      <div className="flex items-end gap-2 rounded-2xl border border-gray-300 bg-gray-50 p-2 dark:border-gray-600 dark:bg-gray-800">
        <button
          onClick={() => fileInputRef.current?.click()}
          className="rounded-full p-2 text-gray-500 hover:bg-gray-200 dark:text-gray-400 dark:hover:bg-gray-700"
          title="Anexar arquivo"
        >
          +
        </button>
        <input
          type="file"
          ref={fileInputRef}
          className="hidden"
          multiple
          onChange={handleFiles}
          accept="image/*,.pdf,audio/*"
        />
        <textarea
          ref={textareaRef}
          value={texto}
          onChange={handleInput}
          onKeyDown={handleKeyDown}
          rows={1}
          placeholder="Digite sua mensagem..."
          className="max-h-[200px] flex-1 resize-none bg-transparent px-2 py-2 text-sm outline-none dark:text-gray-100"
        />
        <button
          onClick={handleEnviar}
          className={`rounded-full px-4 py-2 text-sm font-medium text-white ${
            estaEnviando
              ? 'bg-red-500 hover:bg-red-600'
              : 'bg-cutia-600 hover:bg-cutia-700'
          }`}
        >
          {estaEnviando ? 'Parar' : 'Enviar'}
        </button>
      </div>
    </div>
  );
}

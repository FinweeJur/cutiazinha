import { useT } from '../i18n';
import { Modal } from './Modal';

export function AtalhosAjuda({ aberto, onFechar }: { aberto: boolean; onFechar: () => void }) {
  const t = useT();
  const lista: [string, string][] = [
    ['Ctrl + K', t('atalhos.nova')],
    ['Ctrl + /', t('atalhos.foco')],
    ['Ctrl + ,', t('atalhos.config')],
    ['Esc', t('atalhos.parar')],
    ['?', t('atalhos.ajuda')],
  ];
  return (
    <Modal aberto={aberto} titulo={t('atalhos.titulo')} onFechar={onFechar} largura="max-w-md">
      <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2">
        {lista.map(([tecla, desc]) => (
          <div key={tecla} className="contents">
            <dt><kbd className="rounded border border-borda bg-superficie-2 px-2 py-0.5 font-mono">{tecla}</kbd></dt>
            <dd>{desc}</dd>
          </div>
        ))}
      </dl>
    </Modal>
  );
}

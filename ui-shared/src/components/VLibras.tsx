import { useEffect } from 'react';

const SRC = 'https://vlibras.gov.br/app/vlibras-plugin.js';

declare global {
  interface Window {
    VLibras?: { Widget: new (url: string) => unknown };
  }
}

/**
 * VLibras (governo federal, código aberto): tradução de conteúdo para Libras.
 * Desligado por padrão, porque carrega um script externo. Só é montado quando
 * a pessoa ativa nas Configurações (o core libera o domínio na CSP).
 */
export function VLibras() {
  useEffect(() => {
    if (document.querySelector(`script[src="${SRC}"]`)) return;
    const s = document.createElement('script');
    s.src = SRC;
    s.async = true;
    s.onload = () => {
      if (window.VLibras) new window.VLibras.Widget('https://vlibras.gov.br/app');
    };
    document.body.appendChild(s);
  }, []);

  return (
    <div {...{ vw: '' }} className="enabled">
      <div {...{ 'vw-access-button': '' }} className="active" />
      <div {...{ 'vw-plugin-wrapper': '' }}>
        <div className="vw-plugin-top-wrapper" />
      </div>
    </div>
  );
}

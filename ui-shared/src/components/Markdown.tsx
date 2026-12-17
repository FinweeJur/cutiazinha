import { Fragment, type ReactNode } from 'react';
import { useT } from '../i18n';

/**
 * Markdown simples renderizado como elementos React.
 * Nunca usa innerHTML: todo texto vira nó de texto (sem risco de XSS).
 * Links só são criados para http(s) e abrem com rel="noopener noreferrer".
 */

const linkSeguro = (url: string) => /^https?:\/\//i.test(url);

function inline(texto: string, chave: string, nj: string): ReactNode[] {
  const saida: ReactNode[] = [];
  const re = /(`[^`]+`)|(\*\*[^*]+\*\*)|(\*[^*\s][^*]*\*)|(\[[^\]]+\]\([^)\s]+\))/g;
  let ultimo = 0;
  let m: RegExpExecArray | null;
  let n = 0;
  while ((m = re.exec(texto)) !== null) {
    if (m.index > ultimo) saida.push(texto.slice(ultimo, m.index));
    const k = `${chave}-${n++}`;
    const tok = m[0];
    if (m[1]) saida.push(<code key={k}>{tok.slice(1, -1)}</code>);
    else if (m[2]) saida.push(<strong key={k}>{inline(tok.slice(2, -2), k, nj)}</strong>);
    else if (m[3]) saida.push(<em key={k}>{inline(tok.slice(1, -1), k, nj)}</em>);
    else if (m[4]) {
      const fim = tok.indexOf('](');
      const rotulo = tok.slice(1, fim);
      const url = tok.slice(fim + 2, -1);
      saida.push(
        linkSeguro(url) ? (
          <a key={k} href={url} target="_blank" rel="noopener noreferrer">
            {rotulo}
            <span className="sr-only"> {nj}</span>
          </a>
        ) : (
          <Fragment key={k}>{rotulo}</Fragment>
        ),
      );
    }
    ultimo = m.index + tok.length;
  }
  if (ultimo < texto.length) saida.push(texto.slice(ultimo));
  return saida;
}

export function Markdown({ texto }: { texto: string }) {
  const t = useT();
  const nj = t('md.nova.janela');
  const inl = (tx: string, k = 'i') => inline(tx, k, nj);
  const linhas = texto.replace(/\r\n/g, '\n').split('\n');
  const blocos: ReactNode[] = [];
  let i = 0;
  let k = 0;

  while (i < linhas.length) {
    const linha = linhas[i];

    // Bloco de código
    const cerca = linha.match(/^```(\w*)/);
    if (cerca) {
      const codigo: string[] = [];
      i++;
      while (i < linhas.length && !linhas[i].startsWith('```')) codigo.push(linhas[i++]);
      i++;
      blocos.push(
        <pre key={k++} tabIndex={0} aria-label={cerca[1] ? t('md.codigo', { linguagem: cerca[1] }) : t('md.bloco')}>
          <code>{codigo.join('\n')}</code>
        </pre>,
      );
      continue;
    }

    const titulo = linha.match(/^(#{1,6})\s+(.*)$/);
    if (titulo) {
      // Títulos da resposta começam em h3 para não quebrar a hierarquia da página.
      const nivel = Math.min(6, titulo[1].length + 2);
      const Tag = `h${nivel}` as 'h3';
      blocos.push(<Tag key={k++}>{inl(titulo[2])}</Tag>);
      i++;
      continue;
    }

    if (/^\s*[-*+]\s+/.test(linha)) {
      const itens: string[] = [];
      while (i < linhas.length && /^\s*[-*+]\s+/.test(linhas[i])) itens.push(linhas[i++].replace(/^\s*[-*+]\s+/, ''));
      blocos.push(<ul key={k++}>{itens.map((it, j) => <li key={j}>{inl(it, `l${j}`)}</li>)}</ul>);
      continue;
    }

    if (/^\s*\d+[.)]\s+/.test(linha)) {
      const itens: string[] = [];
      while (i < linhas.length && /^\s*\d+[.)]\s+/.test(linhas[i])) itens.push(linhas[i++].replace(/^\s*\d+[.)]\s+/, ''));
      blocos.push(<ol key={k++}>{itens.map((it, j) => <li key={j}>{inl(it, `o${j}`)}</li>)}</ol>);
      continue;
    }

    if (linha.startsWith('>')) {
      const cit: string[] = [];
      while (i < linhas.length && linhas[i].startsWith('>')) cit.push(linhas[i++].replace(/^>\s?/, ''));
      blocos.push(<blockquote key={k++}>{inl(cit.join(' '))}</blockquote>);
      continue;
    }

    if (linha.trim() === '') {
      i++;
      continue;
    }

    const par: string[] = [];
    while (
      i < linhas.length &&
      linhas[i].trim() !== '' &&
      !/^(```|#{1,6}\s|\s*[-*+]\s|\s*\d+[.)]\s|>)/.test(linhas[i])
    ) {
      par.push(linhas[i++]);
    }
    blocos.push(
      <p key={k++}>
        {par.map((l, j) => (
          <Fragment key={j}>
            {j > 0 && <br />}
            {inl(l, `p${j}`)}
          </Fragment>
        ))}
      </p>,
    );
  }

  return <div className="md">{blocos}</div>;
}

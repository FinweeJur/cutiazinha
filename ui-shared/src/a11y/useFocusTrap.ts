import { useEffect, useRef, type RefObject } from 'react';

const FOCAVEIS =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/** Elementos focáveis visíveis dentro de um contêiner. */
export function focaveis(raiz: HTMLElement): HTMLElement[] {
  return Array.from(raiz.querySelectorAll<HTMLElement>(FOCAVEIS)).filter(
    (el) => !el.hasAttribute('inert') && el.getAttribute('aria-hidden') !== 'true' && !el.closest('[hidden]'),
  );
}

// Pilha de diálogos abertos: só o de cima responde ao teclado.
const pilha: HTMLElement[] = [];

/**
 * Prende o foco do teclado dentro de um diálogo enquanto ele está aberto.
 * Esc chama onFechar. Ao fechar, o foco volta para quem abriu o diálogo.
 * O ouvinte fica no documento: mesmo que o elemento focado suma (ex.: um
 * botão que se esconde após o clique), Esc e Tab continuam funcionando.
 */
export function useFocusTrap(ref: RefObject<HTMLElement | null>, ativo: boolean, onFechar?: () => void) {
  // Guardamos o callback numa ref para não reiniciar o efeito (e roubar o foco) a cada render.
  const fecharRef = useRef(onFechar);
  useEffect(() => {
    fecharRef.current = onFechar;
  }, [onFechar]);

  useEffect(() => {
    if (!ativo || !ref.current) return;
    const raiz = ref.current;
    const anterior = document.activeElement as HTMLElement | null;
    pilha.push(raiz);

    const inicial = raiz.querySelector<HTMLElement>('[data-foco-inicial]') ?? focaveis(raiz)[0] ?? raiz;
    inicial.focus();

    const onTecla = (e: KeyboardEvent) => {
      if (pilha[pilha.length - 1] !== raiz) return;
      if (e.key === 'Escape' && fecharRef.current) {
        e.preventDefault();
        e.stopImmediatePropagation();
        fecharRef.current();
        return;
      }
      if (e.key !== 'Tab') return;
      const lista = focaveis(raiz);
      if (lista.length === 0) {
        e.preventDefault();
        raiz.focus();
        return;
      }
      const primeiro = lista[0];
      const ultimo = lista[lista.length - 1];
      const atual = document.activeElement;
      if (!atual || !raiz.contains(atual)) {
        e.preventDefault();
        (e.shiftKey ? ultimo : primeiro).focus();
      } else if (e.shiftKey && (atual === primeiro || atual === raiz)) {
        e.preventDefault();
        ultimo.focus();
      } else if (!e.shiftKey && atual === ultimo) {
        e.preventDefault();
        primeiro.focus();
      }
    };
    document.addEventListener('keydown', onTecla, true);
    return () => {
      document.removeEventListener('keydown', onTecla, true);
      const i = pilha.lastIndexOf(raiz);
      if (i >= 0) pilha.splice(i, 1);
      if (anterior && document.contains(anterior)) anterior.focus();
    };
  }, [ref, ativo]);
}

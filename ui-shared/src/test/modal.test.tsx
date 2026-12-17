import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import axe from 'axe-core';
import { useState } from 'react';
import { Modal } from '../components/Modal';

function Exemplo({ onFechar }: { onFechar?: () => void }) {
  const [aberto, setAberto] = useState(false);
  return (
    <div>
      <button type="button" onClick={() => setAberto(true)}>Abrir</button>
      <Modal aberto={aberto} titulo="Teste" onFechar={() => { setAberto(false); onFechar?.(); }}>
        <label htmlFor="c">Campo</label>
        <input id="c" />
        <button type="button">Último</button>
      </Modal>
    </div>
  );
}

describe('Modal acessível', () => {
  it('tem role=dialog com nome, prende o foco e devolve ao fechar com Esc', async () => {
    const u = userEvent.setup();
    const fechar = vi.fn();
    render(<Exemplo onFechar={fechar} />);
    const abrir = screen.getByRole('button', { name: 'Abrir' });
    await u.click(abrir);

    const dialogo = screen.getByRole('dialog', { name: 'Teste' });
    expect(dialogo).toHaveAttribute('aria-modal', 'true');
    // Primeiro focável: botão Fechar.
    expect(screen.getByRole('button', { name: 'Fechar' })).toHaveFocus();

    await u.tab();
    expect(screen.getByLabelText('Campo')).toHaveFocus();
    await u.tab();
    expect(screen.getByRole('button', { name: 'Último' })).toHaveFocus();
    await u.tab(); // volta ao começo (foco preso)
    expect(screen.getByRole('button', { name: 'Fechar' })).toHaveFocus();
    await u.tab({ shift: true });
    expect(screen.getByRole('button', { name: 'Último' })).toHaveFocus();

    await u.keyboard('{Escape}');
    expect(fechar).toHaveBeenCalledOnce();
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(abrir).toHaveFocus();
  });

  it('não tem violações do axe', async () => {
    const u = userEvent.setup();
    const { container } = render(<Exemplo />);
    await u.click(screen.getByRole('button', { name: 'Abrir' }));
    const r = await axe.run(container, { rules: { 'color-contrast': { enabled: false } } });
    expect(r.violations.map((v) => v.id)).toEqual([]);
  });
});

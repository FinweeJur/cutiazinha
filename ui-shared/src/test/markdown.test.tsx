import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { Markdown } from '../components/Markdown';

describe('Markdown seguro', () => {
  it('não interpreta HTML cru', () => {
    const { container } = render(<Markdown texto={'<img src=x onerror="alert(1)"><script>alert(1)</script>'} />);
    expect(container.querySelector('img')).toBeNull();
    expect(container.querySelector('script')).toBeNull();
    expect(container.textContent).toContain('<script>');
  });

  it('só cria links http(s)', () => {
    const { container } = render(<Markdown texto={'[ruim](javascript:alert(1)) e [bom](https://exemplo.org)'} />);
    const links = container.querySelectorAll('a');
    expect(links).toHaveLength(1);
    expect(links[0].getAttribute('href')).toBe('https://exemplo.org');
    expect(links[0].getAttribute('rel')).toBe('noopener noreferrer');
  });

  it('renderiza listas, código e títulos começando em h3', () => {
    render(<Markdown texto={'# Título\n\n- um\n- **dois**\n\n```go\nfmt.Println(1)\n```'} />);
    expect(screen.getByRole('heading', { level: 3, name: 'Título' })).toBeInTheDocument();
    expect(screen.getAllByRole('listitem')).toHaveLength(2);
    expect(screen.getByText('dois').tagName).toBe('STRONG');
    expect(screen.getByLabelText('Código go')).toHaveTextContent('fmt.Println(1)');
  });
});

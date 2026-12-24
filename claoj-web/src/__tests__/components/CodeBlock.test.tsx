import { act, fireEvent, render, screen } from '@testing-library/react';
import CodeBlock from '@/components/common/CodeBlock';

jest.mock('@/components/common/HighlightedCode', () => ({
    __esModule: true,
    default: ({ code, language }: { code: string; language: string }) => (
        <pre data-testid="highlighted" data-language={language}>{code}</pre>
    ),
}));

const block = (className: string, code: React.ReactNode) => (
    <CodeBlock>
        <code className={className}>{code}</code>
    </CodeBlock>
);

describe('CodeBlock', () => {
    const writeText = jest.fn().mockResolvedValue(undefined);
    beforeAll(() => Object.assign(navigator, { clipboard: { writeText } }));

    // Must stay the first tagged render: the loaded highlighter is cached after it.
    it('shows the code in a pre before the highlighter arrives (the server HTML)', async () => {
        const { container } = render(block('language-cpp', 'int a;'));
        expect(container.querySelector('pre')?.textContent).toBe('int a;');
        expect(screen.queryByTestId('highlighted')).toBeNull();
        await screen.findByTestId('highlighted');
    });

    it('keeps the attributes of an untagged block, but not node', () => {
        const props = { id: 'sample', title: 'Sample', node: {} };
        const { container } = render(<CodeBlock {...props}><code>1 2</code></CodeBlock>);
        expect(container.innerHTML).toBe('<pre id="sample" title="Sample"><code>1 2</code></pre>');
    });

    it('keeps the id of a tagged block exactly once', async () => {
        const { container } = render(<CodeBlock id="sample"><code className="language-cpp">x</code></CodeBlock>);
        expect(container.querySelectorAll('#sample')).toHaveLength(1);
        await screen.findByTestId('highlighted');
        expect(container.querySelectorAll('#sample')).toHaveLength(1);
    });

    it('leaves an untagged block as a plain pre', () => {
        const { container } = render(<CodeBlock><code>1 2</code></CodeBlock>);
        expect(container.innerHTML).toBe('<pre><code>1 2</code></pre>');
        expect(screen.queryByRole('button')).toBeNull();
    });

    it('highlights a tagged block and copies its code', async () => {
        render(block('language-cpp', 'int a;\n'));
        const highlighted = await screen.findByTestId('highlighted');
        expect(highlighted.dataset.language).toBe('cpp');
        expect(highlighted.textContent).toBe('int a;');

        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'copy' })); });
        expect(writeText).toHaveBeenCalledWith('int a;');
        expect(screen.getByRole('button', { name: 'copied' })).toBeTruthy();
    });

    it('follows its children when they change', async () => {
        const { rerender } = render(block('language-cpp', 'int a;\n'));
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'copy' })); });

        rerender(block('language-py', ['a = 1\n', 'b = 2\n']));
        const highlighted = await screen.findByTestId('highlighted');
        expect(highlighted.dataset.language).toBe('py');
        expect(highlighted.textContent).toBe('a = 1\nb = 2');
        expect(screen.getByRole('button', { name: 'copy' })).toBeTruthy();
    });

    it.each([
        ['an unknown language', 'language-foo', 'x'],
        ['markup inside the code', 'language-cpp', [<b key="b">x</b>]],
    ])('keeps the plain pre for %s', (_, className, code) => {
        const { container } = render(block(className as string, code));
        expect(container.firstElementChild?.tagName).toBe('PRE');
        expect(screen.queryByRole('button')).toBeNull();
    });
});

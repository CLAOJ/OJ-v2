import { act, fireEvent, render, renderHook, screen } from '@testing-library/react';
import CodeEditor from '@/components/ui/CodeEditor';
import { useCodeDraft } from '@/hooks/useCodeDraft';

jest.mock('@/hooks/useMediaQuery', () => ({ useMediaQuery: () => false }));
jest.mock('@/hooks/useEditorTheme', () => ({ useEditorTheme: () => ({ theme: 'auto', dark: false }) }));
jest.mock('@/components/ui/PhoneCodeEditor', () => () => null);

// A controlled textarea mirrors Monaco's full-document replacement when
// React commits an older value. An uncontrolled one keeps its live edits.
jest.mock('@monaco-editor/react', () => ({
    __esModule: true,
    default: ({ value, defaultValue, onChange }: {
        value?: string;
        defaultValue?: string;
        onChange: (text: string) => void;
    }) => (
        <textarea value={value} defaultValue={defaultValue} onChange={e => onChange(e.target.value)} />
    ),
}));

const editor = () => screen.getByRole('textbox') as HTMLTextAreaElement;

it('keeps newer typing and the caret when React commits a delayed edit (#150)', () => {
    const onChange = jest.fn();
    const view = render(<CodeEditor value={'first\nlast'} onChange={onChange} />);
    const input = editor();
    fireEvent.change(input, { target: { value: 'firstAB\nlast' } });
    input.setSelectionRange(7, 7);
    expect(onChange).toHaveBeenCalledWith('firstAB\nlast');

    for (const value of ['firstA\nlast', 'firstAB\nlast']) {
        view.rerender(<CodeEditor value={value} onChange={onChange} />);
        expect(editor()).toBe(input);
        expect(input.value).toBe('firstAB\nlast');
        expect(input.selectionStart).toBe(7);
    }
});

it('preserves the model for typing and undo, then loads external text even in the same language', () => {
    const { result } = renderHook(useCodeDraft);
    const documentEditor = () => {
        const { revision, value, onChange } = result.current;
        return <CodeEditor key={revision} value={value} onChange={onChange} language="CPP17" />;
    };
    act(() => result.current.replace(() => 'saved draft'));
    const view = render(documentEditor());
    const input = editor();
    expect(input.value).toBe('saved draft');
    for (const value of ['edited', 'saved draft', 'edited']) {
        fireEvent.change(input, { target: { value } });
        view.rerender(documentEditor());
        expect(result.current.value).toBe(value);
        expect(editor()).toBe(input);
    }
    act(() => result.current.replace(prev => prev));
    view.rerender(documentEditor());
    expect(editor()).toBe(input);
    for (const text of ['resubmitted source', 'uploaded file', '']) {
        act(() => result.current.replace(text));
        view.rerender(documentEditor());
        expect(editor().value).toBe(text);
    }
});

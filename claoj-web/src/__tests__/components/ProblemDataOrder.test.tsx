import { fireEvent, render, screen } from '@testing-library/react';
import { toast } from 'sonner';
import { DropZone } from '@/components/admin/problem-data/DropZone';
import { ReorderTests } from '@/components/admin/problem-data/ReorderTests';
import { toBlocks } from '@/lib/testOrder';

jest.mock('sonner', () => ({ toast: { error: jest.fn() } }));
beforeEach(() => jest.clearAllMocks());

describe('ordering tests', () => {
    const row = (id: number, type: 'C' | 'S' | 'E' = 'C') => ({ id, type, order: id, input_file: type === 'C' ? `${id}.in` : '', output_file: type === 'C' ? `${id}.out` : '' });
    const open = () => {
        const onSave = jest.fn();
        const initial = toBlocks([row(1), row(2, 'S'), row(3), row(4), row(5, 'E')])!;
        const view = render(<ReorderTests initial={initial} onSave={onSave} onCancel={jest.fn()} saving={false} />);
        const at = (control: string) => document.querySelector<HTMLElement>(`[data-move="${control}"]`)!;
        return { onSave, at, save: screen.getByRole('button', { name: 'reorder.save' }), view };
    };

    it('moves a subtask as a whole, keeps the focus on it and says where it is', () => {
        const { onSave, at, save } = open();
        expect(save).toBeDisabled();
        fireEvent.click(at('2-up'));
        expect(at('2-up')).toHaveFocus();
        expect(screen.getByRole('status')).toHaveTextContent('reorder.moved');
        fireEvent.click(save);
        expect(onSave).toHaveBeenCalledWith([2, 3, 4, 5, 1].map((id, i) => ({ id, order: i + 1 })));
    });

    it('moves a test inside its subtask to the place that was typed', () => {
        const { onSave, at, save } = open();
        fireEvent.change(at('3-place'), { target: { value: '99' } });
        fireEvent.keyDown(at('3-place'), { key: 'Enter' });
        expect(at('3-place')).toHaveValue('2');
        fireEvent.click(save);
        expect(onSave).toHaveBeenCalledWith([1, 2, 4, 3, 5].map((id, i) => ({ id, order: i + 1 })));
    });

    it('moves nothing past an end or to a place that is no number', () => {
        const { at, save } = open();
        fireEvent.click(at('1-up'));
        fireEvent.change(at('1-place'), { target: { value: 'x' } });
        fireEvent.blur(at('1-place'));
        expect(at('1-place')).toHaveValue('1');
        expect(save).toBeDisabled();
    });

    it('lives on when the list behind it gets shorter', () => {
        const { at, view } = open();
        view.rerender(<ReorderTests initial={toBlocks([row(1)])!} onSave={jest.fn()} onCancel={jest.fn()} saving={false} />);
        fireEvent.click(at('2-up'));
        expect(screen.getByRole('button', { name: 'reorder.save' })).toBeEnabled();
    });
});

describe('dropping files', () => {
    const drop = (files: File[], disabled = false) => {
        const onFiles = jest.fn();
        render(<DropZone onFiles={onFiles} disabled={disabled} />);
        const prevented = !fireEvent.drop(screen.getByText('dragDropHint').closest('label')!, { dataTransfer: { files } });
        return { onFiles, prevented };
    };
    const file = (name: string) => new File(['1'], name);

    it('hands over test files and never lets the browser open them', () => {
        const files = [file('1.in'), file('1.OUT')];
        const { onFiles, prevented } = drop(files);
        expect(onFiles).toHaveBeenCalledWith(files);
        expect(prevented).toBe(true);
    });

    it('takes none when one is of another kind, and says which', () => {
        const { onFiles } = drop([file('1.in'), file('a.pdf')]);
        expect(onFiles).not.toHaveBeenCalled();
        expect(toast.error).toHaveBeenCalledWith('dropKinds');
    });

    it('takes none during an upload', () => expect(drop([file('1.in')], true).onFiles).not.toHaveBeenCalled());

    it('keeps the page when a file lands beside the box', () => {
        render(<DropZone onFiles={jest.fn()} />);
        expect(fireEvent.drop(document.body)).toBe(false);
    });
});

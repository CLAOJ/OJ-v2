import { fireEvent, render, screen, within } from '@testing-library/react';
import TraceVisual from '@/components/lessons/TraceVisual';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import { parseTrace } from '@/lib/traceSteps';

const show = (...steps: unknown[]) => render(<TraceVisual trace={parseTrace(`stack<int> s;\ns.push(1);\n===\n${steps.map((s) => JSON.stringify(s)).join('\n')}`)!} />);
const next = () => fireEvent.click(screen.getByRole('button', { name: 'visual.next' }));
/** What is drawn for the current step; the others only keep their room. */
const now = () => within(document.querySelector<HTMLElement>('[data-shown]')!);
const stack = (...items: string[]) => [{ kind: 'stack', name: 's', rows: [items] }];

it('marks the line that runs and the value that changed', () => {
    const { container } = show([0, {}, [], '', 'a'], [2, { x: '5' }, [], '', 'b']);
    expect(container.querySelector('[data-running]')).toBeNull();
    next();
    expect(container.querySelector('[data-running]')).toHaveTextContent('s.push(1);');
    expect(container.querySelector('[data-shown] [data-changed]')).toHaveTextContent('5');
});

it('draws a stack from its top, and says when it is empty', () => {
    show([1, {}, stack(), '', 'a'], [2, {}, stack('1', '2', '3'), '', 'b']);
    expect(now().getByText('(rỗng)')).toBeInTheDocument();
    next();
    const drawn = now().getByTestId('holder-s');
    expect(within(drawn).getAllByTestId('value').map((v) => v.textContent)).toEqual(['3', '2', '1']);
    expect(drawn).toHaveTextContent('đỉnh');
});

it('keeps the order of a queue, first out on the left', () => {
    show([1, {}, [], '', 'a'], [2, {}, [{ kind: 'queue', name: 'q', rows: [['1', '2']] }], '', 'b']);
    next();
    expect(now().getAllByTestId('value').map((v) => v.textContent)).toEqual(['1', '2']);
});

it('draws the containers of Python: numbered list cells, and the next one out of a heapq first', () => {
    const list = { kind: 'list', name: 'a', rows: [['5', '6'], ['7', '8']] };
    const heap = { kind: 'heapq', name: 'h', rows: [['1', '4']] };
    show([1, {}, [list, heap], '', 'a'], [2, {}, [{ kind: 'dict', name: 'd', rows: [["'x': 1"]] }], '', 'b']);
    expect(now().getByTestId('holder-a')).toHaveTextContent(/0516/);
    expect(now().getByTestId('holder-h')).toHaveTextContent('ra trước');
    next();
    expect(now().getByTestId('holder-d')).toHaveTextContent("'x': 1");
});

it('shows printed text as it is', () => {
    const { container } = show([1, {}, [], '1  | "a"\n', 'a'], [2, {}, [], ' 2', 'b']);
    next();
    expect(container.querySelector('[data-shown] pre[data-screen]')!.textContent).toBe('1  | "a"\n 2');
});

it('has no screen when nothing is printed', () => {
    const { container } = show([1, {}, [], '', 'a'], [2, {}, [], '', 'b']);
    expect(container.querySelector('[data-screen]')).toBeNull();
});

it('is named in both languages', () => {
    for (const { Learn: { visual } } of [vi, en]) {
        expect(visual.trace).toBeTruthy();
        expect(Object.keys(visual.legend.trace)).toEqual(['compare', 'mark', 'done']);
    }
});

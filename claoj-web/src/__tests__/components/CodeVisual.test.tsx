import { act, fireEvent, render, screen } from '@testing-library/react';
import CodeTabs from '@/components/lessons/CodeTabs';
import CodeVisual from '@/components/lessons/CodeVisual';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import { CODE_ALGOS } from '@/lib/codeSteps';

jest.mock('@/components/common/CodeBlock', () => ({ __esModule: true, default: () => null }));

const go = (to: string | number) => fireEvent.change(screen.getByRole('slider'), { target: { value: to } });

beforeEach(() => localStorage.clear());

it('marks the part of the line that runs', () => {
    const { container } = render(<CodeVisual algo="sum" text="6" input={[6]} />);
    expect(container.querySelector('mark')).toBeNull();
    go(4);
    expect(container.querySelector('mark')).toHaveTextContent('int i = 1');
    go(5);
    expect(container.querySelector('mark')).toHaveTextContent('i <= n');
});

it('follows the language chosen on the page, but keeps pointers in C++', () => {
    const { container } = render(<><CodeTabs cpp="" python="" /><CodeVisual algo="sum" text="6" input={[6]} /><CodeVisual algo="deref" text="5 8" input={[5, 8]} /></>);
    act(() => screen.getByRole('tab', { name: 'Python' }).click());
    expect(container).toHaveTextContent('for i in range(1, n + 1):');
    expect(container).not.toHaveTextContent('for (int i = 1;');
    expect(container).toHaveTextContent('int* p = &x;');
});

it('draws an arrow to the variable the pointer holds, on the reader\'s own data', () => {
    const { container } = render(<CodeVisual algo="bonus" text="12 7" input={[12, 7]} />);
    const end = () => { go((screen.getByRole('slider') as HTMLInputElement).max); return container.querySelector('line')!.getAttribute('y2'); };
    const toB = end();
    fireEvent.change(screen.getByRole('textbox'), { target: { value: '7 12' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(container.querySelector('line')).toBeNull();
    expect(Number(end())).toBeLessThan(Number(toB));
});

it('has a name and a format for every program', () => {
    for (const { Learn: { visual } } of [vi, en]) {
        for (const algo of CODE_ALGOS) {
            expect(visual[algo]).toBeTruthy();
            expect(visual.format[algo]).toBeTruthy();
        }
    }
});

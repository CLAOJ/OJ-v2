import { fireEvent, render, screen } from '@testing-library/react';
import ArrayVisual from '@/components/lessons/ArrayVisual';
import { ARRAY_ALGOS, parseArray, type ArrayAlgo } from '@/lib/arraySteps';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const show = (algo: ArrayAlgo, text: string) => render(<ArrayVisual algo={algo} text={text} input={parseArray(algo, text)!} />);
const toEnd = () => {
    const slider = screen.getByRole('slider') as HTMLInputElement;
    fireEvent.change(slider, { target: { value: slider.max } });
};

it('runs on the reader\'s own numbers, and keeps the drawing when they are wrong', () => {
    show('window', '6 10\n4 2 3 1 5 6');
    toEnd();
    expect(screen.getByText(/đoạn dài nhất có 4 phần tử/)).toBeInTheDocument();
    const box = screen.getByRole('textbox');
    fireEvent.change(box, { target: { value: '2 10\n4' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.window');
    expect(screen.getByText(/đoạn dài nhất có 4 phần tử/)).toBeInTheDocument();
    fireEvent.change(box, { target: { value: '3 2\n1 1 1' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    toEnd();
    expect(screen.getByText(/đoạn dài nhất có 2 phần tử/)).toBeInTheDocument();
});

it('shows the pointers by their names in the code', () => {
    show('bound', '6 1\n2 4 4 7 9 10\n4');
    fireEvent.click(screen.getByRole('button', { name: 'visual.next' }));
    for (const name of ['trai', 'giua', 'phai']) expect(screen.getByText(name)).toBeInTheDocument();
});

it('has a title, a format and every legend in both languages', () => {
    const { container } = show('sieve', '20');
    expect(container.querySelectorAll('li')).toHaveLength(4);
    for (const { Learn: { visual } } of [en, vi]) {
        for (const algo of ARRAY_ALGOS) {
            expect(visual[algo]).toBeTruthy();
            expect(visual.format[algo]).toBeTruthy();
            const { container: drawn, unmount } = show(algo, { prefix: '2 1\n1 2\n1 2', diff: '2 1\n1 2 3', pair: '2 5\n1 4', window: '2 5\n1 4', bound: '2 1\n1 4\n2', answer: '2 3\n1 4', sieve: '9', linear: '9', visible: '2\n1 4', maxima: '2 1\n1 4', sparse: '2 1\n1 4\n1 2', kmp: 'aa', zfunc: 'aa', mo: '2 1\n1 1\n1 2' }[algo]);
            for (const item of drawn.querySelectorAll('li')) {
                const [, , , state] = item.textContent!.split('.');
                expect((visual.legend[algo] as Record<string, string>)[state]).toBeTruthy();
            }
            unmount();
        }
    }
});

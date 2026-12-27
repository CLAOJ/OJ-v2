import { fireEvent, render, screen } from '@testing-library/react';
import TableVisual from '@/components/lessons/TableVisual';
import { parseTable, TABLE_ALGOS, type TableAlgo } from '@/lib/tableSteps';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const show = (algo: TableAlgo, text: string) => render(<TableVisual algo={algo} text={text} input={parseTable(algo, text)!} />);
const toEnd = () => {
    const slider = screen.getByRole('slider') as HTMLInputElement;
    fireEvent.change(slider, { target: { value: slider.max } });
};

it('runs on the reader\'s own data, and keeps the table when it is wrong', () => {
    show('coins', '6 3\n1 3 4');
    toEnd();
    expect(screen.getByText('Xong: f[6] = 2, in ra 2.')).toBeInTheDocument();
    const box = screen.getByRole('textbox');
    fireEvent.change(box, { target: { value: '6 3\n1 3' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.coins');
    expect(screen.getByText('Xong: f[6] = 2, in ra 2.')).toBeInTheDocument();
    fireEvent.change(box, { target: { value: '3 1\n2' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    toEnd();
    expect(screen.getByText('f[3] = ∞: không trả đúng 3 đồng được, in ra -1.')).toBeInTheDocument();
});

it('has a title, a format and every legend in both languages', () => {
    const samples: Record<TableAlgo, string> = {
        coins: '1 1\n1', mango: '1\n1', streak: '1\n1', paths: '1 1\n.', knapsack: '1 1\n1 1', assign: '2\n1 2\n3 4',
        floyd: '2 1 1\n1 2 1\n1 2', sos: '1 1 1\n1\n1', split: '1 1\n1', brackets: '()',
        euclid: '6 4', winlose: '1 1\n1', grundy: '1\n1', xorbasis: '1\n1', gauss: '1 1\n1 1',
        suffix: 'aa', digits: '5', matpow: '2', smalllarge: '2\n1 1\n1', parallel: '1 1 1\n1\n1\n1 1 1', fft: '2 2\n1 1\n1 2',
        lights: '6 2 3 5', stairs: '2 2', halves: '2 5\n1 9',
    };
    for (const { Learn: { visual } } of [en, vi]) {
        for (const algo of TABLE_ALGOS) {
            expect(visual[algo]).toBeTruthy();
            expect(visual.format[algo]).toBeTruthy();
            const { container, unmount } = show(algo, samples[algo]);
            for (const item of container.querySelectorAll('li')) {
                const state = item.textContent!.split('.')[3];
                expect((visual.legend[algo] as Record<string, string>)[state]).toBeTruthy();
            }
            unmount();
        }
    }
});

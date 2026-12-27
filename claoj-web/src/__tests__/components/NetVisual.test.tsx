import { fireEvent, render, screen } from '@testing-library/react';
import NetVisual from '@/components/lessons/NetVisual';
import { NET_ALGOS, parseNet, type NetAlgo } from '@/lib/netSteps';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const show = (algo: NetAlgo, text: string) => render(<NetVisual algo={algo} text={text} input={parseNet(algo, text)!} />);
const toEnd = () => {
    const slider = screen.getByRole('slider') as HTMLInputElement;
    fireEvent.change(slider, { target: { value: slider.max } });
};

it('runs on the reader\'s own data, and keeps the drawing when it is wrong', () => {
    show('euler', '2\n1 2\n2 3');
    toEnd();
    expect(screen.getByText('Kết quả: 3 2 1')).toBeInTheDocument();
    const box = screen.getByRole('textbox');
    fireEvent.change(box, { target: { value: '2\n1 2' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.euler');
    expect(screen.getByText('Kết quả: 3 2 1')).toBeInTheDocument();
    fireEvent.change(box, { target: { value: '1\n4 4' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    toEnd();
    expect(screen.getByText('Kết quả: 4 4')).toBeInTheDocument();
});

it('draws a loop, and two edges between the same vertices apart', () => {
    const { container } = show('euler', '3\n1 1\n1 2\n1 2');
    expect(container.querySelectorAll('svg circle[fill="none"]')).toHaveLength(1);
    const [a, b] = [...container.querySelectorAll('svg line')].map((l) => Number(l.getAttribute('y1')));
    expect(Math.abs(a - b)).toBeCloseTo(16);
    expect(container.innerHTML).not.toContain('NaN');
});

it('has a title, a format and every legend in both languages', () => {
    const samples: Record<NetAlgo, string> = { scc: '2 1\n1 2', bridge: '2 1\n1 2', matching: '1 1 1\n1 1', flow: '1 1 1\n1\n1\n1 1', euler: '1\n1 2', twosat: '1 1\nsang 1 1', truck: '2 1 5\n1 2 3 4' };
    for (const { Learn: { visual } } of [en, vi]) {
        for (const algo of NET_ALGOS) {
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

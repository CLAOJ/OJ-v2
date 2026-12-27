import { fireEvent, render, screen } from '@testing-library/react';
import TreeVisual from '@/components/lessons/TreeVisual';
import { parseTree, TREE_ALGOS, type TreeAlgo } from '@/lib/treeSteps';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const show = (algo: TreeAlgo, text: string) => render(<TreeVisual algo={algo} text={text} input={parseTree(algo, text)!} />);
const toEnd = () => {
    const slider = screen.getByRole('slider') as HTMLInputElement;
    fireEvent.change(slider, { target: { value: slider.max } });
};

it('runs on the reader\'s own data, and keeps the drawing when it is wrong', () => {
    show('trie', '2\nan\nanh');
    toEnd();
    expect(screen.getByText('In ra: 2, 3')).toBeInTheDocument();
    const box = screen.getByRole('textbox');
    fireEvent.change(box, { target: { value: '2\nan' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.trie');
    expect(screen.getByText('In ra: 2, 3')).toBeInTheDocument();
    fireEvent.change(box, { target: { value: '2\nan\nbo' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    toEnd();
    expect(screen.getByText('In ra: 1, 1')).toBeInTheDocument();
});

it('has a title, a format and every legend in both languages', () => {
    const samples: Record<TreeAlgo, string> = { heap: '3 0', fenwick: '2 1\n1 1 5', segment: '2 1\n1 2\n2 1 2', lca: '2 1\n1 2\n1 2', trie: '1\nan', treap: '1\n1 0 5', party: '1\n5', reroot: '2\n1 2', inout: '2\n1', lazy: '2 1\n2 1 1', choose: '2', crowd: '1\n1 2', hld: '1 1\n5\n2 1 1', centroid: '2 1\n1 2', aho: '1\na\na', persist: '1 1\n5\n1 1 5' };
    for (const { Learn: { visual } } of [en, vi]) {
        for (const algo of TREE_ALGOS) {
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

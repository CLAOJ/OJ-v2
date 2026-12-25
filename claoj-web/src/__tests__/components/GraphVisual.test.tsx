import { fireEvent, render, screen, within } from '@testing-library/react';
import GraphVisual from '@/components/lessons/GraphVisual';
import GridVisual from '@/components/lessons/GridVisual';

const slider = () => screen.getByRole('slider') as HTMLInputElement;
const toEnd = () => fireEvent.change(slider(), { target: { value: slider().max } });

describe('GraphVisual', () => {
    const input = { n: 4, rows: [[1, 2, 10], [1, 3, 2], [3, 2, 3], [2, 4, 4]] };

    it('starts over from the vertex the reader picks, by mouse or key', () => {
        render(<GraphVisual algo="dijkstra" input={input} />);
        toEnd();
        expect(screen.getByText(/khoảng cách ngắn nhất từ 1/)).toBeInTheDocument();
        const vertices = screen.getAllByRole('button', { name: 'visual.startAt' });
        expect(vertices).toHaveLength(4);
        fireEvent.click(vertices[3]);
        expect(slider().value).toBe('0');
        toEnd();
        expect(screen.getByText(/khoảng cách ngắn nhất từ 4/)).toBeInTheDocument();
        fireEvent.keyDown(vertices[1], { key: 'Enter' });
        toEnd();
        expect(screen.getByText(/khoảng cách ngắn nhất từ 2/)).toBeInTheDocument();
    });

    it('takes a pasted sample and keeps the drawing when it is wrong', () => {
        render(<GraphVisual algo="dijkstra" input={input} />);
        const box = screen.getByRole('textbox') as HTMLTextAreaElement;
        expect(box.value).toBe('4 4\n1 2 10\n1 3 2\n3 2 3\n2 4 4');
        fireEvent.change(box, { target: { value: '3 1\n1 2' } });
        fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
        expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.weighted');
        expect(screen.getAllByRole('button', { name: 'visual.startAt' })).toHaveLength(4);
        fireEvent.change(box, { target: { value: '2 1\n1 2 7' } });
        fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
        expect(screen.queryByRole('alert')).toBeNull();
        expect(screen.getAllByRole('button', { name: 'visual.startAt' })).toHaveLength(2);
    });

    it('has no start to pick for Kruskal', () => {
        render(<GraphVisual algo="kruskal" input={input} />);
        expect(screen.queryByRole('button', { name: 'visual.startAt' })).toBeNull();
        toEnd();
        expect(screen.getByText(/tổng là 9\./)).toBeInTheDocument();
    });
});

it('GridVisual plants a wall where the reader clicks, but not on the start or home', () => {
    render(<GridVisual rows={['..', '..']} />);
    const cells = () => within(screen.getByRole('group')).getAllByRole('button', { name: /visual\.(cell|home)/ });
    expect(cells()[0]).toBeDisabled();
    expect(cells()[3]).toBeDisabled();
    toEnd();
    expect(screen.getByText(/sau 2 bước/)).toBeInTheDocument();
    fireEvent.click(cells()[1]);
    expect(cells()[1]).toHaveAttribute('aria-pressed', 'true');
    expect(slider().value).toBe('0');
    fireEvent.click(cells()[2]);
    toEnd();
    expect(screen.getByText(/Không về được nhà/)).toBeInTheDocument();
});

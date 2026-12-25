import { fireEvent, render, screen } from '@testing-library/react';
import { LinesVisual, ThreeLinesVisual } from '@/components/lessons/LinesVisual';
import { HullVisual, TurnVisual } from '@/components/lessons/PointsVisual';

const slider = () => screen.getByRole('slider') as HTMLInputElement;
const toEnd = () => fireEvent.change(slider(), { target: { value: slider().max } });
const square = [{ x: 0, y: 0 }, { x: 4, y: 0 }, { x: 4, y: 4 }, { x: 0, y: 4 }, { x: 2, y: 2 }];

it('TurnVisual follows a point moved with the arrow keys, and stops at the border', () => {
    render(<TurnVisual points={[{ x: 0, y: 0 }, { x: 2, y: 0 }, { x: 4, y: 0 }]} />);
    expect(screen.queryByRole('slider')).toBeNull();
    expect(screen.getByText(/thẳng hàng/)).toBeInTheDocument();
    const c = screen.getAllByRole('button', { name: 'visual.point' })[2];
    fireEvent.keyDown(c, { key: 'ArrowDown' });
    expect(screen.getByText(/thẳng hàng/)).toBeInTheDocument();
    fireEvent.keyDown(c, { key: 'ArrowUp' });
    expect(screen.getByText(/rẽ trái/)).toBeInTheDocument();
});

it('HullVisual keeps showing the finished hull while a point moves, and starts over otherwise', () => {
    render(<HullVisual points={square} />);
    toEnd();
    expect(screen.getByText(/chu vi 16\.00/)).toBeInTheDocument();
    const inner = screen.getAllByRole('button', { name: 'visual.point' })[4];
    for (let i = 0; i < 4; i++) fireEvent.keyDown(inner, { key: 'ArrowRight' });
    expect(screen.getByText(/Xong: bao lồi là A → B → E → C → D/)).toBeInTheDocument();
    expect(slider().value).toBe(slider().max);
    fireEvent.click(screen.getByRole('button', { name: 'visual.previous' }));
    fireEvent.keyDown(inner, { key: 'ArrowLeft' });
    expect(slider().value).toBe('0');
});

it('ThreeLinesVisual finds B useless once it is too high', () => {
    render(<ThreeLinesVisual lines={[{ k: 3, b: 2 }, { k: 1, b: 8 }, { k: 0, b: 15 }]} />);
    expect(screen.getByText(/Đường B thấp nhất với x từ 3 đến 7/)).toBeInTheDocument();
    const b = screen.getAllByRole('button', { name: 'visual.line' })[1];
    for (let i = 0; i < 4; i++) fireEvent.keyDown(b, { key: 'ArrowUp' });
    expect(screen.getByText(/Đường B vô ích/)).toBeInTheDocument();
});

it.each([['cht', '4\n0 5 10\n3 4 6\n5 15 2\n10 0 1', /76 đồng/], ['lichao', '4\n0 5 6\n3 4 10\n5 15 2\n10 0 8', /60 đồng/]] as const)('LinesVisual runs %s on the sample of its lesson', (algo, sample, answer) => {
    render(<LinesVisual algo={algo} stations={[{ x: 0, t: 1, p: 2 }, { x: 1, t: 1, p: 1 }]} />);
    fireEvent.change(screen.getByRole('textbox'), { target: { value: sample } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    toEnd();
    expect(screen.getByText(answer)).toBeInTheDocument();
});

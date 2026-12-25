import { useState } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { ProblemsSection } from '@/components/admin/contest-form/ProblemsSection';
import type { ContestProblemInput } from '@/types';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/lib/adminSearch', () => ({ searchProblems: jest.fn() }));
jest.mock('@/components/admin/EntityPicker', () => ({
    EntityPicker: ({ value, onChange }: { value: number[]; onChange: (ids: number[], o?: object) => void }) => (
        <button onClick={() => onChange([...value, 9], { id: 9, label: 'new' })}>add</button>
    ),
}));

let rows: ContestProblemInput[];
function Harness() {
    const [problems, setProblems] = useState<ContestProblemInput[]>([
        { problem_id: 1, points: 100, partial: false },
        { problem_id: 2, points: 100 },
        { problem_id: 3, points: 100 },
    ]);
    const [pretestsOnly, setPretestsOnly] = useState(false);
    return <ProblemsSection pretestsOnly={pretestsOnly} onPretestsOnlyChange={setPretestsOnly} problems={problems} onChange={next => { rows = next; setProblems(next); }} />;
}

test('reorders, edits, clears, adds and removes problems', () => {
    render(<Harness />);
    const order = () => screen.getAllByLabelText('contestForm.problemMoveLabel');
    const points = () => screen.getAllByLabelText('contestForm.problemPointsLabel');
    const limits = () => screen.getAllByLabelText('contestForm.problemMaxSubmissionsLabel');

    fireEvent.keyDown(order()[2], { key: 'ArrowUp' });
    fireEvent.keyDown(order()[1], { key: 'ArrowUp' });
    fireEvent.keyDown(order()[0], { key: 'ArrowUp' });
    expect(rows.map(r => r.problem_id)).toEqual([3, 1, 2]);
    fireEvent.keyDown(order()[0], { key: 'ArrowDown' });
    expect(rows.map(r => r.problem_id)).toEqual([1, 3, 2]);

    fireEvent.change(points()[0], { target: { value: '250' } });
    fireEvent.change(limits()[0], { target: { value: '5' } });
    expect(rows[0]).toEqual({ problem_id: 1, points: 250, partial: false, max_submissions: 5 });
    fireEvent.change(limits()[0], { target: { value: '' } });
    expect(rows[0].max_submissions).toBeUndefined();

    fireEvent.click(screen.getByText('add'));
    expect(rows[3]).toEqual({ problem_id: 9, points: 100 });
    expect(screen.getByText('new')).toBeTruthy();
    fireEvent.click(screen.getAllByLabelText('picker.remove')[0]);
    expect(rows.map(r => r.problem_id)).toEqual([3, 2, 9]);
});

test('marking a problem as pretest-only turns the contest switch on', () => {
    render(<Harness />);
    const boxes = () => screen.getAllByLabelText<HTMLInputElement>('contestForm.problemPretestLabel');
    expect(screen.queryByText('contestForm.problemPretestHint')).toBeNull();
    fireEvent.click(boxes()[1]);
    // Harness only shows a ticked box when the contest-wide switch is on too.
    expect(boxes().map(b => b.checked)).toEqual([false, true, false]);
    expect(rows[1].is_pretested).toBe(true);
    expect(screen.getByText('contestForm.problemPretestHint')).toBeTruthy();
    fireEvent.click(boxes()[1]);
    expect(rows[1].is_pretested).toBe(false);
});

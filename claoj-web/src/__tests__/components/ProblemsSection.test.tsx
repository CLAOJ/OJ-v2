import { useState } from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { ProblemsSection } from '@/components/admin/contest-form/ProblemsSection';
import { searchProblems } from '@/lib/adminSearch';
import type { ContestProblemInput } from '@/types';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key }));
jest.mock('@/lib/adminSearch', () => ({ searchProblems: jest.fn() }));
const mockList = jest.fn();
const mockDetail = jest.fn();
jest.mock('@/lib/exams', () => ({ examApi: { list: (q: string) => mockList(q), detail: (slug: string) => mockDetail(slug) } }));
interface Option { id: number; label: string; tag?: string }
let picker: { search: (term: string) => Promise<Option[]>; onChange: (ids: number[], o?: object) => void };
jest.mock('@/components/admin/EntityPicker', () => ({
    EntityPicker: (props: { value: number[]; search: (term: string) => Promise<Option[]>; onChange: (ids: number[], o?: object) => void }) => {
        picker = props;
        return <button onClick={() => props.onChange([...props.value, 9], { id: 9, label: 'new' })}>add</button>;
    },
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

describe('a whole exam', () => {
    const found = async (term: string) => {
        jest.mocked(searchProblems).mockResolvedValue([{ id: 5, label: 'hsg-a' }, { id: 6, label: 'hsg' }]);
        mockList.mockResolvedValue({ data: { data: [{ slug: 'hsg', name: 'HSG 2026', problem_count: 3 }] } });
        return picker.search(term);
    };
    const pick = async () => {
        const exam = (await found('hsg')).find(o => o.tag);
        await act(async () => { picker.onChange([], exam); });
    };

    test('is found with the problems, after the code that was typed', async () => {
        render(<Harness />);
        const options = await found('HSG');
        expect(options.map(o => [o.label, o.tag])).toEqual([['hsg', undefined], ['HSG 2026', 'contestForm.examTag'], ['hsg-a', undefined]]);
        mockList.mockRejectedValue(new Error());
        expect(await picker.search('x')).toHaveLength(2);
    });

    test('adds what is missing with its scores, marks it, and can be undone', async () => {
        render(<Harness />);
        mockDetail.mockResolvedValue({ data: { problems: [{ id: 21, code: 'a', name: 'A', max_score: 300 }, { id: 2, code: 'b', name: 'B', max_score: 5 }, { id: 20, code: 'c', name: 'C', max_score: null }] } });
        await pick();
        expect(mockDetail).toHaveBeenCalledWith('hsg');
        expect(rows).toEqual([{ problem_id: 1, points: 100, partial: false }, { problem_id: 2, points: 100 }, { problem_id: 3, points: 100 },
            { problem_id: 21, points: 300 }, { problem_id: 20, points: 100 }]);
        expect(screen.getAllByText('contestForm.fromExam')).toHaveLength(2);
        expect(screen.getByText(/contestForm.examAlready/)).toBeTruthy();
        fireEvent.click(screen.getByText('contestForm.examUndo'));
        expect(rows.map(r => r.problem_id)).toEqual([1, 2, 3]);
        expect(screen.queryByText(/contestForm.examAdded/)).toBeNull();
    });

    test('changes nothing when it cannot be loaded', async () => {
        render(<Harness />);
        mockDetail.mockRejectedValue(new Error());
        await pick();
        expect(screen.getAllByLabelText('contestForm.problemMoveLabel')).toHaveLength(3);
        expect(screen.queryByText(/contestForm.examAdded/)).toBeNull();
    });
});

test('delayed results hide the pretest marks and keep them', () => {
    render(<ProblemsSection pretestsHidden pretestsOnly onPretestsOnlyChange={jest.fn()} problems={[{ problem_id: 1, points: 1, is_pretested: true }]} onChange={jest.fn()} />);
    expect(screen.queryByLabelText('contestForm.problemPretestLabel')).toBeNull();
    expect(screen.queryByText('contestForm.problemPretestHint')).toBeNull();
});

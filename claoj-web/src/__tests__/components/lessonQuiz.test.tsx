import { fireEvent, render, screen } from '@testing-library/react';
import Quiz from '@/components/lessons/Quiz';
import vi from '@/i18n/vi.json';

jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: { content: string }) => <span>{content}</span> }));
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, values: Record<string, unknown> = {}) =>
        ((vi.Learn as unknown as Record<string, string>)[key] ?? key).replace(/{(\w+)}/g, (_, name) => String(values[name])),
}));

const press = (name: string | RegExp) => fireEvent.click(screen.getByRole('button', { name }));

it('explains each answer, counts the first pick only, and starts over', () => {
    render(<Quiz questions={[
        { question: 'Q1', options: ['a', 'b'], answer: 1, explanation: 'why1' },
        { question: 'Q2', options: ['c', 'd'], answer: 0, explanation: 'why2' },
    ]} />);
    expect(screen.getByText('Câu 1/2')).toBeInTheDocument();
    expect(screen.queryByText('why1')).toBeNull();

    press('a');
    expect(screen.getByRole('button', { name: /^a.*Sai/ })).toHaveAttribute('aria-disabled', 'true');
    press(/^b.*Đúng/); // too late
    expect(screen.getByText('why1')).toBeInTheDocument();
    press('Câu tiếp theo');
    expect(screen.getByText('Câu 2/2')).toHaveFocus();
    expect(screen.queryByText('why1')).toBeNull();

    press('c');
    press('Xem kết quả');
    expect(screen.getByText('Bạn trả lời đúng 1/2 câu')).toBeInTheDocument();
    press('Làm lại');
    press('b');
    press('Câu tiếp theo');
    press('c');
    press('Xem kết quả');
    expect(screen.getByText('Bạn trả lời đúng 2/2 câu')).toBeInTheDocument();
});

it('shows a C++/Python pair in a question as tabs', () => {
    render(<Quiz questions={[{ question: 'Q\n```cpp\nc1\n```\n```python\np1\n```', options: ['a', 'b'], answer: 0, explanation: 'why' }]} />);
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual(['C++', 'Python']);
});

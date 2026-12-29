import { render, screen, fireEvent, act } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ContestClarificationList } from '@/components/contests/ClarificationList';
import api from '@/lib/api';

jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn() },
}));

const apiGet = api.get as jest.Mock;
const apiPost = api.post as jest.Mock;

function renderList() {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={qc}>
            <ContestClarificationList contestKey="c1" isAdmin />
        </QueryClientProvider>,
    );
}

const clarifications = [
    { id: 11, question: 'First question?', is_answered: false, create_time: '2026-01-01T00:00:00Z' },
    { id: 22, question: 'Second question?', is_answered: false, create_time: '2026-01-02T00:00:00Z' },
];

// Each clarification is a disclosure button; the question itself only renders
// once the row is open, so open them by position.
const openQuestion = async (index: number) => {
    await screen.findAllByRole('button');
    const rows = document.querySelectorAll<HTMLButtonElement>('button[aria-expanded]');
    fireEvent.click(rows[index]);
};

beforeEach(() => {
    jest.clearAllMocks();
    apiGet.mockResolvedValue({ data: { results: clarifications } });
    apiPost.mockResolvedValue({ data: {} });
});

describe('contest clarification answer drafts', () => {
    it('keeps a draft with its own clarification', async () => {
        renderList();

        await openQuestion(0);
        const firstAnswer = screen.getByLabelText('answer_clarification', { selector: 'textarea' });
        fireEvent.change(firstAnswer, { target: { value: 'Answer for the first' } });

        // Expanding the second question must not show the first draft.
        await openQuestion(1);
        const secondAnswer = screen.getByLabelText('answer_clarification', { selector: 'textarea' });
        expect(secondAnswer).toHaveValue('');
        fireEvent.change(secondAnswer, { target: { value: 'Answer for the second' } });

        // ...and the first draft is still there when we come back to it.
        await openQuestion(0);
        expect(screen.getByLabelText('answer_clarification', { selector: 'textarea' }))
            .toHaveValue('Answer for the first');
    });

    it('keeps the public flag per clarification', async () => {
        renderList();

        await openQuestion(0);
        const firstPublic = screen.getByLabelText('make_public', { selector: 'input' });
        expect(firstPublic).toBeChecked();
        fireEvent.click(firstPublic);

        await openQuestion(1);
        expect(screen.getByLabelText('make_public', { selector: 'input' })).toBeChecked();

        await openQuestion(0);
        expect(screen.getByLabelText('make_public', { selector: 'input' })).not.toBeChecked();
    });

    it('submits the draft that belongs to the question and clears only that one', async () => {
        renderList();

        await openQuestion(0);
        fireEvent.change(screen.getByLabelText('answer_clarification', { selector: 'textarea' }), {
            target: { value: 'First answer' },
        });
        fireEvent.click(screen.getByLabelText('make_public', { selector: 'input' }));

        await openQuestion(1);
        fireEvent.change(screen.getByLabelText('answer_clarification', { selector: 'textarea' }), {
            target: { value: 'Second answer' },
        });

        await openQuestion(0);
        await act(async () => {
            fireEvent.click(screen.getByRole('button', { name: 'submit_answer' }));
        });

        expect(apiPost).toHaveBeenCalledWith('/contest/c1/clarification/11/answer', {
            answer: 'First answer',
            is_public: false,
        });
    });
});

describe('for contestants', () => {
    const show = (canCreate: boolean) => render(
        <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
            <ContestClarificationList contestKey="c1" canCreate={canCreate} />
        </QueryClientProvider>,
    );

    it('shows questions and answers without opening them, and who alone sees one', async () => {
        apiGet.mockResolvedValue({ data: { results: [
            { ...clarifications[0], is_answered: true, answer: 'Yes', is_public: false, author: 'me' },
            { ...clarifications[1], is_answered: true, answer: 'No', is_public: true, author: '' },
        ] } });
        show(false);
        expect(await screen.findByText('First question?')).toBeInTheDocument();
        expect(screen.getByText('No')).toBeInTheDocument();
        expect(screen.getAllByText('privateAnswer')).toHaveLength(1);
        expect(screen.getAllByText('authored_by')).toHaveLength(1);
        expect(screen.queryByText('answer_clarification')).toBeNull();
        expect(screen.queryByRole('button', { name: 'ask_clarification' })).toBeNull();
        expect(screen.getByText('askWhen')).toBeInTheDocument();
    });

    it('sends a question', async () => {
        show(true);
        fireEvent.click(await screen.findByRole('button', { name: 'ask_clarification' }));
        fireEvent.change(screen.getByLabelText('new_clarification_question'), { target: { value: ' Is n > 0? ' } });
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'submit_question' })); });
        expect(apiPost).toHaveBeenCalledWith('/contest/c1/clarifications', { question: 'Is n > 0?' });
        expect(screen.queryByLabelText('new_clarification_question')).toBeNull();
    });
});

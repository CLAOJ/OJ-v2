import { fireEvent, render, screen } from '@testing-library/react';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import ContributionBreakdown from '@/components/profile/ContributionBreakdown';
import type { ContributionBreakdown as Breakdown } from '@/types';

let mockTexts: Record<string, string>;
jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => mockTexts[key] ?? `missing:${key}` }));

const none = { count: 0, points: 0 };
const empty: Breakdown = {
    problems: none, contests: none, editorials: none, suggestions: none, exams: none, tickets: none, comments: none, blogs: none,
};
const some: Breakdown = { ...empty, tickets: { count: 1, points: 10 }, problems: { count: 3, points: 45 }, exams: { count: 3, points: 15 }, comments: { count: 12, points: -4 } };

const open = (breakdown: Breakdown, total: number) => {
    render(<ContributionBreakdown breakdown={breakdown} total={total} />);
    fireEvent.click(screen.getByRole('button'));
};

describe.each([['en', en.Users], ['vi', vi.Users]])('ContributionBreakdown (%s)', (_, texts) => {
    beforeEach(() => { mockTexts = texts as unknown as Record<string, string>; });

    it('lists the sources with something in them, most points first', () => {
        open(some, 66);
        expect(screen.getAllByRole('row').slice(1).map((r) => r.textContent)).toEqual([
            `${mockTexts.contributionProblems}345`,
            `${mockTexts.contributionExams}315`,
            `${mockTexts.contributionTickets}110`,
            `${mockTexts.contributionComments}12−4`,
        ]);
        expect(screen.queryByText(/missing:/)).toBeNull();
    });

    it('explains how to earn points when there are none', () => {
        open(empty, 0);
        expect(screen.getByText(mockTexts.contributionEmpty)).toBeInTheDocument();
        expect(screen.queryByRole('table')).toBeNull();
    });
});

it('shows the total before it is opened, with a minus sign when negative', () => {
    mockTexts = en.Users as unknown as Record<string, string>;
    render(<ContributionBreakdown breakdown={some} total={-4} />);
    expect(screen.getByRole('button')).toHaveTextContent('−4');
    expect(screen.getByRole('button')).toHaveAttribute('aria-expanded', 'false');
    expect(screen.queryByRole('table')).toBeNull();
});

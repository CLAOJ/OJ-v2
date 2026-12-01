import { render, screen, fireEvent } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { NextIntlClientProvider } from 'next-intl';
import { JudgeRoutingFields, JudgeRouting, judgeRoutingPayload } from '@/components/admin/JudgeRoutingFields';

jest.mock('@/lib/adminSearch', () => ({ searchContests: jest.fn(async () => []) }));

function renderFields(value: JudgeRouting) {
    const onChange = jest.fn();
    render(
        <NextIntlClientProvider locale="en" messages={{}} onError={() => {}} getMessageFallback={({ key }) => key}>
            <QueryClientProvider client={new QueryClient()}>
                <JudgeRoutingFields idPrefix="r" value={value} onChange={onChange} />
            </QueryClientProvider>
        </NextIntlClientProvider>
    );
    return onChange;
}

const base: JudgeRouting = { normal: true, contest: false, new_contests: false, contest_ids: [] };

describe('JudgeRoutingFields', () => {
    it('shows the contest picker only when Contest is ticked', () => {
        renderFields(base);
        expect(screen.queryByLabelText('judgeDetail.routingNewContests')).not.toBeInTheDocument();
    });

    it('ticking Contest reports it, and the contest options appear', () => {
        const onChange = renderFields(base);
        fireEvent.click(document.getElementById('r-contest')!);
        expect(onChange).toHaveBeenCalledWith({ ...base, contest: true });
    });

    it('warns when the judge would grade nothing', () => {
        renderFields({ ...base, normal: false, contest: true });
        expect(screen.getByRole('status')).toHaveTextContent('judgeDetail.routingIdle');
        expect(screen.getByLabelText('judgeDetail.routingNewContests')).toBeInTheDocument();
    });
});

describe('judgeRoutingPayload', () => {
    it('unticking Contest clears the contests and the new-contest flag', () => {
        expect(judgeRoutingPayload({ normal: false, contest: false, new_contests: true, contest_ids: [3] }))
            .toEqual({ normal: false, new_contests: false, contest_ids: [] });
        expect(judgeRoutingPayload({ normal: false, contest: true, new_contests: true, contest_ids: [3] }))
            .toEqual({ normal: false, new_contests: true, contest_ids: [3] });
    });
});

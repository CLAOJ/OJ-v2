import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminProblemApi } from '@/lib/adminApi';
import { CloneProblemModal } from '@/components/admin/CloneProblemModal';

jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { has: () => true }) }));
jest.mock('@/navigation', () => ({ useRouter: jest.fn() }));
jest.mock('@/lib/adminApi', () => ({ adminProblemApi: { clone: jest.fn() } }));
const clone = adminProblemApi.clone as jest.Mock;

const send = async (refusal: object) => {
    clone.mockRejectedValue({ response: { data: refusal } });
    const onOpenChange = jest.fn();
    render(<QueryClientProvider client={new QueryClient()}><CloneProblemModal open onOpenChange={onOpenChange} problemCode="a" problemName="A" /></QueryClientProvider>);
    const [code, name] = [screen.getByLabelText('problems.newCodeLabel'), screen.getByLabelText('problems.newNameLabel')];
    fireEvent.change(code, { target: { value: 'b' } });
    fireEvent.change(name, { target: { value: 'B' } });
    await act(async () => { fireEvent.submit(code.closest('form')!); });
    await screen.findByRole('alert');
    return { code, name, onOpenChange };
};

it('keeps the dialog open with the refusal at the code until it is changed', async () => {
    const { code, name, onOpenChange } = await send({ code: 'code_taken', field: 'code', error: 'x' });
    expect(code).toHaveAccessibleDescription('refusals.code_taken');
    expect(name).toHaveValue('B');
    expect(onOpenChange).not.toHaveBeenCalled();
    fireEvent.change(code, { target: { value: 'c' } });
    await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
});

it('shows a refusal without a field in the dialog', async () => {
    await send({ error: 'the source problem is gone' });
    expect(screen.getByRole('alert')).toHaveTextContent('the source problem is gone');
});

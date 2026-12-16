import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { EntityPicker, EntityOption } from '@/components/admin/EntityPicker';
import { Dialog, DialogHeader, DialogTitle } from '@/components/ui/Dialog';

function renderPicker(props: Partial<React.ComponentProps<typeof EntityPicker>> = {}) {
    const onChange = jest.fn();
    const search = jest.fn(async (term: string): Promise<EntityOption[]> =>
        [{ id: 7, label: `${term}-match`, detail: 'Seven' }]);
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={client}>
            <EntityPicker
                id="authors"
                label="Authors"
                value={[4]}
                onChange={onChange}
                search={search}
                queryKey="users"
                initialOptions={[{ id: 4, label: 'alice' }]}
                {...props}
            />
        </QueryClientProvider>
    );
    return { onChange, search };
}

describe('EntityPicker', () => {
    it('shows labels for preselected ids', () => {
        renderPicker();
        expect(screen.getByText('alice')).toBeInTheDocument();
    });

    it('searches after typing and adds the clicked option', async () => {
        const { onChange, search } = renderPicker();
        fireEvent.change(screen.getByRole('combobox'), { target: { value: 'bo' } });
        const option = await screen.findByRole('option', { name: /bo-match/ });
        expect(search).toHaveBeenCalledWith('bo');
        fireEvent.click(option);
        expect(onChange).toHaveBeenCalledWith([4, 7], { id: 7, label: 'bo-match', detail: 'Seven' });
    });

    it('removes a chip', () => {
        const { onChange } = renderPicker();
        const remove = screen.getByRole('button', { name: 'picker.remove' });
        // Phones: padding + a matching negative margin, so the 40px hit area
        // does not make the chip taller.
        expect(remove.className).toContain('max-sm:p-2');
        expect(remove.className).toContain('max-sm:-m-2');
        fireEvent.click(remove);
        expect(onChange).toHaveBeenCalledWith([]);
    });

    it('offers no remove button when not clearable', () => {
        renderPicker({ single: true, clearable: false });
        expect(screen.getByText('alice')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'picker.remove' })).not.toBeInTheDocument();
    });

    it('does not search for an empty term', async () => {
        const { search } = renderPicker();
        fireEvent.change(screen.getByRole('combobox'), { target: { value: '   ' } });
        await waitFor(() => expect(search).not.toHaveBeenCalled());
    });
});

describe('EntityPicker inside a dialog', () => {
    const search = jest.fn(async (term: string): Promise<EntityOption[]> =>
        [{ id: 7, label: `${term}-match`, detail: 'Seven' }]);

    const renderInDialog = () => {
        const onOpenChange = jest.fn();
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        render(
            <QueryClientProvider client={client}>
                <Dialog open={true} onOpenChange={onOpenChange}>
                    <DialogHeader><DialogTitle>Contest form</DialogTitle></DialogHeader>
                    <EntityPicker
                        id="authors"
                        label="Authors"
                        value={[]}
                        onChange={() => {}}
                        search={search}
                        queryKey="users"
                    />
                </Dialog>
            </QueryClientProvider>
        );
        return { onOpenChange, input: screen.getByRole('combobox') };
    };

    it('Escape closes the popup and leaves the parent dialog open', async () => {
        const { onOpenChange, input } = renderInDialog();

        fireEvent.change(input, { target: { value: 'bo' } });
        await screen.findByRole('option', { name: /bo-match/ });

        // The popup took the key, so it must not reach the dialog behind it.
        fireEvent.keyDown(input, { key: 'Escape' });

        expect(screen.queryByRole('option')).not.toBeInTheDocument();
        expect(screen.getByRole('dialog')).toBeInTheDocument();
        expect(onOpenChange).not.toHaveBeenCalled();
    });

    it('Escape with no popup on screen still reaches the dialog', async () => {
        const { onOpenChange, input } = renderInDialog();

        fireEvent.keyDown(input, { key: 'Escape' });

        expect(onOpenChange).toHaveBeenCalledWith(false);
    });
});

import { renderHook, act } from '@testing-library/react';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { useSeededDraft } from '@/hooks/useSeededDraft';

describe('useLatestRequest', () => {
    it('retires an older request as soon as a newer one starts', () => {
        const { result } = renderHook(() => useLatestRequest());

        const first = result.current();
        expect(first()).toBe(true);

        const second = result.current();
        // The slower, earlier filter/page answered last: it must not write.
        expect(first()).toBe(false);
        expect(second()).toBe(true);
    });

    it('keeps the newest request valid until the next one starts', () => {
        const { result } = renderHook(() => useLatestRequest());
        const only = result.current();
        expect(only()).toBe(true);
        expect(only()).toBe(true);
    });
});

describe('useSeededDraft', () => {
    const renderDraft = (key: string | null, server: string | undefined) =>
        renderHook((props: { key: string | null; server: string | undefined }) =>
            useSeededDraft<string>(props.key, props.server), { initialProps: { key, server } });

    it('seeds from the server value once', () => {
        const { result } = renderDraft('7', 'staff note');
        expect(result.current.value).toBe('staff note');
    });

    it('keeps a dirty draft when the same record is refetched', () => {
        const { result, rerender } = renderDraft('7', 'staff note');

        act(() => result.current.setValue('my unsaved edit'));
        // Replying / toggling status / assigning invalidates the ticket query.
        rerender({ key: '7', server: 'staff note' });
        expect(result.current.value).toBe('my unsaved edit');

        rerender({ key: '7', server: '' });
        expect(result.current.value).toBe('my unsaved edit');
    });

    it('re-seeds when another record loads', () => {
        const { result, rerender } = renderDraft('7', 'note 7');
        act(() => result.current.setValue('dirty'));

        rerender({ key: '9', server: 'note 9' });
        expect(result.current.value).toBe('note 9');
    });

    it('does not seed from a record that has not loaded yet', () => {
        const { result, rerender } = renderDraft('7', undefined);
        expect(result.current.value).toBeNull();

        rerender({ key: '7', server: 'note 7' });
        expect(result.current.value).toBe('note 7');
    });

    it('tracks the seeded baseline so an untouched draft stays recognisable', () => {
        const { result, rerender } = renderDraft('7', 'note 7');
        expect(result.current.seeded).toBe('note 7');

        act(() => result.current.setValue('my edit'));
        // Editing does not move the baseline: the draft is dirty.
        expect(result.current.seeded).toBe('note 7');

        rerender({ key: '7', server: 'note 7' });
        expect(result.current.seeded).toBe('note 7');

        // A saved value becomes the new baseline: the draft is clean again.
        act(() => result.current.commit('my edit'));
        expect(result.current.value).toBe('my edit');
        expect(result.current.seeded).toBe('my edit');
    });

    it('takes the saved value so a later refetch agrees with it', () => {
        const { result, rerender } = renderDraft('7', 'old');
        act(() => result.current.setValue('saved note'));
        // The mutation writes the draft back through setValue...
        act(() => result.current.setValue('saved note'));
        expect(result.current.value).toBe('saved note');

        rerender({ key: '7', server: 'saved note' });
        expect(result.current.value).toBe('saved note');
    });
});

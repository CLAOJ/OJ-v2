import { useEffect } from 'react';
import { render, screen, fireEvent, act } from '@testing-library/react';
import { useSeededDraft } from '@/hooks/useSeededDraft';

// The hook's commit is called from a mutation's onSuccess, outside render;
// capture the latest one the way a caller's closure would hold it.
const commitRef: { current: (value: string) => void } = { current: () => {} };

function NotesHarness({ notes }: { notes: string }) {
    const draft = useSeededDraft<string>('ticket-1', notes);
    useEffect(() => {
        commitRef.current = draft.commit;
    });
    return (
        <div>
            <input
                aria-label="notes"
                value={draft.value ?? ''}
                onChange={(e) => draft.setValue(e.target.value)}
            />
            <span data-testid="seeded">{draft.seeded ?? ''}</span>
        </div>
    );
}

describe('useSeededDraft.commit', () => {
    it('keeps text typed while the save was in flight', () => {
        render(<NotesHarness notes="first" />);
        const notes = screen.getByLabelText('notes');
        expect(notes).toHaveValue('first');

        // The admin types, clicks Save (the request snapshots "first draft"),
        // and keeps typing before the response arrives.
        fireEvent.change(notes, { target: { value: 'first draft' } });
        act(() => commitRef.current('first draft'));
        fireEvent.change(notes, { target: { value: 'first draft and more' } });
        // The save resolves with what was actually sent.
        act(() => commitRef.current('first draft'));

        expect(screen.getByLabelText('notes')).toHaveValue('first draft and more');
        // Still dirty: the draft no longer matches the saved baseline, so the
        // ticket's blur-save will send the newer text.
        expect(screen.getByTestId('seeded')).toHaveTextContent('first draft');
    });

    it('leaves a draft that matches the saved value clean', () => {
        render(<NotesHarness notes="first" />);
        const notes = screen.getByLabelText('notes');

        fireEvent.change(notes, { target: { value: 'saved text' } });
        act(() => commitRef.current('saved text'));

        // value === seeded: the caller's dirty check treats it as pristine.
        expect(screen.getByLabelText('notes')).toHaveValue('saved text');
        expect(screen.getByTestId('seeded')).toHaveTextContent('saved text');
    });

    it('does not re-seed a draft when the same record is refetched', () => {
        const { rerender } = render(<NotesHarness notes="first" />);
        fireEvent.change(screen.getByLabelText('notes'), { target: { value: 'unedited typing' } });

        rerender(<NotesHarness notes="changed on the server" />);

        expect(screen.getByLabelText('notes')).toHaveValue('unedited typing');
    });
});
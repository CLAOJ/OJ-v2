import { useCallback, useState, type SetStateAction } from 'react';

// Typing updates the copy used for autosave and submission. Only an external
// replacement (draft, resubmission or file) should start a new Monaco model.
export function useCodeDraft() {
    const [draft, setDraft] = useState({ value: '', revision: 0 });

    const replace = useCallback((next: SetStateAction<string>) => {
        setDraft(prev => {
            const value = typeof next === 'function' ? next(prev.value) : next;
            return value === prev.value ? prev : { value, revision: prev.revision + 1 };
        });
    }, []);

    const onChange = useCallback((value = '') => {
        setDraft(prev => ({ ...prev, value }));
    }, []);

    return { ...draft, replace, onChange };
}

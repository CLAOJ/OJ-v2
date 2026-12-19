import { renderHook, act } from '@testing-library/react';
import { useEditorTheme } from '@/hooks/useEditorTheme';

let resolvedTheme = 'dark';
jest.mock('next-themes', () => ({ useTheme: () => ({ resolvedTheme }) }));

describe('useEditorTheme', () => {
    beforeEach(() => {
        localStorage.clear();
        resolvedTheme = 'dark';
    });

    it('follows the site theme when nothing is picked', () => {
        const { result, rerender } = renderHook(() => useEditorTheme());
        expect(result.current.theme).toBe('auto');
        expect(result.current.dark).toBe(true);
        resolvedTheme = 'light';
        rerender();
        expect(result.current.dark).toBe(false);
    });

    it('keeps a picked theme in this browser and switches every editor at once', () => {
        const a = renderHook(() => useEditorTheme());
        const b = renderHook(() => useEditorTheme());
        act(() => a.result.current.setTheme('github'));
        expect(localStorage.getItem('claoj:editor-theme')).toBe('github');
        expect(b.result.current.theme).toBe('github');
        // A light editor theme stays light on the dark site.
        expect(b.result.current.dark).toBe(false);
    });

    it('treats an unknown stored value as unset', () => {
        localStorage.setItem('claoj:editor-theme', 'no-such-theme');
        const { result } = renderHook(() => useEditorTheme());
        expect(result.current.theme).toBe('auto');
    });
});

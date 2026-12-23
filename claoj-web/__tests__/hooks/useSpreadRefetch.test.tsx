import { act, renderHook } from '@testing-library/react';
import { REFETCH_MIN_MS, REFETCH_SPREAD_MS, useSpreadRefetch } from '@/hooks/useSpreadRefetch';

const MAX = REFETCH_MIN_MS + REFETCH_SPREAD_MS;

describe('useSpreadRefetch', () => {
    beforeEach(() => jest.useFakeTimers());
    afterEach(() => { jest.restoreAllMocks(); jest.useRealTimers(); });

    it('turns a burst into one refetch, never before the minimum delay', () => {
        jest.spyOn(Math, 'random').mockReturnValue(0);
        const refetch = jest.fn();
        const { result } = renderHook(() => useSpreadRefetch(refetch));
        act(() => { for (let i = 0; i < 20; i++) result.current(); });
        jest.advanceTimersByTime(REFETCH_MIN_MS - 1);
        expect(refetch).not.toHaveBeenCalled();
        jest.advanceTimersByTime(1);
        expect(refetch).toHaveBeenCalledTimes(1);
        jest.advanceTimersByTime(10 * MAX);
        expect(refetch).toHaveBeenCalledTimes(1);
    });

    it('refetches again when an event arrived just before the refetch', () => {
        jest.spyOn(Math, 'random').mockReturnValue(0);
        const refetch = jest.fn();
        const { result } = renderHook(() => useSpreadRefetch(refetch));
        act(() => result.current());
        jest.advanceTimersByTime(REFETCH_MIN_MS - 100);
        act(() => result.current());
        jest.advanceTimersByTime(100);
        expect(refetch).toHaveBeenCalledTimes(1);
        jest.advanceTimersByTime(REFETCH_MIN_MS);
        expect(refetch).toHaveBeenCalledTimes(2);
        jest.advanceTimersByTime(10 * MAX);
        expect(refetch).toHaveBeenCalledTimes(2);
    });

    it('does nothing after unmount', () => {
        const refetch = jest.fn();
        const { result, unmount } = renderHook(() => useSpreadRefetch(refetch));
        act(() => result.current());
        unmount();
        jest.advanceTimersByTime(10 * MAX);
        expect(refetch).not.toHaveBeenCalled();
    });
});

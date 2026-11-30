import { splitContests } from '@/lib/homeContests';
import type { Contest } from '@/types';

const now = Date.parse('2026-11-30T12:00:00Z');

function contest(key: string, start: string, end: string): Contest {
  return {
    key,
    name: key,
    start_time: start,
    end_time: end,
    is_rated: false,
    user_count: 0,
    is_joined: false,
  };
}

describe('splitContests', () => {
  it('separates running, future and past contests', () => {
    const running = contest('running', '2026-11-30T10:00:00Z', '2026-11-30T14:00:00Z');
    const future = contest('future', '2026-12-01T10:00:00Z', '2026-12-01T14:00:00Z');
    const past = contest('past', '2026-11-29T10:00:00Z', '2026-11-29T14:00:00Z');

    const { ongoing, upcoming } = splitContests([running, future, past], now);

    expect(ongoing).toEqual([running]);
    expect(upcoming).toEqual([future]);
  });

  it('counts a contest starting exactly now as ongoing', () => {
    const starting = contest('now', '2026-11-30T12:00:00Z', '2026-11-30T14:00:00Z');

    const { ongoing, upcoming } = splitContests([starting], now);

    expect(ongoing).toEqual([starting]);
    expect(upcoming).toEqual([]);
  });

  it('keeps the first 5 upcoming contests in input order', () => {
    const future = Array.from({ length: 7 }, (_, i) =>
      contest(`c${i}`, `2026-12-0${i + 1}T10:00:00Z`, `2026-12-0${i + 1}T14:00:00Z`),
    );

    const { upcoming } = splitContests(future, now);

    expect(upcoming).toHaveLength(5);
    expect(upcoming.map(c => c.key)).toEqual(['c0', 'c1', 'c2', 'c3', 'c4']);
  });

  it('returns two empty lists for no contests', () => {
    expect(splitContests([], now)).toEqual({ ongoing: [], upcoming: [] });
  });
});
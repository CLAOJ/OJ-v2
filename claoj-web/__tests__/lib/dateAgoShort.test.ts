import dayjs from 'dayjs';
import { formatAgoShort } from '@/lib/date';

const NOW = Date.parse('2026-12-11T12:00:00Z');
const ago = (s: number) => new Date(NOW - s * 1000);

afterEach(() => { dayjs.locale('en'); });

test('picks the largest whole unit, narrow', () => {
    expect(formatAgoShort(ago(10 * 86400), NOW)).toBe('10d ago');
    expect(formatAgoShort(ago(3 * 3600 + 59), NOW)).toBe('3h ago');
    expect(formatAgoShort(ago(45 * 60), NOW)).toBe('45m ago');
    expect(formatAgoShort(ago(65 * 86400), NOW)).toBe('2mo ago');
    expect(formatAgoShort(ago(400 * 86400), NOW)).toBe('1y ago');
});

test('just now and clock skew still read as a past second', () => {
    expect(formatAgoShort(ago(0), NOW)).toBe('1s ago');
    expect(formatAgoShort(ago(-30), NOW)).toBe('1s ago');
});

test('follows the app locale', () => {
    dayjs.locale('vi');
    expect(formatAgoShort(ago(10 * 86400), NOW)).toBe('10 ngày trước');
});

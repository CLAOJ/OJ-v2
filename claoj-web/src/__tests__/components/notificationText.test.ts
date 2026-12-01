import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import { notificationText } from '@/components/notifications/useNotificationText';

// Echoes key + values so the test sees what reaches next-intl.
const t = Object.assign((key: string, values?: object) => `${key} ${JSON.stringify(values)}`, {
    has: (key: string) => /^(contestJoined|contestStarted|streakReminder|achievementUnlocked)\.title$/.test(key),
});

describe('notificationText', () => {
    it('passes a template key and its stored values to the translator', () => {
        const out = notificationText({ title: '@contestStarted', message: '{"name":"Round 1"}' }, t, 'en');
        expect(out.title).toBe('contestStarted.title {"name":"Round 1"}');
    });

    it('picks the achievement name for the locale', () => {
        const n = { title: '@achievementUnlocked', message: '{"nameVi":"Kiên trì","nameEn":"Persistent","level":2}' };
        expect(notificationText(n, t, 'en').message).toContain('"name":"Persistent"');
        expect(notificationText(n, t, 'vi').message).toContain('"name":"Kiên trì"');
    });

    it('shows older, unknown and malformed notifications as stored', () => {
        for (const n of [
            { title: 'Giữ chuỗi 3 ngày của bạn!', message: 'cũ' },
            { title: '@nope', message: '{}' },
            { title: '@streakReminder', message: 'not json' },
        ]) expect(notificationText(n, t, 'en')).toBe(n);
    });

    it('has every template in both languages', () => {
        const keys = (m: typeof en) => Object.keys(m.Notification.templates).sort();
        expect(keys(vi as typeof en)).toEqual(keys(en));
        expect(keys(en)).toEqual(['achievementUnlocked', 'contestJoined', 'contestStarted', 'streakReminder']);
    });
});

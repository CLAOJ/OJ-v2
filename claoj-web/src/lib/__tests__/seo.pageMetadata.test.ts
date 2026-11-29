import { pageMetadata } from '@/lib/seo';
import { getTranslations } from 'next-intl/server';

jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));

const messages: Record<string, string> = {
    'users.title': 'Người dùng',
    'users.description': 'Duyệt hồ sơ các lập trình viên trên CLAOJ.',
    'settings.title': 'Cài đặt',
};

beforeEach(() => {
    (getTranslations as jest.Mock).mockResolvedValue(
        Object.assign(
            (key: string, values?: Record<string, string | number>) => {
                const raw = messages[key];
                if (raw === undefined) throw new Error(`missing ${key}`);
                return Object.entries(values ?? {}).reduce(
                    (out, [name, v]) => out.replace(`{${name}}`, String(v)),
                    raw,
                );
            },
            { has: (key: string) => key in messages },
        ),
    );
});

test('title comes from the key and og.title equals it', async () => {
    const meta = await pageMetadata('vi', 'users', '/users');

    expect(meta.title).toBe('Người dùng');
    expect(meta.description).toBe('Duyệt hồ sơ các lập trình viên trên CLAOJ.');
    expect(meta.alternates?.canonical).toBe('https://claoj.edu.vn/users');
    expect(meta.openGraph?.title).toBe(meta.title);
    expect(meta.openGraph?.url).toBe('https://claoj.edu.vn/users');
});

test('without a path only the title is returned', async () => {
    const meta = await pageMetadata('vi', 'settings');

    expect(meta).toEqual({ title: 'Cài đặt' });
});

test('path values are interpolated into the title', async () => {
    messages['editorial.title'] = 'Lời giải {code}';
    const meta = await pageMetadata('vi', 'editorial', '/problem/ABC/editorial', { code: 'ABC' });

    expect(meta.title).toBe('Lời giải ABC');
    expect(meta.openGraph?.title).toBe('Lời giải ABC');
    delete messages['editorial.title'];
});
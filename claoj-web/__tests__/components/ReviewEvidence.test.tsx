import { createElement } from 'react';
import { render, screen } from '@testing-library/react';
import { EvidenceList, InlineMarkdown } from '@/components/admin/ReviewEvidence';
import type { ReviewEvidence } from '@/lib/adminApi';

// Resolve keys from the real en.json, so the tests check the words the admin sees.
jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string): string | undefined => {
        let node: any = messages;
        for (const k of path.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string) => get(full(key)) ?? full(key);
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});

// The global mock makes Link a jest.fn() that renders nothing; use a plain anchor.
jest.mock('@/navigation', () => {
    return { Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) };
});

const evidence: ReviewEvidence[] = [
    { kind: 'copy', text: 'Same helper names as the earlier submission', submissions: [101, 102] },
    { kind: 'ai', text: 'Comment wording matches the generated reference', submissions: [103] },
];

describe('EvidenceList', () => {
    it('renders each item with its kind tag and text', () => {
        render(<EvidenceList evidence={evidence} />);
        expect(screen.getByText('Copy')).toBeInTheDocument();
        expect(screen.getByText('Same helper names as the earlier submission')).toBeInTheDocument();
        expect(screen.getByText('AI')).toBeInTheDocument();
        expect(screen.getByText('Comment wording matches the generated reference')).toBeInTheDocument();
    });

    it('links each cited submission to its page', () => {
        const { container } = render(<EvidenceList evidence={evidence} />);
        const links = [...container.querySelectorAll('a')];
        expect(links.map(a => a.getAttribute('href'))).toEqual([
            '/admin/submissions/101',
            '/admin/submissions/102',
            '/admin/submissions/103',
        ]);
        expect(screen.getByRole('link', { name: '#101' })).toHaveAttribute('target', '_blank');
    });

    it('renders null evidence as the no-evidence message', () => {
        render(<EvidenceList evidence={null} />);
        expect(screen.getByText('No evidence cited.')).toBeInTheDocument();
    });
});

describe('InlineMarkdown', () => {
    it('renders **bold** and `code`, keeps HTML as text', () => {
        const { container } = render(<InlineMarkdown text={'**Đổi template.** dùng `maximum`, <b>x</b>'} />);
        expect(container.querySelector('strong')?.textContent).toBe('Đổi template.');
        expect(container.querySelector('code')?.textContent).toBe('maximum');
        expect(container.querySelector('b')).toBeNull();
        expect(container.textContent).toContain('<b>x</b>');
    });
});

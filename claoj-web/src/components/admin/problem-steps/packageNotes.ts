import { useTranslations } from 'next-intl';
import type { PolygonMessage } from '@/lib/adminApi';

/** Gives a message about a Polygon package in the page's language, or undefined for a code the page does not know. */
export function usePackageWords() {
    const t = useTranslations('Admin.polygonImport');
    return ({ code, args }: Partial<PolygonMessage>): string | undefined => {
        if (code === 'too_big' && !args?.entries) {
            return t('notes.too_big_size', { max: Math.floor(Number(args?.max) / 2 ** 20) });
        }
        return code && t.has(`notes.${code}`) ? t(`notes.${code}`, args ?? {}) : undefined;
    };
}

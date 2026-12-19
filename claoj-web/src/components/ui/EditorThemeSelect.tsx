'use client';

import { useTranslations } from 'next-intl';
import { Palette } from 'lucide-react';
import { useEditorTheme } from '@/hooks/useEditorTheme';
import { ACE_THEMES } from '@/lib/profileChoices';
import { EDITOR_PALETTES } from '@/lib/editorThemes';
import { cn } from '@/lib/utils';

const LIGHT = ACE_THEMES.filter(([key]) => EDITOR_PALETTES[key] && !EDITOR_PALETTES[key].dark);
const DARK = ACE_THEMES.filter(([key]) => EDITOR_PALETTES[key]?.dark);

/**
 * Picks the code editor theme next to the editor. It is the same browser-saved
 * choice as "Code editor theme" on the settings page, so it carries to every
 * problem in this browser.
 */
export default function EditorThemeSelect({ className }: { className?: string }) {
    const t = useTranslations('Problems');
    const { theme, setTheme } = useEditorTheme();

    return (
        <label className={cn('flex items-center gap-1.5', className)} title={t('editorTheme')}>
            <Palette size={14} aria-hidden />
            <span className="sr-only">{t('editorTheme')}</span>
            <select
                value={theme}
                onChange={(e) => setTheme(e.target.value)}
                className="h-7 max-w-40 cursor-pointer rounded-md border bg-card px-1.5 text-xs font-medium text-foreground hover:border-primary/40 focus:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
                <option value="auto">{t('editorThemeAuto')}</option>
                <optgroup label={t('editorThemesLight')}>
                    {LIGHT.map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                </optgroup>
                <optgroup label={t('editorThemesDark')}>
                    {DARK.map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                </optgroup>
            </select>
        </label>
    );
}

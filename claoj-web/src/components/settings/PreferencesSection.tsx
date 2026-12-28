'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { SlidersHorizontal } from 'lucide-react';
import api, { type ApiError } from '@/lib/api';
import { Select } from '@/components/ui/Select';
import { ACE_THEMES, timezones, withCurrent } from '@/lib/profileChoices';
import { useEditorTheme } from '@/hooks/useEditorTheme';
import { useTheme } from 'next-themes';
import { useAuth } from '@/components/providers/AuthProvider';

// Saved to the account with the Save button.
interface Prefs {
    timezone: string;
    language_id: number;
    vietnamese_occasions: boolean;
}

// Timezone and default submission language (v1's profile edit page), loaded
// from /user/me; the editor mounts only once they are known so the selects
// never show a guessed default. The two themes sit here too but are kept in
// this browser only, never sent to the backend: the site theme is the same
// setting as the navbar button (unset = follow the system), and the editor
// theme is the one picked next to the code editor.
export function PreferencesSection() {
    const { data } = useQuery({
        queryKey: ['user-me-prefs'],
        queryFn: async () => (await api.get<{ profile: Prefs }>('/user/me')).data.profile,
    });
    if (!data) return null;
    return <PreferencesEditor initial={data} />;
}

function PreferencesEditor({ initial }: { initial: Prefs }) {
    const t = useTranslations('Settings');
    const queryClient = useQueryClient();
    const { theme: siteTheme, setTheme: setSiteTheme } = useTheme();
    const editor = useEditorTheme();
    const { refresh } = useAuth();
    // Only the fields edited here; the rest show the saved profile.
    const [edits, setEdits] = useState<Partial<Prefs>>({});
    const prefs: Prefs = { ...initial, ...edits };
    const set = (patch: Partial<Prefs>) => setEdits(e => ({ ...e, ...patch }));
    // What Save sends: edited fields that differ from the saved profile, so a
    // field nobody touched is never written back with a stale value.
    const changes = Object.fromEntries(
        Object.entries(edits).filter(([k, v]) => v !== initial[k as keyof Prefs]),
    ) as Partial<Prefs>;
    const dirty = Object.keys(changes).length > 0;

    const { data: languages = [] } = useQuery({
        queryKey: ['languages-public'],
        queryFn: async () => (await api.get<{ data: { id: number; name: string }[] }>('/languages')).data.data,
    });

    const save = useMutation({
        mutationFn: (body: Partial<Prefs>) => api.patch('/user/me', body),
        onSuccess: (_res, body) => {
            toast.success(t('updateSuccess'));
            // The saved values become the form's baseline at once (no flash
            // of the old ones while the refetch runs), and the edits are done.
            queryClient.setQueryData<Prefs>(['user-me-prefs'], old => old && { ...old, ...body });
            setEdits({});
            queryClient.invalidateQueries({ queryKey: ['user-me-prefs'] });
            // OccasionSync then shows or hides the theme on this page.
            if (body.vietnamese_occasions !== undefined) void refresh();
        },
        onError: (err) => toast.error((err as ApiError).response?.data?.error || t('updateProfileError')),
    });

    const field = (id: string, label: string, control: React.ReactNode) => (
        <div className="space-y-2">
            <label htmlFor={id} className="text-sm font-medium">{label}</label>
            {control}
        </div>
    );

    return (
        <section className="space-y-6">
            <div className="flex items-center gap-2 text-primary font-medium">
                <SlidersHorizontal size={18} />
                {t('preferences')}
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                {field('pref-timezone', t('timezone'), (
                    <Select id="pref-timezone" value={prefs.timezone} onChange={e => set({ timezone: e.target.value })}>
                        {withCurrent(timezones(), prefs.timezone).map(tz => <option key={tz} value={tz}>{tz}</option>)}
                    </Select>
                ))}
                {field('pref-language', t('language'), (
                    <Select id="pref-language" value={prefs.language_id} onChange={e => set({ language_id: Number(e.target.value) })}>
                        {!languages.some(l => l.id === prefs.language_id) && <option value={prefs.language_id}>#{prefs.language_id}</option>}
                        {languages.map(l => <option key={l.id} value={l.id}>{l.name}</option>)}
                    </Select>
                ))}
                {field('pref-ace-theme', t('aceTheme'), (
                    <Select id="pref-ace-theme" value={editor.theme} onChange={e => editor.setTheme(e.target.value)}>
                        {ACE_THEMES.map(([v, label]) => <option key={v} value={v}>{v === 'auto' ? t('aceThemeAuto') : label}</option>)}
                    </Select>
                ))}
                {field('pref-site-theme', t('theme'), (
                    <Select id="pref-site-theme" value={siteTheme ?? 'system'} onChange={e => setSiteTheme(e.target.value)}>
                        <option value="system">{t('siteThemeAuto')}</option>
                        <option value="light">{t('siteThemeLight')}</option>
                        <option value="dark">{t('siteThemeDark')}</option>
                    </Select>
                ))}
                <p className="md:col-span-2 -mt-3 text-xs text-muted-foreground">{t('themeLocalHint')}</p>
                <div className="md:col-span-2">
                    <label className="flex min-h-10 items-center gap-3 text-sm font-medium sm:min-h-0">
                        <input
                            type="checkbox"
                            className="h-4 w-4 shrink-0 accent-primary"
                            checked={prefs.vietnamese_occasions}
                            aria-describedby="pref-occasions-hint"
                            onChange={e => set({ vietnamese_occasions: e.target.checked })}
                        />
                        {t('vietnameseOccasions')}
                    </label>
                    <p id="pref-occasions-hint" className="text-xs text-muted-foreground">{t('vietnameseOccasionsHint')}</p>
                </div>
            </div>
            <button
                type="button"
                onClick={() => save.mutate(changes)}
                disabled={!dirty || save.isPending}
                className="px-8 h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all"
            >
                {t('save')}
            </button>
        </section>
    );
}

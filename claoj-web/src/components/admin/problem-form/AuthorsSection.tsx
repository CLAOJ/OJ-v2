'use client';

import { useTranslations } from 'next-intl';
import { EntityPicker, EntityOption } from '../EntityPicker';
import { searchPublicUsers as searchUsers } from '@/lib/publicSearch';

interface Language {
    id: number;
    name: string;
    key: string;
}

interface AuthorsSectionProps {
    languages?: { data: Language[] };
    selectedAuthors: number[];
    initialAuthors?: EntityOption[];
    selectedLangs: number[];
    onAuthorsChange: (ids: number[]) => void;
    onLangToggle: (langId: number, checked: boolean) => void;
    onLangsChange: (langIds: number[]) => void;
}

export function AuthorsSection({
    languages,
    selectedAuthors,
    initialAuthors,
    selectedLangs,
    onAuthorsChange,
    onLangToggle,
    onLangsChange
}: AuthorsSectionProps) {
    const t = useTranslations('Problems');
    const tCommon = useTranslations('Common');
    const allLangIds = languages?.data.map(l => l.id) ?? [];
    const allSelected = allLangIds.length > 0 && allLangIds.every(id => selectedLangs.includes(id));

    return (
        <div className="bg-card rounded-md border p-6 space-y-4">
            <h3 className="text-lg font-semibold">{t('authorsAndLanguages')}</h3>

            <EntityPicker
                id="problem-authors"
                label={t('authors')}
                value={selectedAuthors}
                onChange={onAuthorsChange}
                search={searchUsers}
                queryKey="users"
                initialOptions={initialAuthors}
            />

            <div>
                <div className="flex items-center justify-between mb-2">
                    <label htmlFor="allowed-languages" className="text-sm font-medium text-muted-foreground">
                        {t('allowedLanguages')}
                    </label>
                    <button
                        type="button"
                        onClick={() => onLangsChange(allSelected ? [] : allLangIds)}
                        disabled={allLangIds.length === 0}
                        className="text-xs font-medium text-primary hover:underline disabled:opacity-50"
                    >
                        {allSelected ? tCommon('deselectAll') : tCommon('selectAll')}
                    </button>
                </div>
                <div id="allowed-languages" className="grid grid-cols-2 md:grid-cols-3 gap-2" role="group" aria-labelledby="allowed-languages">
                    {languages?.data.map(lang => (
                        <label key={lang.id} className="flex min-w-0 items-center gap-2 p-2 rounded-lg border cursor-pointer hover:bg-muted/30">
                            <input
                                type="checkbox"
                                checked={selectedLangs.includes(lang.id)}
                                onChange={(e) => onLangToggle(lang.id, e.target.checked)}
                                className="rounded"
                            />
                            <span className="min-w-0 text-sm break-words">{lang.name}</span>
                        </label>
                    ))}
                </div>
            </div>
        </div>
    );
}

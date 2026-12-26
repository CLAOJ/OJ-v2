'use client';

import { useId, useRef, useSyncExternalStore, type KeyboardEvent } from 'react';
import { useTranslations } from 'next-intl';
import CodeBlock from '@/components/common/CodeBlock';
import { cn } from '@/lib/utils';

const KEY = 'claoj-lesson-lang';
const LANGS = [{ id: 'cpp', label: 'C++' }, { id: 'python', label: 'Python' }] as const;
type Lang = (typeof LANGS)[number]['id'];

// One choice for every block on the page.
const listeners = new Set<() => void>();
/** The choice when storage refused to keep it. */
let unsaved: Lang | null = null;

function subscribe(listener: () => void) {
    listeners.add(listener);
    return () => { listeners.delete(listener); };
}

function read(): Lang {
    if (unsaved) return unsaved;
    try {
        return localStorage.getItem(KEY) === 'python' ? 'python' : 'cpp';
    } catch {
        return 'cpp';
    }
}

function choose(lang: Lang) {
    try {
        localStorage.setItem(KEY, lang);
        unsaved = null;
    } catch {
        unsaved = lang;
    }
    listeners.forEach((l) => l());
}

/** The language the reader chose for the whole page. */
export function useCodeLang(): Lang {
    // The server snapshot is C++, so hydration matches and the saved choice applies after it.
    return useSyncExternalStore(subscribe, read, () => 'cpp' as const);
}

export default function CodeTabs({ cpp, python }: { cpp: string; python: string }) {
    const t = useTranslations('Learn');
    const lang = useCodeLang();
    const id = useId();
    const tabs = useRef<(HTMLButtonElement | null)[]>([]);

    const onKeyDown = (event: KeyboardEvent) => {
        const at = LANGS.findIndex((l) => l.id === lang);
        const to = {
            ArrowRight: (at + 1) % LANGS.length,
            ArrowLeft: (at + LANGS.length - 1) % LANGS.length,
            Home: 0,
            End: LANGS.length - 1,
        }[event.key];
        if (to === undefined) return;
        event.preventDefault();
        choose(LANGS[to].id);
        tabs.current[to]?.focus();
    };

    return (
        <div>
            <div role="tablist" aria-label={t('codeLanguage')} className="flex gap-1 border-b">
                {LANGS.map((l, i) => (
                    <button
                        key={l.id}
                        ref={(el) => { tabs.current[i] = el; }}
                        type="button"
                        role="tab"
                        id={`${id}-${l.id}`}
                        aria-selected={lang === l.id}
                        aria-controls={`${id}-panel`}
                        tabIndex={lang === l.id ? 0 : -1}
                        onClick={() => choose(l.id)}
                        onKeyDown={onKeyDown}
                        className={cn(
                            '-mb-px min-h-10 border-b-2 px-4 py-1.5 text-sm font-medium',
                            lang === l.id ? 'border-primary text-primary' : 'border-transparent text-muted-foreground hover:text-foreground',
                        )}
                    >
                        {l.label}
                    </button>
                ))}
            </div>
            <div role="tabpanel" id={`${id}-panel`} aria-labelledby={`${id}-${lang}`} className="prose dark:prose-invert max-w-none">
                <CodeBlock>
                    <code className={`language-${lang}`}>{lang === 'cpp' ? cpp : python}</code>
                </CodeBlock>
            </div>
        </div>
    );
}

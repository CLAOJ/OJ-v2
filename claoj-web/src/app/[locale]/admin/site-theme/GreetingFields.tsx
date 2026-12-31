'use client';

import { useId } from 'react';
import { useTranslations } from 'next-intl';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import type { Greeting } from '@/lib/season';
import { cn } from '@/lib/utils';

const LANGUAGES = ['vi', 'en'] as const;

interface GreetingFieldsProps {
    value: Greeting;
    usual: Greeting;
    max: number;
    readOnly: boolean;
    onChange: (greeting: Greeting) => void;
}

/** The greeting of one theme in both languages. The API refuses what is too long. */
export function GreetingFields({ value, usual, max, readOnly, onChange }: GreetingFieldsProps) {
    const t = useTranslations('Admin.siteTheme');
    const id = useId();
    const noDefault = !usual.vi && !usual.en;
    return (
        <div className="space-y-3">
            {LANGUAGES.map(language => {
                const text = value[language];
                const left = max - [...text.trim()].length; // characters as the API counts them
                const field = `${id}-${language}`;
                return (
                    <div key={language} className="space-y-1">
                        <div className="flex items-baseline justify-between gap-2 text-sm">
                            <label htmlFor={field} className="font-medium">{t(`greeting_${language}`)}</label>
                            <span id={`${field}-left`} className={cn('text-xs tabular-nums', left < 0 ? 'font-medium text-destructive' : 'text-muted-foreground')}>
                                {left < 0 ? t('greetingOver', { count: -left }) : t('greetingLeft', { count: left })}
                            </span>
                        </div>
                        <Input
                            id={field}
                            lang={language}
                            value={text}
                            disabled={readOnly}
                            aria-invalid={left < 0}
                            aria-describedby={`${field}-left ${field}-note`}
                            onChange={e => onChange({ ...value, [language]: e.target.value })}
                        />
                        <div id={`${field}-note`} className="text-xs text-muted-foreground">
                            {!text.trim() && !noDefault && t(`greetingNone_${language}`)}
                        </div>
                        {!readOnly && text.trim() !== usual[language] && (
                            <Button type="button" variant="outline" size="sm" className="max-sm:min-h-10" onClick={() => onChange({ ...value, [language]: usual[language] })}>
                                {usual[language] ? t('greetingReset') : t('greetingClear')}
                            </Button>
                        )}
                    </div>
                );
            })}
            {noDefault && <p className="text-xs text-muted-foreground">{t('greetingRemembrance')}</p>}
        </div>
    );
}

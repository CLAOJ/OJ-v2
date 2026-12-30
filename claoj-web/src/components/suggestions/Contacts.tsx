'use client';

import { useTranslations } from 'next-intl';
import { Plus, X } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { CONTACT_TYPES, type Contact } from '@/lib/suggestions';
import { ErrorNote, Field, useForm } from './form';

const MAX_CONTACTS = 5;

export function Contacts({ value, onChange }: { value: Contact[]; onChange: (contacts: Contact[]) => void }) {
    const t = useTranslations('Suggest');
    const { error } = useForm();
    const set = (i: number, changes: Partial<Contact>) => onChange(value.map((c, j) => (i === j ? { ...c, ...changes } : c)));
    const at = error?.field.startsWith('contacts.') ? Number(error.field.slice(9)) : -1;
    return (
        <Field path="contacts" label={t('fields.contacts')} hint={t('hints.contacts')} group>
            {() => (
                <div className="grid gap-2">
                    {value.map((c, i) => (
                        <div key={i} data-field={`contacts.${i}`} className="grid gap-1">
                            <div className="flex gap-2">
                                <div className="w-32 shrink-0">
                                    <Select aria-label={t('contactType')} value={c.type} onChange={e => set(i, { type: e.target.value as Contact['type'] })}>
                                        {CONTACT_TYPES.map(type => <option key={type} value={type}>{t(`contacts.${type}`)}</option>)}
                                    </Select>
                                </div>
                                <Input className="min-w-0 flex-1 sm:h-10" value={c.value} maxLength={200} inputMode={c.type === 'email' ? 'email' : undefined}
                                    aria-label={t('contactValue', { type: t(`contacts.${c.type}`) })} aria-invalid={at === i || undefined}
                                    placeholder={t(`contactHints.${c.type}`)} onChange={e => set(i, { value: e.target.value })} />
                                {value.length > 1 && (
                                    <Button type="button" variant="ghost" size="icon" className="shrink-0" aria-label={t('removeContact')} onClick={() => onChange(value.filter((_, j) => j !== i))}>
                                        <X size={16} />
                                    </Button>
                                )}
                            </div>
                            {at === i && <ErrorNote error={error!} />}
                        </div>
                    ))}
                    {value.length < MAX_CONTACTS && (
                        <Button type="button" variant="ghost" size="sm" className="justify-self-start"
                            onClick={() => onChange([...value, { type: CONTACT_TYPES.find(type => !value.some(c => c.type === type)) ?? 'other', value: '' }])}>
                            <Plus size={16} aria-hidden />{t('addContact')}
                        </Button>
                    )}
                </div>
            )}
        </Field>
    );
}

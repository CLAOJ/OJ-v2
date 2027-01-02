'use client';

import { X } from 'lucide-react';
import { Select } from '@/components/ui/Select';

export interface TagOption {
    id: number;
    label: string;
    color?: string;
}

interface TagSelectProps {
    id: string;
    /** The name of the field, where no `<label>` stands for it. */
    label?: string;
    options: TagOption[];
    value: number[];
    onChange: (ids: number[]) => void;
    /** First (empty) entry of the "add" select. */
    placeholder: string;
    removeLabel: (label: string) => string;
    /** Id of the text that says what is wrong with the choice, when something is. */
    errorId?: string;
}

/**
 * Multi-choice from a short fixed list (v1 multi-select shape): chosen items
 * as removable tags above one closed "add" select. For long or server-side
 * lists use admin/EntityPicker, which searches as you type.
 */
export function TagSelect({ id, label, options, value, onChange, placeholder, removeLabel, errorId }: TagSelectProps) {
    const byId = new Map(options.map(o => [o.id, o]));
    return (
        <div>
            {value.length > 0 && (
                <div className="flex flex-wrap gap-1.5 mb-2">
                    {value.map(v => {
                        const o = byId.get(v);
                        if (!o) return null;
                        return (
                            <span
                                key={v}
                                className="inline-flex items-center gap-1 pl-2.5 pr-1 h-7 rounded-md bg-primary/15 text-primary text-xs font-medium"
                                style={o.color ? { color: o.color } : undefined}
                            >
                                {o.label}
                                <button
                                    type="button"
                                    aria-label={removeLabel(o.label)}
                                    onClick={() => onChange(value.filter(x => x !== v))}
                                    className="relative p-0.5 rounded hover:bg-primary/20 transition-colors max-sm:before:absolute max-sm:before:-inset-3 max-sm:before:content-['']"
                                >
                                    <X size={12} />
                                </button>
                            </span>
                        );
                    })}
                </div>
            )}
            <Select
                id={id}
                aria-label={label}
                value=""
                aria-invalid={!!errorId}
                aria-describedby={errorId}
                onChange={(e) => { const n = Number(e.target.value); if (n) onChange([...value, n]); }}
            >
                <option value="">{placeholder}</option>
                {options.filter(o => !value.includes(o.id)).map(o => (
                    <option key={o.id} value={o.id}>{o.label}</option>
                ))}
            </Select>
        </div>
    );
}

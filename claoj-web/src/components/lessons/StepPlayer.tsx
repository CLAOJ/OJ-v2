'use client';

import { useEffect, useId, useState, type FormEvent, type ReactNode } from 'react';
import { useTranslations } from 'next-intl';
import { ChevronLeft, ChevronRight, Pause, Play } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { cn } from '@/lib/utils';

const STEP_MS = 1000;

/** Which step is on screen, and playing through them. `go` stops the playing. */
export function usePlayer(count: number) {
    const [wanted, setAt] = useState(0);
    const [started, setStarted] = useState(false);
    const last = count - 1;
    // New data can have fewer steps.
    const at = Math.min(wanted, last);
    const playing = started && at < last;

    useEffect(() => {
        if (!playing) return;
        const timer = setTimeout(() => setAt(at + 1), STEP_MS);
        return () => clearTimeout(timer);
    }, [playing, at]);

    return {
        at,
        last,
        playing,
        go: (to: number) => {
            setStarted(false);
            setAt(to);
        },
        toggle: () => {
            if (at === last) setAt(0);
            setStarted(!playing);
        },
    };
}

interface StepPlayerProps {
    label: string;
    /** Left out for a drawing that is only moved, with no steps. */
    player?: ReturnType<typeof usePlayer>;
    /** What happens in this step, in the lesson's language. */
    text: string;
    list?: string;
    /** All the steps, to keep room for the longest text. */
    steps?: { text: string; list?: string }[];
    /** A swatch class and what it stands for. */
    legend: { color: string; text: string }[];
    /** The drawing of this step. */
    children: ReactNode;
    /** Where the reader gives their own data. */
    form?: ReactNode;
}

function Controls({ player: { at, last, playing, go, toggle } }: { player: ReturnType<typeof usePlayer> }) {
    const t = useTranslations('Learn');
    const playLabel = t(playing ? 'visual.pause' : 'visual.play');
    return (
        <div className="flex flex-wrap items-center gap-2 print:hidden">
            <Button variant="outline" size="icon" aria-label={t('visual.previous')} title={t('visual.previous')} disabled={at === 0} onClick={() => go(at - 1)}>
                <ChevronLeft size={18} />
            </Button>
            <Button size="icon" aria-label={playLabel} title={playLabel} onClick={toggle}>
                {playing ? <Pause size={18} /> : <Play size={18} />}
            </Button>
            <Button variant="outline" size="icon" aria-label={t('visual.next')} title={t('visual.next')} disabled={at === last} onClick={() => go(at + 1)}>
                <ChevronRight size={18} />
            </Button>
            <input
                type="range"
                min={0}
                max={last}
                value={at}
                onChange={(e) => go(Number(e.target.value))}
                aria-label={t('visual.step')}
                aria-valuetext={`${at}/${last}`}
                className="order-last h-10 w-full min-w-0 accent-primary sm:order-none sm:w-auto sm:flex-1"
            />
            <span aria-hidden="true" className="ml-auto w-14 text-right text-sm tabular-nums text-muted-foreground">{at}/{last}</span>
        </div>
    );
}

const longest = (texts: string[]) => texts.reduce((a, b) => (b.length > a.length ? b : a), '');

/** A line that keeps the room of the longest one, so that the buttons under it stay in place. */
function Line({ text, longest: room, className }: { text?: string; longest: string; className?: string }) {
    return (
        <p data-room={room} className={cn('grid before:invisible before:content-[attr(data-room)] before:[grid-area:1/1]', className)}>
            <span className="[grid-area:1/1]">{text}</span>
        </p>
    );
}

/** The card around every step-by-step drawing in a lesson. */
export function StepPlayer({ label, player, text, list, steps = [], legend, children, form }: StepPlayerProps) {
    return (
        <div role="group" aria-label={label} className="space-y-3 rounded-lg border bg-card p-3 text-card-foreground sm:p-4">
            {children}

            <div lang="vi" aria-live={player?.playing ? 'off' : 'polite'} className="min-h-12 space-y-1 text-center">
                <Line text={text} longest={longest(steps.map((s) => s.text))} />
                {(list || steps.some((s) => s.list)) && <Line text={list} longest={longest(steps.map((s) => s.list ?? ''))} className="text-sm tabular-nums text-muted-foreground" />}
            </div>

            {player && <Controls player={player} />}

            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                {legend.map((item) => (
                    <li key={item.text} className="flex items-center gap-1.5">
                        <span aria-hidden="true" className={cn('h-4 w-4 rounded border-2', item.color)} />
                        {item.text}
                    </li>
                ))}
            </ul>

            {form}
        </div>
    );
}

interface OwnDataFormProps {
    label: string;
    hint: string;
    invalid: string;
    initial: string;
    multiline?: boolean;
    /** Shows the reader's data; false when it cannot be read. */
    onApply: (text: string) => boolean;
}

export function OwnDataForm({ label, hint, invalid, initial, multiline, onApply }: OwnDataFormProps) {
    const t = useTranslations('Learn');
    const id = useId();
    const [text, setText] = useState(initial);
    const [refused, setRefused] = useState(false);

    const apply = (event: FormEvent) => {
        event.preventDefault();
        setRefused(!onApply(text));
    };

    const field = {
        id: `${id}-data`,
        value: text,
        'aria-invalid': refused,
        'aria-describedby': `${id}-hint`,
        autoComplete: 'off',
    };
    return (
        <form onSubmit={apply} className="space-y-1 print:hidden">
            <label htmlFor={field.id} className="text-sm font-medium">{label}</label>
            <div className="flex items-start gap-2">
                {multiline
                    ? <Textarea {...field} rows={5} spellCheck={false} className="font-mono" onChange={(e) => setText(e.target.value)} />
                    : <Input {...field} onChange={(e) => setText(e.target.value)} />}
                <Button type="submit" variant="outline">{t('visual.apply')}</Button>
            </div>
            <p id={`${id}-hint`} role={refused ? 'alert' : undefined} className={cn('text-sm', refused ? 'text-destructive' : 'text-muted-foreground')}>
                {refused ? invalid : hint}
            </p>
        </form>
    );
}

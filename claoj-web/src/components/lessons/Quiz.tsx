'use client';

import { useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { Check, X } from 'lucide-react';
import Markdown from '@/components/common/Markdown';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import type { QuizQuestion } from '@/lib/lessonQuiz';
import { cn } from '@/lib/utils';
import LessonContent from './LessonContent'; // for the C++/Python tabs

/** Review questions, one at a time. Nothing is saved: doing it again is the point. */
export default function Quiz({ questions }: { questions: QuizQuestion[] }) {
    const t = useTranslations('Learn');
    const [at, setAt] = useState(0);
    const [picked, setPicked] = useState<number | null>(null);
    const [right, setRight] = useState(0);
    const place = useRef<HTMLParagraphElement>(null);
    const total = questions.length;
    const q = questions[at]; // undefined once all are answered
    const answered = picked !== null;

    const go = (to: number) => {
        setAt(to);
        setPicked(null);
        if (to === 0) setRight(0);
        // The button just pressed is about to go away.
        place.current?.focus();
    };

    return (
        <Card className="space-y-4 p-4">
            <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                <h2 className="text-xl font-semibold">{t('quizTitle')}</h2>
                <p ref={place} tabIndex={-1} className="scroll-mt-24 text-sm text-muted-foreground outline-none">
                    {q ? t('quizPlace', { at: at + 1, total }) : t('quizScore', { right, total })}
                </p>
            </div>
            {q && (
                <>
                    <LessonContent content={q.question} />
                    <ul className="space-y-2">
                        {q.options.map((option, i) => {
                            const good = answered && i === q.answer;
                            const bad = answered && i === picked && !good;
                            return (
                                <li key={i}>
                                    <button
                                        type="button"
                                        // Not `disabled`: that would drop the keyboard focus.
                                        aria-disabled={answered}
                                        onClick={() => {
                                            if (answered) return;
                                            setPicked(i);
                                            if (i === q.answer) setRight(right + 1);
                                        }}
                                        className={cn(
                                            'flex min-h-11 w-full items-center justify-between gap-3 rounded-lg border px-4 py-2 text-left focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                                            answered ? 'cursor-default' : 'hover:border-primary hover:bg-muted/50',
                                            good && 'border-success bg-success/10',
                                            bad && 'border-destructive bg-destructive/10',
                                        )}
                                    >
                                        <Markdown content={option} className="min-w-0 [&_p]:my-0" />
                                        {good && <span className="flex shrink-0 items-center gap-1 text-sm font-medium text-success"><Check size={18} aria-hidden />{t('quizRight')}</span>}
                                        {bad && <span className="flex shrink-0 items-center gap-1 text-sm font-medium text-destructive"><X size={18} aria-hidden />{t('quizWrong')}</span>}
                                    </button>
                                </li>
                            );
                        })}
                    </ul>
                </>
            )}
            <div aria-live="polite">
                {q && answered && (
                    <>
                        <span className="sr-only">{picked === q.answer ? t('quizRight') : t('quizWrong')}</span>
                        <LessonContent content={q.explanation} />
                    </>
                )}
            </div>
            {!q && <Button variant="outline" onClick={() => go(0)}>{t('quizAgain')}</Button>}
            {q && answered && <Button onClick={() => go(at + 1)}>{at + 1 < total ? t('quizNext') : t('quizFinish')}</Button>}
        </Card>
    );
}

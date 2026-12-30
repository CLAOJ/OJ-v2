'use client';

import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { Timer } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { apiErrorMessage } from '@/lib/apiError';
import { examAttemptApi, useRunningAttempt, type ExamMode } from '@/lib/examAttempts';
import { joinConflict } from '@/lib/contestJoin';
import { groupByDay, type ExamDetail } from '@/lib/exams';
import { formatPts } from '@/lib/utils';
import { Link } from '@/navigation';

/** The button, and the rules to read before the clock starts. Hidden during an attempt. */
export function StartExam({ exam }: { exam: ExamDetail }) {
    const t = useTranslations('ExamAttempts');
    const tExams = useTranslations('Exams');
    const queryClient = useQueryClient();
    const { requireAuth } = useRequireAuth();
    const running = useRunningAttempt();
    const days = groupByDay(exam.problems);
    const [open, setOpen] = useState(false);
    const [mode, setMode] = useState<ExamMode>('exam');
    const [day, setDay] = useState(days[0]?.day ?? 0);
    const [minutes, setMinutes] = useState('150');
    const [starting, setStarting] = useState(false);
    const [error, setError] = useState<React.ReactNode>('');

    if (running) return null;

    const problems = days.find(d => d.day === day)?.problems ?? [];
    const partial = exam.original_count !== null && exam.original_count > exam.problem_count;
    const total = problems.reduce((sum, p) => sum + (p.max_score ?? 100), 0);

    const start = async (e: React.FormEvent) => {
        e.preventDefault();
        if (starting) return;
        setStarting(true);
        setError('');
        try {
            await examAttemptApi.start(exam.slug, { mode, day, ...(exam.duration ? {} : { minutes: Number(minutes) }) });
            // Topics, comments and editorials close, so nothing read before may stay.
            await queryClient.invalidateQueries();
            setOpen(false);
            window.scrollTo(0, 0);
        } catch (err) {
            const code = (err as { response?: { data?: { code?: string } } }).response?.data?.code;
            if (code === 'attempt_running') await queryClient.invalidateQueries();
            const contest = joinConflict(err);
            setError(code === 'in_contest' ? (contest?.name
                ? t.rich('inContestNamed', { name: contest.name, link: text => <Link href={contest.href} className="font-medium underline">{text}</Link> })
                : t('inContest')) : code === 'attempt_running' ? t('alreadyRunning')
                : apiErrorMessage(err, t('startError')));
        }
        setStarting(false);
    };

    return (
        <>
            <Button type="button" onClick={() => requireAuth(() => setOpen(true), t('signIn'))}>
                <Timer size={16} className="mr-2" aria-hidden />{t('start')}
            </Button>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogHeader>
                    <DialogTitle>{t('start')}</DialogTitle>
                    <DialogClose />
                </DialogHeader>
                <DialogContent>
                    <form onSubmit={start} className="space-y-4">
                        <fieldset className="space-y-2">
                            <legend className="mb-2 text-sm font-medium">{t('modeLabel')}</legend>
                            {(['exam', 'practice'] as const).map(m => (
                                <label key={m} className="flex cursor-pointer items-start gap-3 rounded-md border p-3 text-sm has-checked:border-primary has-checked:bg-primary/5">
                                    <input type="radio" name="mode" className="mt-0.5 h-4 w-4 accent-primary" checked={mode === m} onChange={() => setMode(m)} />
                                    <span>
                                        <span className="block font-medium">{t(`mode.${m}`)}</span>
                                        <span className="text-muted-foreground">{t(`modeHelp.${m}`)}</span>
                                    </span>
                                </label>
                            ))}
                        </fieldset>
                        {days.length > 1 && (
                            <div className="grid gap-2">
                                <Label htmlFor="attempt-day">{t('dayLabel')}</Label>
                                <Select id="attempt-day" value={day} onChange={e => setDay(Number(e.target.value))}>
                                    {days.map(d => <option key={d.day} value={d.day}>{t('dayOption', { day: d.day, count: d.problems.length })}</option>)}
                                </Select>
                            </div>
                        )}
                        {!exam.duration && (
                            <div className="grid gap-2">
                                <Label htmlFor="attempt-minutes">{t('minutesLabel')}</Label>
                                <Input id="attempt-minutes" type="number" inputMode="numeric" min={15} max={300} required value={minutes}
                                    aria-describedby="attempt-minutes-help" onChange={e => setMinutes(e.target.value)} />
                                <p id="attempt-minutes-help" className="text-xs text-muted-foreground">{t('minutesHelp')}</p>
                            </div>
                        )}
                        <ul className="list-disc space-y-1 pl-5 text-sm">
                            {exam.duration && <li>{t('rules.duration', { count: exam.duration })}</li>}
                            <li>{t('rules.problems', { count: problems.length, points: formatPts(total) })}</li>
                            {partial && <li>{tExams('partialLong', { count: exam.problem_count, total: exam.original_count! })}</li>}
                            <li>{t(`rules.${mode}`)}</li>
                            <li>{t('rules.clock')}</li>
                            <li>{t('rules.closed')}</li>
                            {mode === 'exam' && <li>{t('rules.locked')}</li>}
                        </ul>
                        {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
                        <DialogFooter>
                            <Button type="submit" loading={starting} disabled={starting}>{t('startNow')}</Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>
        </>
    );
}

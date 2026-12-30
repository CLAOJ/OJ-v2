'use client';

import { useTranslations } from 'next-intl';
import { examApi } from '@/lib/exams';
import { usePersonalQuery } from '@/lib/personalQuery';
import { Link } from '@/navigation';

/**
 * The published exams a problem is from, with their other problems. Asked for
 * from the browser, not in the shared page: the answer is empty during a
 * contest with the problem. An extra, so a failure shows nothing.
 */
export function ProblemExams({ code }: { code: string }) {
    const t = useTranslations('Exams');
    // gcTime 0: joining a contest changes the answer.
    const { data, personal, guest } = usePersonalQuery(['problem-exams', code], () => examApi.ofProblem(code), null, { gcTime: 0 });
    // A signed-in reader is never shown a guest's answer: it does not know that they are in a contest.
    const exams = personal || guest ? data?.data : undefined;
    if (!exams?.length) return null;

    const link = 'inline-flex min-h-10 items-center underline-offset-4 hover:underline sm:min-h-0';
    return (
        <ul className="space-y-1 text-sm">
            {exams.map(exam => (
                <li key={exam.slug} className="flex flex-wrap items-center gap-x-2">
                    <span className="text-muted-foreground">{t('partOf')}</span>
                    <Link href={`/exams/${exam.slug}`} prefetch={false} className={`${link} font-medium text-primary`}>{exam.name}</Link>
                    <ol aria-label={t('problems')} className="flex flex-wrap items-center gap-x-2 text-muted-foreground">
                        {exam.problems.map(p => (
                            <li key={p.code} className="before:mr-2 before:content-['·'] max-sm:first:before:hidden">
                                {p.code === code ? <span aria-current="page" className="font-medium text-foreground">{p.name}</span>
                                    : <Link href={`/problem/${p.code}`} prefetch={false} className={`${link} hover:text-primary`}>{p.name}</Link>}
                            </li>
                        ))}
                    </ol>
                </li>
            ))}
        </ul>
    );
}

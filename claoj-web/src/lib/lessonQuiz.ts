export interface QuizQuestion {
    /** Markdown, as are the options and the explanation. */
    question: string;
    options: string[];
    /** Index of the right option. */
    answer: number;
    explanation: string;
}

/**
 * Reads a ```quiz block: `?` question, `-` wrong option, `+` right option, `>` explanation,
 * then the next `?`. Any other line continues the part above it, and so does everything
 * inside a code fence. Null when a question is incomplete or out of order.
 */
export function parseQuiz(source: string): QuizQuestion[] | null {
    const questions: QuizQuestion[] = [];
    let last = '';
    let fence = '';
    for (const line of source.split('\n')) {
        const [, mark, rest = ''] = (!fence && /^([?+>-])(?:[ \t]+(.*))?$/.exec(line)) || [];
        const q = questions.at(-1);
        if (mark === '?') {
            if (last && last !== '>') return null;
            questions.push({ question: rest, options: [], answer: -1, explanation: '' });
        } else if (mark === '>') {
            if (!q || last === '?') return null;
            q.explanation += last === '>' ? `\n${rest}` : rest;
        } else if (mark) {
            if (!q || last === '>') return null;
            if (mark === '+') {
                if (q.answer >= 0) return null;
                q.answer = q.options.length;
            }
            q.options.push(rest);
        } else {
            if (!q) {
                if (line.trim()) return null;
                continue;
            }
            const marker = /^ {0,3}(`{3,}|~{3,})(.*)$/.exec(line);
            if (marker && !fence) fence = marker[1];
            else if (marker && marker[1].startsWith(fence) && !marker[2].trim()) fence = '';
            if (last === '?') q.question += `\n${line}`;
            else if (last === '>') q.explanation += `\n${line}`;
            else q.options[q.options.length - 1] += `\n${line}`;
        }
        if (mark) last = mark;
    }
    const complete = questions.every((q) => q.question.trim() && q.explanation.trim() && q.answer >= 0
        && q.options.length >= 2 && q.options.length <= 5 && q.options.every((o) => o.trim()));
    return questions.length > 0 && complete ? questions : null;
}

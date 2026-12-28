import { splitLessonMarkdown } from '@/lib/lessonMarkdown';
import { parseQuiz } from '@/lib/lessonQuiz';

const one = '? Q\n- a\n+ b\n> why';

describe('parseQuiz', () => {
    it('reads questions, continuation lines and a many-line explanation', () => {
        expect(parseQuiz(`${one}\n> more\n\n? Q2\nrest\n+ a\n- b\n> x\ny`)).toEqual([
            { question: 'Q', options: ['a', 'b'], answer: 1, explanation: 'why\nmore\n' },
            { question: 'Q2\nrest', options: ['a', 'b'], answer: 0, explanation: 'x\ny' },
        ]);
    });

    it('leaves the marks inside a code fence alone', () => {
        const code = '```cpp\n- x\n> y\n? z\n```';
        expect(parseQuiz(`? Prints?\n${code}\n+ 1\n- 2\n> ok`)?.[0]).toMatchObject({ question: `Prints?\n${code}`, options: ['1', '2'] });
    });

    it('takes a negative number as an option, not as a mark', () => {
        expect(parseQuiz('? Q\n- -5\n+ 5\n> why')?.[0].options).toEqual(['-5', '5']);
    });

    it.each([
        ['nothing', ''],
        ['text before the first question', `hi\n${one}`],
        ['no right option', '? Q\n- a\n- b\n> why'],
        ['two right options', '? Q\n+ a\n+ b\n> why'],
        ['one option', '? Q\n+ a\n> why'],
        ['six options', '? Q\n+ a\n- b\n- c\n- d\n- e\n- f\n> why'],
        ['no explanation', '? Q\n+ a\n- b'],
        ['no explanation before the next question', `? Q\n+ a\n- b\n${one}`],
        ['an option after the explanation', `${one}\n- c`],
        ['an empty option', '? Q\n+ a\n-\n> why'],
        ['an empty question', '?\n+ a\n- b\n> why'],
        ['an unclosed fence', '? Q\n```\n+ a\n- b\n> why'],
    ])('refuses %s', (_, text) => expect(parseQuiz(text)).toBeNull());
});

describe('a quiz in a lesson', () => {
    it('is its own segment, with code inside a longer fence', () => {
        const quiz = '? Q\n```cpp\nx\n```\n+ a\n- b\n> why';
        const segments = splitLessonMarkdown(`A\n\n\`\`\`\`quiz\n${quiz}\n\`\`\`\`\n\nB`);
        expect(segments.map((s) => s.kind)).toEqual(['md', 'quiz', 'md']);
        expect(segments[1]).toMatchObject({ spec: quiz });
    });

    it('stays a code block when it does not parse', () => {
        expect(splitLessonMarkdown('```quiz\n? Q\n```').map((s) => s.kind)).toEqual(['md']);
    });
});

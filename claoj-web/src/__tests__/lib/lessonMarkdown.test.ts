import { splitLessonMarkdown } from '@/lib/lessonMarkdown';

const cpp = '```cpp\nint a;\n```';
const py = '```python\na = 1\n```';
const tabs = { kind: 'tabs', cpp: 'int a;', python: 'a = 1' };

describe('splitLessonMarkdown', () => {
    it.each([
        ['C++ first', `${cpp}\n\n\n${py}`],
        ['Python first', `${py}\n${cpp}`],
    ])('makes one tabs segment of an adjacent pair, %s', (_, source) => {
        expect(splitLessonMarkdown(source)).toEqual([tabs]);
    });

    it('keeps the text around the pair', () => {
        expect(splitLessonMarkdown(`# A\n\n${cpp}\n${py}\n\nB`)).toEqual([
            { kind: 'md', text: '# A\n' },
            tabs,
            { kind: 'md', text: '\nB' },
        ]);
    });

    it.each([
        ['text between them', `${cpp}\nor\n${py}`],
        ['two cpp fences', `${cpp}\n\n${cpp}`],
        ['a single fence', `a\n\n${py}\n\nb`],
        ['an unclosed fence', `${cpp}\n\n\`\`\`python\na = 1\n`],
        ['an indented fence', `- item\n\n  \`\`\`cpp\n  int a;\n  \`\`\`\n\n  \`\`\`python\n  a = 1\n  \`\`\``],
        ['a longer fence around a python line', `${cpp}\n\n\`\`\`\`md\n\`\`\`python\na = 1\n\`\`\`\n\`\`\`\``],
        ['a pair inside a spoiler', `<blockquote class="spoiler">\n\n${cpp}\n\n${py}\n\n</blockquote>`],
    ])('returns the source whole for %s', (_, source) => {
        expect(splitLessonMarkdown(source)).toEqual([{ kind: 'md', text: source }]);
    });

    it('closes a fence only with the same character, at least as long', () => {
        expect(splitLessonMarkdown('~~~~cpp\n```\n~~~\n~~~~~\n~~~python\na = 1\n~~~')).toEqual([
            { kind: 'tabs', cpp: '```\n~~~', python: 'a = 1' },
        ]);
    });

    it('treats CRLF like LF', () => {
        const source = `A\n${cpp}\n\n${py}\nB`;
        expect(splitLessonMarkdown(source.replace(/\n/g, '\r\n'))).toEqual(splitLessonMarkdown(source));
    });

    it('still pairs after a closed spoiler', () => {
        const spoiler = '<blockquote class="spoiler">\nx\n</blockquote>';
        expect(splitLessonMarkdown(`${spoiler}\n${cpp}\n${py}`)).toEqual([{ kind: 'md', text: spoiler }, tabs]);
    });
});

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
        ['a tag in the middle of a line', `**Gợi ý** <details>\n\n${cpp}\n\n${py}\n\n</details>`],
        ['an indented tag', `  <details>\n\n${cpp}\n\n${py}\n\n  </details>`],
        ['a spoiler in a list', `- <blockquote class="spoiler">\n\n${cpp}\n\n${py}\n\n</blockquote>`],
        ['two openers on one line', `<blockquote class="spoiler"><div>\nx\n</div>\n\n${cpp}\n\n${py}\n\n</blockquote>`],
        ['a closer of another tag', `<details>\n</div>\n\n${cpp}\n\n${py}\n\n</details>`],
        ['a closer in inline code', `<details>\nWrite \`</details>\` to close.\n\n${cpp}\n\n${py}\n\n</details>`],
        ['an opener beside escaped backticks', `\\\` <details> \\\`\n\n${cpp}\n\n${py}\n\n</details>`],
        ['a pair inside a comment', `<!--\n\n${cpp}\n\n${py}\n\n-->`],
        ['a closer inside a comment', `<details> <!-- </details> -->\n\n${cpp}\n\n${py}\n\n</details>`],
        ['an indented longer fence around a pair', ` ~~~~md\n${cpp}\n\n${py}\n ~~~~`],
        ['uppercase tags', `<DETAILS>\n\n${cpp}\n\n${py}\n\n</Details>`],
        ['an opening tag over two lines', `<blockquote\nclass="spoiler">\n\n${cpp}\n\n${py}\n\n</blockquote>`],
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

    it('pairs after a comment and an indented fence', () => {
        const before = '<!-- <details> -->\n- item\n\n  ```\n  x\n  ```';
        expect(splitLessonMarkdown(`${before}\n${cpp}\n${py}`)).toEqual([{ kind: 'md', text: before }, tabs]);
    });

    it('still pairs after a closed spoiler', () => {
        const spoiler = '<blockquote class="spoiler">\nx\n</blockquote>';
        expect(splitLessonMarkdown(`${spoiler}\n${cpp}\n${py}`)).toEqual([{ kind: 'md', text: spoiler }, tabs]);
    });

    const visual = '```visual\nsort bubble 5 2 4 1\n```';

    it('makes a visual segment between text and a pair', () => {
        expect(splitLessonMarkdown(`A\n\n${visual}\n\n${cpp}\n${py}\n\nB`)).toEqual([
            { kind: 'md', text: 'A\n' },
            { kind: 'visual', spec: 'sort bubble 5 2 4 1', visual: { type: 'sort', sort: 'bubble', values: [5, 2, 4, 1] } },
            tabs,
            { kind: 'md', text: '\nB' },
        ]);
    });

    it.each([
        ['an unknown visual', '```visual\nsort bogo 1 2\n```'],
        ['a visual inside a spoiler', `<details>\n\n${visual}\n\n</details>`],
    ])('leaves %s as a code block', (_, source) => {
        expect(splitLessonMarkdown(source)).toEqual([{ kind: 'md', text: source }]);
    });
});

import { emptyStatement, joinStatement, parseStatement, type StatementParts } from '@/lib/statement';

/** Every box filled: the whole plan format. */
const fullParts = (): StatementParts => ({
    story: 'Tính tổng hai số nguyên.',
    input: '+ Hai số.',
    output: '+ Tổng.',
    limits: '~n \\le 1000~',
    subtaskText: '',
    subtasks: [{ points: '30%', condition: '~n \\le 1000~' }],
    examples: [{ input: '2 3', output: '5', note: 'Tổng của 2 và 3.' }],
    notes: 'Điểm tối đa là 30%.',
});

/** The standard text `fullParts()` must join into, written out by hand. */
const standardText = [
    'Tính tổng hai số nguyên.',
    '',
    '## Dữ liệu vào',
    '',
    '+ Hai số.',
    '',
    '## Dữ liệu ra',
    '',
    '+ Tổng.',
    '',
    '## Ràng buộc',
    '',
    '~n \\le 1000~',
    '',
    '## Subtask',
    '',
    '| Subtask | Điểm | Điều kiện |',
    '|---|---|---|',
    '| 1 | 30% | ~n \\le 1000~ |',
    '',
    '## Ví dụ',
    '',
    '### Input',
    '',
    '```',
    '2 3',
    '```',
    '',
    '### Output',
    '',
    '```',
    '5',
    '```',
    '',
    '### Giải thích',
    '',
    'Tổng của 2 và 3.',
    '',
    '## Ghi chú',
    '',
    'Điểm tối đa là 30%.',
].join('\n');

describe('joinStatement', () => {
    it('joins full parts into the standard text', () => {
        expect(joinStatement(fullParts())).toBe(standardText);
    });

    it('gives the empty statement an empty text', () => {
        expect(joinStatement(emptyStatement())).toBe('');
    });

    it('leaves out blank parts and their headings', () => {
        expect(
            joinStatement({ ...fullParts(), limits: '   ', subtasks: [], examples: [], notes: '' }),
        ).toBe(
            [
                'Tính tổng hai số nguyên.',
                '',
                '## Dữ liệu vào',
                '',
                '+ Hai số.',
                '',
                '## Dữ liệu ra',
                '',
                '+ Tổng.',
            ].join('\n'),
        );
    });

    it('numbers the example headings when there is more than one example', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [
                { input: '1 2', output: '3', note: '' },
                { input: '4 5', output: '9', note: 'Tổng là 9.' },
            ],
        };
        expect(joinStatement(parts)).toBe(
            [
                'Đề.',
                '',
                '## Ví dụ 1',
                '',
                '### Input',
                '',
                '```',
                '1 2',
                '```',
                '',
                '### Output',
                '',
                '```',
                '3',
                '```',
                '',
                '## Ví dụ 2',
                '',
                '### Input',
                '',
                '```',
                '4 5',
                '```',
                '',
                '### Output',
                '',
                '```',
                '9',
                '```',
                '',
                '### Giải thích',
                '',
                'Tổng là 9.',
            ].join('\n'),
        );
    });

    it('leaves out a blank example, a blank row and numbers what is left', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            subtaskText: 'Mỗi subtask độc lập.',
            subtasks: [
                { points: '', condition: '' },
                { points: '40%', condition: '' },
                { points: '', condition: 'Subtask 1.' },
            ],
            examples: [
                { input: '', output: '', note: '' },
                { input: '1 2', output: '3', note: '' },
            ],
        };
        expect(joinStatement(parts)).toBe(
            [
                'Đề.',
                '',
                '## Subtask',
                '',
                'Mỗi subtask độc lập.',
                '',
                '| Subtask | Điểm | Điều kiện |',
                '|---|---|---|',
                '| 1 | 40% |  |',
                '| 2 |  | Subtask 1. |',
                '',
                '## Ví dụ',
                '',
                '### Input',
                '',
                '```',
                '1 2',
                '```',
                '',
                '### Output',
                '',
                '```',
                '3',
                '```',
            ].join('\n'),
        );
    });

    it('escapes a pipe in a table cell without escaping it twice', () => {
        expect(
            joinStatement({
                ...emptyStatement(),
                story: 'Đề.',
                subtasks: [{ points: '30%', condition: 'a | b' }, { points: '40%', condition: 'a \\| b' }],
            }),
        ).toBe(
            [
                'Đề.',
                '',
                '## Subtask',
                '',
                '| Subtask | Điểm | Điều kiện |',
                '|---|---|---|',
                '| 1 | 30% | a \\| b |',
                '| 2 | 40% | a \\| b |',
            ].join('\n'),
        );
    });

    it('uses ~~~ as the fence when the text already holds ```', () => {
        expect(
            joinStatement({
                ...emptyStatement(),
                story: 'Đề.',
                examples: [{ input: '```\nx\n```', output: '5', note: '' }],
            }),
        ).toBe(
            [
                'Đề.',
                '',
                '## Ví dụ',
                '',
                '### Input',
                '',
                '~~~',
                '```',
                'x',
                '```',
                '~~~',
                '',
                '### Output',
                '',
                '```',
                '5',
                '```',
            ].join('\n'),
        );
    });
});

describe('parseStatement: standard format', () => {
    it('reads the standard text back into its parts', () => {
        expect(parseStatement(standardText)).toEqual({ parts: fullParts(), standard: true });
    });

    it('reads a statement with no heading at all as one story', () => {
        expect(parseStatement('  Tính tổng.  \n\n\n')).toEqual({
            parts: { ...emptyStatement(), story: 'Tính tổng.' },
            standard: true,
        });
    });

    it('round trips full parts', () => {
        const parts = fullParts();
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips a story only', () => {
        const parts: StatementParts = { ...emptyStatement(), story: 'Đề chỉ có một đoạn.' };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips three examples with a note on the second only', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [
                { input: '1 2', output: '3', note: '' },
                { input: '4 5', output: '9', note: 'Tổng là 9.' },
                { input: '7 8', output: '15', note: '' },
            ],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips an example whose text holds ```', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [{ input: '```\nx\n```', output: '5', note: '' }],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips an example with an empty line in the middle and leading spaces', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [{ input: '  x\n\ny  \n\n', output: '  y\n5', note: '' }],
        };
        const expected: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [{ input: '  x\n\ny', output: '  y\n5', note: '' }],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts: expected, standard: true });
    });

    it('round trips a cell with a pipe', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            subtasks: [{ points: '30%', condition: 'a | b' }],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips an example output line ## Dữ liệu into inside the fence', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [{ input: '2 3', output: '## Dữ liệu vào\n5', note: '' }],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });
});

describe('parseStatement: legacy headings', () => {
    it('splits a DMOJ style statement written with ## headings', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Tính tổng.',
            input: '+ Hai số.',
            output: '+ Tổng.',
            examples: [{ input: '2 3', output: '5', note: '' }],
        };
        const markdown = [
            'Tính tổng.',
            '',
            '##Dữ liệu:',
            '+ Hai số.',
            '##Kết quả:',
            '+ Tổng.',
            '##Sample input 1:',
            '2 3',
            '##Sample output 1:',
            '5',
        ].join('\n');
        expect(parseStatement(markdown)).toEqual({ parts, standard: false });
    });

    it('splits ## Input, ## Output, ## Ví dụ with ### Dữ liệu vào / ra / Giải thích', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề bài',
            input: '+ Hai số.',
            output: '+ Tổng.',
            examples: [{ input: '2 3', output: '5', note: 'Tổng là 5.' }],
        };
        const markdown = [
            'Đề bài',
            '',
            '## Input',
            '',
            '+ Hai số.',
            '',
            '## Output',
            '',
            '+ Tổng.',
            '',
            '## Ví dụ',
            '',
            '### Dữ liệu vào',
            '',
            '```',
            '2 3',
            '```',
            '',
            '### Dữ liệu ra',
            '',
            '```',
            '5',
            '```',
            '',
            '### Giải thích',
            '',
            'Tổng là 5.',
        ].join('\n');
        expect(parseStatement(markdown)).toEqual({ parts, standard: false });
    });

    it('puts a trailing Giải thích after two examples in notes', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề bài',
            examples: [
                { input: '1 2', output: '3', note: '' },
                { input: '4 5', output: '9', note: '' },
            ],
            notes: 'Đáp án đúng.',
        };
        const markdown = [
            'Đề bài',
            '',
            '## Example 1',
            '',
            '### Input',
            '',
            '1 2',
            '',
            '### Output',
            '',
            '3',
            '',
            '## Example 2',
            '',
            '### Input',
            '',
            '4 5',
            '',
            '### Output',
            '',
            '9',
            '',
            '## Giải thích',
            '',
            'Đáp án đúng.',
        ].join('\n');
        expect(parseStatement(markdown)).toEqual({ parts, standard: false });
    });

    it('keeps the line **Yêu cầu:** when the story has a ## Yêu cầu heading', () => {
        const markdown = ['Đề.', '', '## Yêu cầu', '', 'Đi tìm x.'].join('\n');
        const first = parseStatement(markdown);
        expect(first?.parts.story).toBe('Đề.\n\n**Yêu cầu:**\n\nĐi tìm x.');
        expect(first?.standard).toBe(false);
        const again = parseStatement(joinStatement(first?.parts ?? emptyStatement()));
        expect(again?.parts).toEqual(first?.parts);
    });

    it('takes the <br> line ends out of an unfenced sample', () => {
        const markdown = [
            '## Ví dụ',
            '',
            '### Input',
            '',
            '2 3<br>',
            '',
            '### Output',
            '',
            '5<br/>',
        ].join('\n');
        expect(parseStatement(markdown)).toEqual({
            parts: { ...emptyStatement(), examples: [{ input: '2 3', output: '5', note: '' }] },
            standard: false,
        });
    });
});

describe('parseStatement: gives up', () => {
    it('gives up on an unknown heading', () => {
        expect(parseStatement(['Đề.', '', '## Cách nộp bài', '', 'Nộp file.'].join('\n'))).toBeNull();
    });

    it('gives up on a sample input without its output', () => {
        expect(parseStatement(['## Sample input 1:', '', '2 3'].join('\n'))).toBeNull();
    });

    it('gives up on an image inside a sample', () => {
        expect(parseStatement(['## Ví dụ', '', '![ảnh](https://claoj.edu.vn/a.png)'].join('\n'))).toBeNull();
    });

    it('gives up on two Ràng buộc sections', () => {
        const markdown = [
            'Đề.',
            '',
            '## Ràng buộc',
            '',
            '~n \\le 1000~',
            '',
            '## Ràng buộc',
            '',
            '~n \\le 1000~',
        ].join('\n');
        expect(parseStatement(markdown)).toBeNull();
    });

    it('gives up on a story heading after the story', () => {
        expect(parseStatement(['Đề.', '', '## Đề bài', '', 'Nội dung.'].join('\n'))).toBeNull();
    });

    it('keeps the text after a sample as the note of the example', () => {
        const split = parseStatement([
            '## Ví dụ',
            '',
            '### Input',
            '',
            '```\n2 3\n```',
            '',
            '### Output',
            '',
            '```\n5\n```',
            '',
            'Đó là ví dụ.',
        ].join('\n'));
        expect(split?.parts.examples[0].note).toBe('Đó là ví dụ.');
    });
});

describe('parseStatement: a text part keeps its Markdown', () => {
    it('keeps formulas, bold, a table and a code block in Dữ liệu vào', () => {
        const body = [
            'Cho ~N~ và ~K~.',
            '',
            '**Định dạng:**',
            '',
            '| Subtask | Điểm |',
            '|---|---|',
            '| 1 | 30% |',
            '',
            '```',
            '1 2',
            '```',
        ].join('\n');
        const markdown = ['Đề.', '', '## Dữ liệu vào', '', body].join('\n');
        expect(parseStatement(markdown)?.parts.input).toBe(body);
    });

    it('keeps the Markdown of Dữ liệu ra as it was written', () => {
        const body = 'In ra ~N~ dòng, **đúng** thứ tự.';
        expect(parseStatement(['Đề.', '', '## Kết quả', '', body].join('\n'))?.parts.output).toBe(body);
    });

    it('round trips a code block in the story', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề:\n\n```\n2 3\n```\n\nHết.',
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips a code block in Ghi chú', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            notes: 'Xem:\n\n~~~\n2 3\n~~~',
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('round trips a code block in the note of an example', () => {
        const parts: StatementParts = {
            ...emptyStatement(),
            story: 'Đề.',
            examples: [{ input: '2 3', output: '5', note: '```\nx\n```' }],
        };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });

    it('keeps a whole-line **text** it does not know as an ordinary line', () => {
        const markdown = ['Đề.', '', '**Hướng dẫn**', '', 'Nội dung tiếp.'].join('\n');
        expect(parseStatement(markdown)?.parts.story).toBe('Đề.\n\n**Hướng dẫn**\n\nNội dung tiếp.');
    });

    it('splits the samples written as indented code', () => {
        const markdown = [
            'Đề.',
            '',
            '##Sample Input',
            '',
            '    2 3',
            '',
            '##Sample Output',
            '',
            '    5',
        ].join('\n');
        expect(parseStatement(markdown)).toEqual({
            parts: {
                ...emptyStatement(),
                story: 'Đề.',
                examples: [{ input: '2 3', output: '5', note: '' }],
            },
            standard: false,
        });
    });

    it('keeps a long whole-line **text** as an ordinary sentence', () => {
        const sentence = '**Lưu ý: Nếu có nhiều ID cùng khoảng thời gian thì xuất ID đầu tiên.**';
        const markdown = ['Đề.', '', '## Kết quả', '', 'Một dòng.', '', sentence].join('\n');
        expect(parseStatement(markdown)?.parts.output).toBe(`Một dòng.\n\n${sentence}`);
    });

    it('takes a code sample and the text after it apart', () => {
        const markdown = [
            'Đề.',
            '',
            '## Ví dụ',
            '',
            '### Input',
            '',
            '```',
            '2 3',
            '```',
            '',
            '### Output',
            '',
            '```',
            '5',
            '```',
            '',
            '**Giải thích ví dụ**: 2 + 3 = 5.',
        ].join('\n');
        expect(parseStatement(markdown)?.parts.examples[0]).toEqual({
            input: '2 3',
            output: '5',
            note: '**Giải thích ví dụ**: 2 + 3 = 5.',
        });
    });

    it('keeps a whole-line **text** it goes on to say as it was written', () => {
        expect(parseStatement(['Đề.', '', '**Yêu cầu:** Tìm x.'].join('\n'))?.parts.story).toBe(
            'Đề.\n\n**Yêu cầu:** Tìm x.',
        );
    });

    it('gives up on an example opener with text of its own', () => {
        expect(parseStatement(['## Ví dụ 1', '', 'Đây là ví dụ.', '', '### Input', '', '2 3'].join('\n'))).toBeNull();
    });
});

describe('parseStatement: the shapes the old statements use', () => {
    it('reads one example under two headings', () => {
        const markdown = [
            '## Ví dụ',
            '',
            '### Ví dụ 1',
            '',
            '### Input',
            '',
            '```\n2 3\n```',
            '',
            '### Output',
            '',
            '```\n5\n```',
        ].join('\n');
        expect(parseStatement(markdown)?.parts.examples).toHaveLength(1);
    });

    it('takes an indented sample as the example and the credit after it as Ghi chú', () => {
        const markdown = [
            '##Sample Input',
            '',
            '    2 3',
            '',
            '##Sample Output',
            '',
            '    5',
            '',
            '<i>Nguồn: SPOJ</i>',
        ].join('\n');
        const split = parseStatement(markdown);
        expect(split?.parts.examples[0]).toEqual({ input: '2 3', output: '5', note: '' });
        expect(split?.parts.notes).toBe('<i>Nguồn: SPOJ</i>');
    });

    it('keeps a bold line in the story of an already standard text', () => {
        const parts = { ...emptyStatement(), story: 'Đề.\n\n**Lưu ý:** đọc kỹ.' };
        expect(parseStatement(joinStatement(parts))).toEqual({ parts, standard: true });
    });
});

describe('parseStatement: words on a heading line', () => {
    const withHeadings = (input: string, output: string, story = 'Tính tổng.') =>
        `${story}\n\n## Input\n\nHai số.\n\n## Output\n\nTổng.\n\n${input}\n\n2 3\n\n${output}\n\n5`;

    it('gives up when a file name stands only in the heading', () => {
        expect(parseStatement(withHeadings('### GCD.INP', '### GCD.OUT'))).toBeNull();
    });

    it('splits when the file names are in the text too', () => {
        const parsed = parseStatement(withHeadings('### GCD.INP', '### GCD.OUT', 'Đọc GCD.INP, ghi GCD.OUT.'));
        expect(parsed?.parts.examples).toEqual([{ input: '2 3', output: '5', note: '' }]);
    });

    it('gives up when a limit or a score is written on the heading', () => {
        expect(parseStatement('Đề.\n\n## Giới hạn: ~n \\le 10^5~\n\nThời gian 1 giây.')).toBeNull();
        expect(parseStatement('Đề.\n\n## Subtask 1 (30%)\n\nDễ.')).toBeNull();
    });
});

describe('parseStatement: text that old statements put under another heading', () => {
    const body = 'Đề.\n\n## Input\n\nHai số.\n\n## Output\n\nTổng.\n\n';
    const sample = '## Sample input\n\n```\n2 3\n```\n\n## Sample output\n\n```\n5\n```\n';

    it('moves a list of scores from Ràng buộc to Subtask', () => {
        const scores = '- Subtask 1 (30%): ~n \\le 100~\n- Subtask 2 (70%): không có ràng buộc gì thêm.';
        const parts = parseStatement(`${body}## Ràng buộc\n\n${scores}\n\n${sample}`)?.parts;
        expect(parts?.subtaskText).toBe(scores);
        expect(parts?.limits).toBe('');
    });

    it('leaves Ràng buộc alone when it also holds a plain limit', () => {
        const limits = '- ~n \\le 100~\n- 30% số test có ~n \\le 10~';
        const parts = parseStatement(`${body}## Ràng buộc\n\n${limits}\n\n${sample}`)?.parts;
        expect(parts?.limits).toBe(limits);
        expect(parts?.subtaskText).toBe('');
    });

    it('puts a credit under the last sample in Ghi chú, not in its explanation', () => {
        const parts = parseStatement(`${body}${sample}\n2 + 3 = 5\n\n*Nguồn: COCI 2006*`)?.parts;
        expect(parts?.examples).toEqual([{ input: '2 3', output: '5', note: '2 + 3 = 5' }]);
        expect(parts?.notes).toBe('*Nguồn: COCI 2006*');
    });

    it('puts a credit under the last part in Ghi chú', () => {
        const parts = parseStatement(`${body}${sample}\n## Giới hạn\n\n- ~n \\le 9~\n\n<i>Nguồn: Trại hè 2019</i>`)?.parts;
        expect(parts?.limits).toBe('- ~n \\le 9~');
        expect(parts?.notes).toBe('<i>Nguồn: Trại hè 2019</i>');
    });

    it('keeps the blank lines of the text after a sample, without its own label', () => {
        const note = parseStatement(`${body}${sample}\n**Giải thích:** 2 + 3 = 5.\n\nMột đoạn nữa.\n\n---`)?.parts.examples[0].note;
        expect(note).toBe('2 + 3 = 5.\n\nMột đoạn nữa.\n\n---');
    });

    it('keeps the indent of the first line, so a list stays on one level', () => {
        const input = '  - Dòng 1: ~n~.\n  - Dòng 2: ~m~.';
        const text = `Đề.\n\n## Input\n\n${input}\n\n## Output\n\n    12\n\n${sample}`;
        const parts = parseStatement(text)?.parts;
        expect(parts?.input).toBe(input);
        expect(parts?.output).toBe('    12');
        expect(parseStatement(joinStatement(parts!))).toEqual({ parts, standard: true });
    });
});

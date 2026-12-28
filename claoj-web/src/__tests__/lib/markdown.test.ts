import { normalizeDmojMarkdown } from '@/lib/markdown';

describe('normalizeDmojMarkdown: LaTeX delimiters', () => {
    it('converts \\(...\\) in a line', () => {
        expect(normalizeDmojMarkdown('cho \\(n\\) và \\( a_i \\le 5 \\).')).toBe('cho $n$ và $a_i \\le 5$.');
    });

    it('puts \\[...\\] in a block of its own', () => {
        expect(normalizeDmojMarkdown('\\[\nx = 1\n\\]')).toBe('$$\nx = 1\n$$');
        expect(normalizeDmojMarkdown('Ta có \\[x = 1\\] nên đúng')).toBe('Ta có \n$$\nx = 1\n$$\nnên đúng');
        expect(normalizeDmojMarkdown('xét `a` \\[x\\]')).toBe('xét `a` \n$$\nx\n$$');
    });

    it('keeps a block inside its list item', () => {
        expect(normalizeDmojMarkdown('- \\[x\\]\n- b')).toBe('- $$\n  x\n  $$\n- b');
        expect(normalizeDmojMarkdown('1. a\n   \\[\n   x\n   \\]\n2. b')).toBe('1. a\n   $$\n   x\n   $$\n2. b');
    });

    it.each([
        'mảng A\\[\\] và A\\[i\\]',
        '$$\n\\begin{cases} a \\\\[4pt] b \\end{cases}\n$$',
        '`\\(x\\)`',
        '```\n\\[x\\]\n```',
        '\\(mở `a` đóng\\)',
        '\\(mở\n\nđóng\\)',
        'một \\( thôi',
    ])('leaves %j alone', (text) => {
        expect(normalizeDmojMarkdown(text)).toBe(text);
    });

    it('stays fast on hostile input', () => {
        const start = performance.now();
        normalizeDmojMarkdown('\\('.repeat(100_000));
        normalizeDmojMarkdown('\\[x'.repeat(100_000));
        normalizeDmojMarkdown('\\[x\\] '.repeat(50_000));
        expect(performance.now() - start).toBeLessThan(1500);
    });
});

describe('normalizeDmojMarkdown: inline math', () => {
    it('converts ~x~ on one line', () => {
        expect(normalizeDmojMarkdown('cho ~n~ và ~k~')).toBe('cho $n$ và $k$');
    });

    it('converts a \\begin...\\end formula that spans several lines', () => {
        const text = 'sao cho ~\r\n\\begin{cases}\r\na \\le b \\\\\r\na+b = N\r\n\\end{cases}\r\n~\r\n\r\nTa duyệt ~a~';
        expect(normalizeDmojMarkdown(text)).toBe(
            'sao cho $\\begin{cases} a \\le b \\\\ a+b = N \\end{cases}$\r\n\r\nTa duyệt $a$',
        );
    });

    it('drops the >! quote marks inside a multi-line formula', () => {
        expect(normalizeDmojMarkdown('>!~A=\\begin{bmatrix}\n>!1 & 1\\\\\n>!\\end{bmatrix}~')).toBe(
            '>!$A=\\begin{bmatrix} 1 & 1\\\\ \\end{bmatrix}$',
        );
    });

    it('does not pair tildes across lines without a \\begin...\\end formula', () => {
        const text = 'khoảng ~ 5\nđến ~ 6';
        expect(normalizeDmojMarkdown(text)).toBe(text);
    });

    it('does not swallow $$ display math or a blank line between two tildes', () => {
        const display = '~ mở\n$$\n\\begin{cases} a \\end{cases}\n$$\nđóng ~';
        expect(normalizeDmojMarkdown(display)).toBe(display);
        const blank = '~ mở\n\n\\begin{cases} a \\end{cases} ~';
        expect(normalizeDmojMarkdown(blank)).toBe(blank);
    });

    it('keeps an escaped dollar sign from closing the formula', () => {
        expect(normalizeDmojMarkdown('mỗi ngày ~5\\$~, giá ~20\\$~')).toBe(
            'mỗi ngày $5\\text{\\textdollar}$, giá $20\\text{\\textdollar}$',
        );
    });

    describe('long lists may wrap', () => {
        const B = '\\allowbreak ';

        it('after each comma', () => {
            const list = Array.from({ length: 15 }, (_, i) => i + 1);
            expect(normalizeDmojMarkdown(`~${list.join(', ')}~`)).toBe(`$${list.join(`,${B} `)}$`);
        });

        it('between tuples rather than inside one', () => {
            expect(normalizeDmojMarkdown('~(1, 2, 1); (1, 2, 2); (1, 3, 1); (2, 1, 2); (3, 1, 1)~')).toBe(
                `$(1, 2, 1);${B} (1, 2, 2);${B} (1, 3, 1);${B} (2, 1, 2);${B} (3, 1, 1)$`,
            );
        });

        it('inside the brackets when there is no other place', () => {
            expect(normalizeDmojMarkdown('~max(a_l, a_{l+1}, ..., a_r).min(b_l, b_{l+1}, ..., b_r)~')).toBe(
                `$max(a_l,${B} a_{l+1},${B} ...,${B} a_r).min(b_l,${B} b_{l+1},${B} ...,${B} b_r)$`,
            );
        });

        it('but not in short formulas, groups, spacing commands or numbers', () => {
            expect(normalizeDmojMarkdown('~(l, r)~')).toBe('$(l, r)$');
            const text = '\\text{mot, hai, ba, bon, nam, sau}\\,x\\;y = 3,14 + 2,71';
            expect(normalizeDmojMarkdown(`~${text}~`)).toBe(`$${text}$`);
        });
    });

    it('still pairs the next tildes after a lone one', () => {
        expect(normalizeDmojMarkdown('khoảng ~ 5\nđến ~a~')).toBe('khoảng ~ 5\nđến $a$');
    });

    it('stays fast on hostile input', () => {
        const start = performance.now();
        normalizeDmojMarkdown('~\n' + '\\begin{'.repeat(50_000) + '~');
        normalizeDmojMarkdown('~\\begin{a}\\end{a}' + '\n'.repeat(200_000) + 'x~');
        expect(performance.now() - start).toBeLessThan(1000);
    });

    it('leaves strikethrough and code alone', () => {
        const text = '~~bỏ~~ `~x~`';
        expect(normalizeDmojMarkdown(text)).toBe(text);
    });
});

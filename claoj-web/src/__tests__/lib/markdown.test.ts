import { normalizeDmojMarkdown } from '@/lib/markdown';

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

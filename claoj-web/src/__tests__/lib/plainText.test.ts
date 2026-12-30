import { plainText } from '@/lib/plainText';

it('leaves the words of a Markdown text', () => {
    expect(plainText('## Lớp 9A\n\n**Tin học** và [bài tập](https://x.vn/a) `cin`\n\n- một\n- hai\n\n![logo](a.png)<br>')).toBe('Lớp 9A Tin học và bài tập cin một hai');
});

it('leaves arithmetic and names alone', () => {
    expect(plainText('3 * 4 * 5, a_b_c, x < y')).toBe('3 * 4 * 5, a_b_c, x < y');
});

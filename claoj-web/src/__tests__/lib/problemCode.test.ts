import { suggestCode, validCode } from '@/lib/problemCode';

it.each([
    ['Đường đi ngắn nhất', '', 'duong_di_ngan_nhat'],
    ['  A + B (bản 2)!', '', 'a_b_ban_2'],
    ['Dãy con tăng dài nhất có tổng lớn', '', 'day_con_tang_dai_nhat_co'],
    ['x'.repeat(40), '', 'x'.repeat(28)],
    ['Cây', 'lop_', 'lop_cay'],
    ['数学', '', ''],
    ['!!', 'lop_', 'lop_'],
])('suggests a code for %s', (name, prefix, code) => {
    expect(suggestCode(name, prefix)).toBe(code);
    if (code) expect(validCode(code)).toBe(true);
});

it.each(['', 'a-b', 'a b', 'đa', 'a'.repeat(29)])('takes no code %j', code => expect(validCode(code)).toBe(false));
it.each(['_a', 'A1', 'a'.repeat(28)])('takes the code %s', code => expect(validCode(code)).toBe(true));

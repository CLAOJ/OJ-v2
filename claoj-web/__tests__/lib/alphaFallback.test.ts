import postcss from 'postcss';
// eslint-disable-next-line @typescript-eslint/no-require-imports
const plugin = require('../../postcss-alpha-fallback.cjs');

const run = (css: string) => postcss([plugin()]).process(css, { from: undefined }).css.replace(/\s+/g, ' ');
const SUPPORTS = '@supports (color:color-mix(in lab, red, red))';

it('writes the alpha for browsers without color-mix, before the mixed colour', () => {
    const mixed = `${SUPPORTS}{.b{color:color-mix(in oklab, hsl(var(--w)) 5%, transparent)}}`;
    expect(run(`.a,.b{color:hsl(var(--w))}${mixed}`)).toBe(`.a,.b{color:hsl(var(--w))}.b{color:hsl(var(--w) / 5%)}${mixed}`);
});

it('does the same where the check is nested in the rule', () => {
    expect(run(`.b{color:hsl(var(--w));${SUPPORTS}{color:color-mix(in oklab,hsl(var(--w))12.5%,transparent)}}`))
        .toMatch(/color:hsl\(var\(--w\)\);\s*color:hsl\(var\(--w\) \/ 12\.5%\);\s*@supports/);
});

it('leaves other mixes alone', () => {
    const css = `${SUPPORTS}{.b{color:color-mix(in oklab, currentcolor 50%, transparent)}}`;
    expect(run(css)).toBe(css);
});

import type { Element, ElementContent, Root } from 'hast';
import rehypeSuperscript from '@/lib/rehypeSuperscript';

const el = (tagName: string, children: (ElementContent | string)[], className?: string[]): Element => ({
    type: 'element', tagName, properties: className ? { className } : {},
    children: children.map((c) => (typeof c === 'string' ? { type: 'text', value: c } : c)),
});
const html = (node: Root | ElementContent): string => {
    if (node.type === 'text') return node.value;
    if (!('children' in node)) return '';
    const inner = (node.children as ElementContent[]).map(html).join('');
    return node.type === 'element' ? `<${node.tagName}>${inner}</${node.tagName}>` : inner;
};
const draw = (...children: Element[]) => {
    const tree: Root = { type: 'root', children };
    rehypeSuperscript()(tree);
    return html(tree);
};

it('draws a run of superscripts as one <sup>', () => {
    expect(draw(el('p', ['đến ', el('code', ['10¹⁸']), ' và 2ᵏ⁻¹.']))).toBe('<p>đến <code>10<sup>18</sup></code> và 2<sup>k−1</sup>.</p>');
    expect(draw(el('td', [el('code', ['O(n² × 2ⁿ)'])]))).toBe('<td><code>O(n<sup>2</sup> × 2<sup>n</sup>)</code></td>');
});

it('leaves code blocks, math and subscripts alone', () => {
    const same = [el('pre', [el('code', ['// 10¹⁸'])]), el('code', ['x²'], ['language-math', 'math-inline']), el('p', ['Sᵢ, a₂, 1º'])];
    const before = same.map(html).join('');
    expect(draw(...same)).toBe(before);
});

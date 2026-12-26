import type { Element, ElementContent, Root } from 'hast';

const SUPERSCRIPTS = /([¹²³⁰ⁱ⁴-ⁿʰ-ʸᴬ-ᵡᶜᶻ]+)/;

/**
 * Draws Unicode superscripts (10¹⁸, 2ᵏ⁻¹) as `<sup>`. Code fonts set them small and far
 * apart, and some phones take ¹ and ⁸ from two different fonts. Code blocks and math stay.
 */
export default function rehypeSuperscript() {
    const split = (parent: Root | Element) => {
        parent.children = (parent.children as ElementContent[]).flatMap((node): ElementContent[] => {
            if (node.type === 'element' && node.tagName !== 'pre' && !String(node.properties.className ?? '').includes('math')) split(node);
            if (node.type !== 'text') return [node];
            return node.value.split(SUPERSCRIPTS).flatMap((value, i): ElementContent[] => {
                if (!value) return [];
                if (i % 2 === 0) return [{ type: 'text', value }];
                return [{ type: 'element', tagName: 'sup', properties: {}, children: [{ type: 'text', value: value.normalize('NFKD') }] }];
            });
        });
    };
    return split;
}

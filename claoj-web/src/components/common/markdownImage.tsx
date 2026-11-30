import type { ImgHTMLAttributes } from 'react';

type Props = ImgHTMLAttributes<HTMLImageElement> & { node?: unknown };

// react-markdown hands every renderer its AST node; it must not reach the DOM.
// Off-screen post images are the heaviest thing on the homepage, so they wait.
export function MarkdownImage({ node, loading = 'lazy', decoding = 'async', ...props }: Props) {
    return <img loading={loading} decoding={decoding} {...props} />;
}

'use client';

import ReactMarkdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';
import remarkMath from 'remark-math';
import rehypeKatex from 'rehype-katex';
import rehypeRaw from 'rehype-raw';
import rehypeSanitize from 'rehype-sanitize';
import 'katex/dist/katex.min.css';
import { normalizeDmojMarkdown } from '@/lib/markdown';
import { markdownSanitizeSchema } from '@/lib/markdownSanitize';
import rehypeSuperscript from '@/lib/rehypeSuperscript';
import CodeBlock from '@/components/common/CodeBlock';
import Spoiler from '@/components/common/Spoiler';
import { MarkdownImage } from '@/components/common/markdownImage';
import { cn } from '@/lib/utils';

interface MarkdownProps {
    content: string;
    /** User-written content (comments): raw HTML is not rendered. */
    safe?: boolean;
    className?: string;
}

function hasSpoilerClass(className: unknown): boolean {
    if (Array.isArray(className)) return className.includes('spoiler');
    return typeof className === 'string' && /\bspoiler\b/.test(className);
}

const components: Components = {
    // DMOJ marks reference-solution spoilers with `<blockquote class="spoiler">`.
    // normalizeDmojMarkdown keeps that wrapper and rehype-raw turns it into a real
    // element; render those as a collapsible Spoiler, everything else as a quote.
    blockquote({ node, children, ...props }) {
        const className = node?.properties?.className;
        if (hasSpoilerClass(className)) return <Spoiler>{children}</Spoiler>;
        return <blockquote {...props}>{children}</blockquote>;
    },
    img: MarkdownImage,
    pre: CodeBlock,
};

export default function Markdown({ content, safe, className }: MarkdownProps) {
    return (
        <div className={cn('prose dark:prose-invert max-w-none text-foreground', className)}>
            <ReactMarkdown
                remarkPlugins={[[remarkGfm, { singleTilde: false }], remarkMath]}
                // rehype-raw must run before rehype-katex: it parses the raw
                // `<blockquote class="spoiler">` HTML into the tree, then katex
                // processes any math inside. Editorials are authored by trusted
                // problem setters (same trust tier as full-markup statements).
                // safe: anyone can write it, so HTML stays text (react-markdown
                // drops raw HTML without rehype-raw and filters unsafe URLs).
                rehypePlugins={safe ? [rehypeSuperscript, [rehypeKatex, { strict: false }]] : [rehypeRaw, [rehypeSanitize, markdownSanitizeSchema], rehypeSuperscript, [rehypeKatex, { strict: false }]]}
                components={components}
            >
                {normalizeDmojMarkdown(content)}
            </ReactMarkdown>
        </div>
    );
}

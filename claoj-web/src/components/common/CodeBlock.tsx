'use client';

import { Children, createContext, isValidElement, useContext, useEffect, useRef, useState, type HTMLAttributes, type ReactNode } from 'react';
import dynamic from 'next/dynamic';
import { useTranslations } from 'next-intl';
import { Check, Copy } from 'lucide-react';
import { cn } from '@/lib/utils';

// The tags HighlightedCode registers; listed here so only a tagged block downloads it.
const LANGUAGES = new Set(['cpp', 'c++', 'c', 'python', 'py', 'java', 'pascal']);

const PlainPre = createContext<ReactNode>(null);

function Plain() {
    return <>{useContext(PlainPre)}</>;
}

// The plain block stays on screen (and in the server HTML) until the highlighter
// arrives, and for good if its chunk fails to load.
const HighlightedCode = dynamic(
    () => import('./HighlightedCode').catch(() => ({ default: Plain })),
    { ssr: false, loading: Plain },
);

/** The code and language of a tagged block, or null to leave it as it is. */
function parse(children: ReactNode) {
    const [child, ...rest] = Children.toArray(children);
    if (rest.length > 0 || !isValidElement<{ className?: string; children?: ReactNode }>(child)) return null;
    const language = /(?:^|\s)language-(\S+)/.exec(child.props.className ?? '')?.[1];
    const parts = [child.props.children].flat();
    // Markup inside the code (raw HTML in editorials) would be lost, so keep it plain.
    if (!language || !LANGUAGES.has(language) || !parts.every((p) => typeof p === 'string')) return null;
    return { language, code: parts.join('').replace(/\n$/, '') };
}

/** Drop-in for react-markdown's `pre`: colours code tagged with a known language. */
// `node` is react-markdown's; everything else is the author's (id, title, …) and stays.
// eslint-disable-next-line @typescript-eslint/no-unused-vars
export default function CodeBlock({ children, node, ...props }: HTMLAttributes<HTMLElement> & { node?: unknown }) {
    const t = useTranslations('Common');
    // What was copied, not a flag: the button resets by itself when the code changes.
    const [copied, setCopied] = useState<string | null>(null);
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

    useEffect(() => () => {
        if (timer.current) clearTimeout(timer.current);
    }, []);

    const tagged = parse(children);
    if (!tagged) return <pre {...props}>{children}</pre>;

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(tagged.code);
            setCopied(tagged.code);
            if (timer.current) clearTimeout(timer.current);
            timer.current = setTimeout(() => setCopied(null), 1500);
        } catch {
            // Clipboard API unavailable (insecure context): leave the label as-is.
        }
    };

    const isCopied = copied === tagged.code;
    const label = isCopied ? t('copied') : t('copy');

    return (
        <div {...props} className={cn('group relative', props.className)}>
            <button
                type="button"
                onClick={copy}
                aria-label={label}
                title={label}
                className="absolute right-2 top-2 z-10 rounded border bg-card/90 h-10 w-10 inline-flex items-center justify-center md:h-auto md:w-auto md:p-1.5 text-muted-foreground opacity-100 transition-opacity hover:text-primary focus:opacity-100 focus-visible:opacity-100 md:opacity-0 md:group-hover:opacity-100 md:group-focus-within:opacity-100 print:hidden"
            >
                {isCopied ? <Check size={14} /> : <Copy size={14} />}
            </button>
            <PlainPre.Provider value={<pre>{children}</pre>}>
                <HighlightedCode code={tagged.code} language={tagged.language} />
            </PlainPre.Provider>
        </div>
    );
}

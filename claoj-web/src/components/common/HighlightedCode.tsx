'use client';

import SyntaxHighlighter from 'react-syntax-highlighter/dist/esm/prism-light';
import c from 'react-syntax-highlighter/dist/esm/languages/prism/c';
import cpp from 'react-syntax-highlighter/dist/esm/languages/prism/cpp';
import java from 'react-syntax-highlighter/dist/esm/languages/prism/java';
import pascal from 'react-syntax-highlighter/dist/esm/languages/prism/pascal';
import python from 'react-syntax-highlighter/dist/esm/languages/prism/python';
import { vscDarkPlus } from 'react-syntax-highlighter/dist/esm/styles/prism';

Object.entries({ c, cpp, java, pascal, python }).forEach(([name, grammar]) =>
    SyntaxHighlighter.registerLanguage(name, grammar));
SyntaxHighlighter.alias({ cpp: ['c++'], python: ['py'] });

export default function HighlightedCode({ code, language }: { code: string; language: string }) {
    return (
        <SyntaxHighlighter
            language={language}
            style={vscDarkPlus}
            // A shadow, not a border: it marks the edge on the dark theme without moving anything.
            customStyle={{ margin: '1.5rem 0', borderRadius: '0.375rem', boxShadow: '0 0 0 1px hsl(var(--border))' }}
        >
            {code}
        </SyntaxHighlighter>
    );
}

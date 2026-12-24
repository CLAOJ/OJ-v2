import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import ts from 'typescript';

// Problem statements and blog posts are stored as written, and any user with
// enough solved problems can post, so this schema is what stops stored XSS.
// Comments are stored the same way and rendered with `safe`: raw HTML stays text.
// The plugins are ESM-only, which Jest cannot load: render in a plain node process.
function render(markdown: string[], safe = false): string[] {
    const schema = ts.transpile(readFileSync(join(process.cwd(), 'src/lib/markdownSanitize.ts'), 'utf8'), {
        module: ts.ModuleKind.ESNext,
        target: ts.ScriptTarget.ES2022,
    });
    const script = `${schema}
        import { createElement } from 'react';
        import { renderToStaticMarkup } from 'react-dom/server';
        import ReactMarkdown from 'react-markdown';
        import remarkGfm from 'remark-gfm';
        import remarkMath from 'remark-math';
        import rehypeRaw from 'rehype-raw';
        import rehypeSanitize from 'rehype-sanitize';
        import rehypeKatex from 'rehype-katex';
        const props = {
            remarkPlugins: [[remarkGfm, { singleTilde: false }], remarkMath],
            rehypePlugins: [...(${safe} ? [] : [rehypeRaw, [rehypeSanitize, markdownSanitizeSchema]]), [rehypeKatex, { strict: false }]],
        };
        const input = JSON.parse(process.argv[1]);
        console.log(JSON.stringify(input.map((md) => renderToStaticMarkup(createElement(ReactMarkdown, props, md)))));`;
    return JSON.parse(execFileSync(process.execPath, ['--input-type=module', '-e', script, JSON.stringify(markdown)], { encoding: 'utf8' }));
}

it.each([false, true])('strips scripts, event handlers and javascript: links (safe: %p)', (safe) => {
    const attacks = [
        '<script>alert(1)</script>',
        '<<b>script>alert(1)</script>',
        '<img src="x.png" onerror="alert(1)">',
        '<svg onload="alert(1)"></svg>',
        '<iframe src="https://example.com"></iframe>',
        '<a href="javascript:alert(1)">x</a>',
        '<a href="java&#115;cript:alert(1)">x</a>',
        '[x](javascript:alert(1))',
        '[x](javascript&colon;alert(1))',
        '<p style="position:fixed">x</p>',
        '<form action="https://example.com"><button formaction="javascript:alert(1)">x</button></form>',
        '```\n</code></pre><script>alert(1)</script>\n```',
        '&lt;script&gt;alert(1)&lt;/script&gt;',
    ];
    for (const html of render(attacks, safe)) {
        expect(html).not.toMatch(/<(script|svg|iframe|form|button|style)\b/i);
        expect(html).not.toMatch(/<[^>]*\s(on\w+|style|formaction)=/i);
        expect(html).not.toMatch(/(href|src)="\s*javascript/i);
    }
});

it.each([false, true])('keeps quotes and code (safe: %p)', (safe) => {
    const [html] = render(['> quote\n\n```cpp\n#include <iostream>\nif (a < b && c > d);\n```'], safe);
    expect(html).toContain('<blockquote>');
    expect(html).toContain('#include &lt;iostream&gt;\nif (a &lt; b &amp;&amp; c &gt; d);');
});

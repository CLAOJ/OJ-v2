// Kept out of markdown.ts: rehype-sanitize is ESM-only and Jest (which
// tests markdown.ts) does not transform node_modules.
import { defaultSchema, type Options as Schema } from 'rehype-sanitize';

/**
 * rehype-sanitize schema for statements/editorials rendered with rehype-raw.
 * The API stores markdown as written, so raw HTML is made safe here (runs after
 * rehype-raw, before rehype-katex). On top of GitHub's default it keeps
 * remark-math's classes, the DMOJ spoiler class, and classes on span/div.
 */
export const markdownSanitizeSchema: Schema = {
    ...defaultSchema,
    attributes: {
        ...defaultSchema.attributes,
        code: [['className', /^language-./, 'math-inline', 'math-display']],
        blockquote: [...(defaultSchema.attributes?.blockquote ?? []), ['className', 'spoiler']],
        span: ['className'],
        div: [...(defaultSchema.attributes?.div ?? []), 'className'],
    },
};

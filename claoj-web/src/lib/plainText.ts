/** The words of a Markdown text on one line, for a short preview. */
export function plainText(markdown: string): string {
    return markdown
        .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
        .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
        .replace(/<\/?[a-z][^>]*>/gi, ' ')
        .replace(/^\s*(?:#{1,6}|>|[-*+])\s+/gm, '')
        .replace(/(\*\*|__|~~|`+)/g, '')
        .replace(/(^|\s)\*(\S(?:[^*]*\S)?)\*/g, '$1$2')
        .replace(/\s+/g, ' ')
        .trim();
}

export interface EditorialPdf {
    /** Page to open in a new tab. */
    href: string;
    /** Page that may be shown in a frame. A Drive folder has none. */
    embed?: string;
}

/**
 * Editorials imported from v1 keep their PDF on Google Drive. The column also
 * holds share links and pasted embed code, so rebuild the URL from the id and
 * ignore anything else.
 */
export function editorialPdf(url?: string): EditorialPdf | null {
    const m = url?.match(/^https:\/\/drive\.google\.com\/(file\/d|drive\/folders)\/([\w-]+)/);
    if (!m) return null;
    const href = `https://drive.google.com/${m[1]}/${m[2]}`;
    return m[1] === 'file/d' ? { href: `${href}/view`, embed: `${href}/preview` } : { href };
}

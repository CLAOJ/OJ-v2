/** Whole numbers of up to three digits split by any white space; null when something else is there. */
export function readNumbers(text: string): number[] | null {
    const words = text.split(/\s+/).filter(Boolean);
    return words.every((w) => /^-?\d{1,3}$/.test(w)) ? words.map(Number) : null;
}

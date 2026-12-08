/** "4.2%" with one decimal; a share under 0.1% rounds up to the next 0.01%, so it never reads 0. */
export function formatRarity(pct: number): string {
    if (pct > 0 && pct < 0.1) return `${(Math.ceil(pct * 100) / 100).toFixed(2)}%`;
    return `${pct.toFixed(1)}%`;
}

/** Steam-style "rare" highlight threshold. */
export function isRare(pct: number): boolean {
    return pct < 5;
}

const ROMAN = ['', 'I', 'II', 'III', 'IV', 'V', 'VI', 'VII', 'VIII', 'IX', 'X'];

/** Level numerals for levelled achievements (up to 8 in the catalogue; ROMAN covers 10). */
export function toRoman(level: number): string {
    return ROMAN[level] ?? String(level);
}
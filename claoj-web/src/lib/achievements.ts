/** "4.2%" with one decimal; anything under 0.1% reads "<0.1%". */
export function formatRarity(pct: number): string {
    if (pct > 0 && pct < 0.1) return '<0.1%';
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
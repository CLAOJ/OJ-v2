// The server decides (CheckCode in claoj/service/problem); this only helps to get there.
export const MAX_CODE = 28;

export const validCode = (code: string) => /^[A-Za-z0-9_]+$/.test(code) && code.length <= MAX_CODE;

/**
 * A code for a problem of this name: "Đường đi" gives "duong_di". Cut after a whole
 * word where possible. The prefix alone, or '', when the name has no usable letter.
 */
export function suggestCode(name: string, prefix = ''): string {
    const words = name.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/đ/g, 'd').split(/[^a-z0-9]+/).filter(Boolean);
    let code = prefix;
    for (const word of words) {
        const next = code === prefix ? code + word : `${code}_${word}`;
        if (next.length > MAX_CODE) return code === prefix ? next.slice(0, MAX_CODE) : code;
        code = next;
    }
    return code;
}

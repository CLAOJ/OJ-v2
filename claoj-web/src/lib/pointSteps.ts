import { readNumbers } from './readNumbers';

export interface Point { x: number; y: number }

export interface HullStep {
    text: string;
    list: string;
    /** The hull so far, as indexes of points. */
    path: number[];
    /** The two last points and the new one, being turned at. */
    turn: number[];
    closed: boolean;
}

/** A point's name: A for the first one. */
export const letter = (i: number) => String.fromCharCode(65 + i);

/** Twice the signed area of abc; positive when a, b, c turn left. */
export const cross = (a: Point, b: Point, c: Point) => (b.x - a.x) * (c.y - a.y) - (b.y - a.y) * (c.x - a.x);

/** Whole coordinates from 0 to 12. */
function pairs(numbers: number[]): Point[] | null {
    if (numbers.length % 2 || numbers.some((v) => v < 0 || v > 12)) return null;
    return Array.from({ length: numbers.length / 2 }, (_, i) => ({ x: numbers[2 * i], y: numbers[2 * i + 1] }));
}

/** `n`, then n lines `x y`, with n from 3 to 10; null for anything else. */
export function parsePoints(text: string): Point[] | null {
    const [n, ...rest] = readNumbers(text) ?? [];
    return n >= 3 && n <= 10 && rest.length === 2 * n ? pairs(rest) : null;
}

/** Three lines `x y` for A, B and C. */
export function parseTurn(text: string): Point[] | null {
    const numbers = readNumbers(text);
    return numbers?.length === 6 ? pairs(numbers) : null;
}

// shortcut: all texts are in Vietnamese only, like the lessons; translate them when lessons are.
export function turnText([a, b, c]: Point[]): string {
    const t = cross(a, b, c);
    const sum = `T = (${b.x} - ${a.x}) × (${c.y} - ${a.y}) - (${b.y} - ${a.y}) × (${c.x} - ${a.x}) = ${t}`;
    return t === 0 ? `${sum}: ba điểm thẳng hàng.` : `${sum} ${t > 0 ? '> 0: đến B thì rẽ trái.' : '< 0: đến B thì rẽ phải.'}`;
}

/** Andrew's algorithm, step by step as in the lesson's code. */
export function hullSteps(points: Point[]): HullStep[] {
    const steps: HullStep[] = [];
    const order = points.map((_, i) => i).sort((i, j) => points[i].x - points[j].x || points[i].y - points[j].y);
    const names = (all: number[]) => all.map(letter).join(', ');
    const path: number[] = [];
    let first = 0;
    const step = (text: string, turn: number[] = [], closed = false) => {
        steps.push({ text, list: `Thứ tự xét: ${names(order)} · Stack: ${names(path.slice(first)) || 'rỗng'}`, path: [...path], turn, closed });
    };

    step('Sắp xếp các điểm theo x, bằng nhau thì theo y.');
    for (const half of ['dưới', 'trên']) {
        first = path.length;
        for (const d of order) {
            let kept = '';
            while (path.length >= first + 2) {
                const [a, b] = path.slice(-2);
                const t = cross(points[a], points[b], points[d]);
                const turn = `${letter(a)} → ${letter(b)} → ${letter(d)}: T = ${t}`;
                if (t > 0) {
                    kept = `${turn} > 0, rẽ trái. `;
                    break;
                }
                step(`${turn}${t < 0 ? ' < 0, rẽ phải' : ', thẳng hàng'}. Bỏ ${letter(b)}.`, [a, b, d]);
                path.pop();
            }
            path.push(d);
            step(`${kept}Thêm ${letter(d)} vào nửa ${half}.`, kept ? path.slice(-3) : [d]);
        }
        const last = path.pop()!;
        order.reverse();
        if (half === 'dưới') step(`Xong nửa dưới. Bỏ ${letter(last)} ra vì lượt sau bắt đầu từ ${letter(last)}, đi từ phải sang trái.`);
    }
    first = 0;
    const around = path.reduce((sum, p, i) => {
        const q = path[(i + 1) % path.length];
        return sum + Math.hypot(points[p].x - points[q].x, points[p].y - points[q].y);
    }, 0);
    step(`Xong: bao lồi là ${path.map(letter).join(' → ')}, chu vi ${around.toFixed(2)}.`, [], true);
    return steps;
}

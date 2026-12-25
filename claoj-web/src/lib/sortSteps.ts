export const SORTS = ['bubble', 'selection', 'insertion', 'merge', 'quick'] as const;
export type Sort = (typeof SORTS)[number];

export type CellState = 'idle' | 'compare' | 'mark' | 'done';

export interface SortStep {
    text: string;
    /** One per input value, in input order, so equal values keep their own bar. */
    cells: { place: number; out: boolean; state: CellState }[];
    /** First and last place being worked on; the rest is dimmed. */
    range: [number, number];
}

/** 2 to 10 whole numbers from 1 to 99, apart by spaces or commas; null for anything else. */
export function parseValues(text: string): number[] | null {
    const parts = text.split(/[\s,]+/).filter(Boolean);
    if (parts.length < 2 || parts.length > 10 || !parts.every((p) => /^[1-9]\d?$/.test(p))) return null;
    return parts.map(Number);
}

/** Reads the inside of a ```visual block, such as `sort bubble 5 2 4 1`. */
export function parseSortVisual(spec: string): { sort: Sort; values: number[] } | null {
    const [, name, rest] = /^sort (\w+) (.*)$/.exec(spec.trim()) ?? [];
    const sort = SORTS.find((s) => s === name);
    const values = parseValues(rest ?? '');
    return sort && values ? { sort, values } : null;
}

/** Every step of a sort, written the way the lesson's own code does it. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function sortSteps(sort: Sort, values: number[]): SortStep[] {
    const n = values.length;
    /** order[place] is the index in `values` of the bar standing there. */
    const order = values.map((_, i) => i);
    const done = new Set<number>();
    const steps: SortStep[] = [];
    let range: [number, number] = [0, n - 1];

    const at = (place: number) => values[order[place]];
    const swap = (i: number, j: number) => { [order[i], order[j]] = [order[j], order[i]]; };
    /** `states` and `out` go by bar; `out` holds the places of bars lifted out of the row. */
    const step = (text: string, states: Record<number, CellState> = {}, out: Record<number, number> = {}) => {
        steps.push({
            text,
            range,
            cells: values.map((_, bar) => ({
                place: out[bar] ?? order.indexOf(bar),
                out: bar in out,
                state: states[bar] ?? (done.has(bar) ? 'done' : 'idle'),
            })),
        });
    };

    const bubble = () => {
        for (let end = n - 1; end > 0; end--) {
            let swapped = false;
            for (let i = 0; i < end; i++) {
                const pair = { [order[i]]: 'compare', [order[i + 1]]: 'compare' } as const;
                if (at(i) > at(i + 1)) {
                    step(`${at(i)} lớn hơn ${at(i + 1)}: sai thứ tự, cần đổi chỗ.`, pair);
                    swap(i, i + 1);
                    swapped = true;
                    step('Đã đổi chỗ.', pair);
                } else {
                    step(`${at(i)} không lớn hơn ${at(i + 1)}: giữ nguyên.`, pair);
                }
            }
            if (!swapped) {
                step('Cả lượt không đổi chỗ lần nào: dãy đã đúng thứ tự.');
                return;
            }
            done.add(order[end]);
            step(`Hết lượt: ${at(end)} đã về đúng chỗ.`);
        }
    };

    const selection = () => {
        for (let i = 0; i < n - 1; i++) {
            let min = i;
            for (let j = i + 1; j < n; j++) {
                const smaller = at(j) < at(min);
                step(
                    `Nhỏ nhất đang là ${at(min)}. So với ${at(j)}: ${smaller ? `${at(j)} nhỏ hơn, chọn ${at(j)}.` : 'không đổi.'}`,
                    { [order[min]]: 'mark', [order[j]]: 'compare' },
                );
                if (smaller) min = j;
            }
            swap(i, min);
            done.add(order[i]);
            step(`Đưa ${at(i)} về vị trí ${i + 1}.`);
        }
    };

    const insertion = () => {
        done.add(order[0]);
        for (let i = 1; i < n; i++) {
            const bar = order[i];
            const x = values[bar];
            let j = i - 1;
            step(`Lấy ${x} ra để chèn vào phần bên trái.`, { [bar]: 'compare' }, { [bar]: i });
            while (j >= 0 && at(j) > x) {
                swap(j, j + 1); // the bar in hand keeps the empty place
                step(`${at(j + 1)} lớn hơn ${x}: dời ${at(j + 1)} sang phải.`, { [bar]: 'compare' }, { [bar]: j });
                j--;
            }
            done.add(bar);
            step(`Đặt ${x} vào chỗ trống.`, { [bar]: 'compare' });
        }
    };

    const merge = () => {
        for (let size = 1; size < n; size *= 2) {
            for (let start = 0; start + size < n; start += 2 * size) {
                const mid = start + size;
                const end = Math.min(mid + size, n);
                range = [start, end - 1];
                let i = start;
                let j = mid;
                const merged: number[] = [];
                const out: Record<number, number> = {};
                while (i < mid || j < end) {
                    const left = j === end || (i < mid && at(i) <= at(j));
                    const states: Record<number, CellState> = {};
                    if (i < mid) states[order[i]] = 'compare';
                    if (j < end) states[order[j]] = 'compare';
                    const taken = left ? order[i] : order[j];
                    step(
                        i < mid && j < end
                            ? `So hai số đứng đầu ${at(i)} và ${at(j)}: lấy ${values[taken]}.`
                            : `Một đoạn đã hết, lấy nốt ${values[taken]}.`,
                        states,
                        { ...out },
                    );
                    out[taken] = start + merged.length;
                    merged.push(taken);
                    if (left) i++;
                    else j++;
                }
                step('Đã trộn xong hai đoạn.', {}, out);
                merged.forEach((bar, k) => { order[start + k] = bar; });
                step(
                    `Đoạn ${merged.map((bar) => values[bar]).join(' ')} đã đúng thứ tự.`,
                    Object.fromEntries(merged.map((bar) => [bar, 'done'])),
                );
            }
        }
    };

    const quick = (left: number, right: number) => {
        if (left > right) return;
        range = [left, right];
        if (left === right) {
            done.add(order[left]);
            step(`Đoạn chỉ còn ${at(left)}: đã đúng chỗ.`);
            return;
        }
        // The lesson picks at random; the middle keeps the steps the same every time.
        const pivot = order[(left + right) >> 1];
        const p = values[pivot];
        step(`Xét đoạn từ vị trí ${left + 1} đến ${right + 1}, chọn mốc là ${p}.`, { [pivot]: 'mark' });
        let i = left;
        let j = right;
        while (i <= j) {
            while (at(i) < p) i++;
            while (at(j) > p) j--;
            if (i > j) break;
            if (i < j) {
                const states: Record<number, CellState> = { [order[i]]: 'compare', [order[j]]: 'compare', [pivot]: 'mark' };
                step(`${at(i)} không nhỏ hơn mốc, ${at(j)} không lớn hơn mốc: đổi chỗ.`, states);
                swap(i, j);
                step('Đã đổi chỗ.', states);
            }
            i++;
            j--;
        }
        for (let k = j + 1; k < i; k++) done.add(order[k]);
        const places = (from: number, to: number) => (from === to ? `vị trí ${from + 1}` : `vị trí ${from + 1} đến ${to + 1}`);
        const sides: string[] = [];
        if (left <= j) sides.push(`${places(left, j)} không lớn hơn ${p}`);
        if (i <= right) sides.push(`${places(i, right)} không nhỏ hơn ${p}`);
        step(`Chia xong: ${sides.join(', ')}.`);
        quick(left, j);
        quick(i, right);
    };

    step('Dãy ban đầu.');
    ({ bubble, selection, insertion, merge, quick: () => quick(0, n - 1) })[sort]();
    range = [0, n - 1];
    order.forEach((bar) => done.add(bar));
    step('Xong: cả dãy đã đúng thứ tự.');
    return steps;
}

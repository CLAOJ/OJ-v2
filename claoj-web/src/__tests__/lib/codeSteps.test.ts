import { CODE_ALGOS, codeSteps, CPP_ONLY, parseCode, type CodeAlgo, type CodeLang } from '@/lib/codeSteps';

const last = (algo: CodeAlgo, lang: CodeLang, input: number[]) => codeSteps(algo, lang, input).steps.at(-1)!;
const values = (step: ReturnType<typeof last>) => Object.fromEntries(step.boxes.map((b) => [b.name, b.value]));

it('reads the numbers each program starts with', () => {
    expect(parseCode('sum', ' 6\n')).toEqual([6]);
    expect(parseCode('stars', '2 3')).toEqual([2, 3]);
    expect(parseCode('bonus', '0 1000')).toEqual([0, 1000]);
    for (const text of ['', '0', '9', '1 2', '-1', '1.5', 'a']) expect(parseCode('sum', text)).toBeNull();
    for (const text of ['2', '4 1', '1 5', '1 0']) expect(parseCode('stars', text)).toBeNull();
    expect(parseCode('bonus', '1001 1')).toBeNull();
    expect(parseCode('best', '7 -2')).toEqual([7, -2]);
    expect(parseCode('swapval', '-999 999')).toEqual([-999, 999]);
    for (const text of ['', '5', '1 2 3 4 5 6 7 8', '1 1000', '1 -100']) expect(parseCode('best', text)).toBeNull();
    for (const text of ['', '-1', '1 2 3 4 5 6 7 8']) expect(parseCode('typo', text)).toBeNull();
});

it('prints what the lessons say', () => {
    for (const lang of ['cpp', 'python'] as const) {
        expect(last('sum', lang, [6]).out).toBe('12\n');
        expect(last('stars', lang, [2, 3]).out).toBe('***\n***\n');
        expect(last('best', lang, [7, 2, 9, 4, 9]).out).toBe('9 3\n');
        expect(last('best', lang, [-5, -9]).out).toBe('-5 1\n');
        expect(last('typo', lang, [5, 8, 0, 3, 7, 0]).out).toBe('2\n');
        expect(last('typo', lang, [0]).out).toBe('0\n');
    }
    expect(last('deref', 'cpp', [5, 8]).out).toBe('5\n8\n');
    expect(last('bonus', 'cpp', [12, 7]).out).toBe('12 17\n');
    expect(last('bonus', 'cpp', [7, 7]).out).toBe('17 7\n');
    expect(last('swapval', 'cpp', [3, 7]).out).toBe('3 7\n');
    expect(last('swapptr', 'cpp', [3, 7]).out).toBe('7 3\n');
    expect(last('walk', 'cpp', [7, 2, 9, 4, 8]).out).toBe('7 2 9 4 8 ');
    expect(last('alloc', 'cpp', [4]).out).toBe('30\n');
});

it('drops the counter after the loop in C++ and keeps it in Python', () => {
    expect(values(last('sum', 'cpp', [6]))).toEqual({ n: '6', tong: '12', i: null });
    expect(values(last('sum', 'python', [6]))).toEqual({ n: '6', tong: '12', i: '6' });
});

it('moves the pointer only when An has fewer marbles', () => {
    expect(values(last('bonus', 'cpp', [12, 7]))).toEqual({ p: '1004', a: '12', b: '17' });
    expect(values(last('bonus', 'cpp', [7, 7]))).toEqual({ p: '1000', a: '17', b: '7' });
});

it('keeps the typed numbers of the lesson', () => {
    const texts = codeSteps('typo', 'cpp', [5, 8, 0, 3, 7, 0]).steps.map((s) => s.array!.cells.flatMap((c) => c?.text ?? []).join(' '));
    expect(texts.filter((x, i) => x !== texts[i - 1])).toEqual(['', '5', '5 8', '5', '5 3', '5 3 7', '5 3']);
});

it('ends the walk just past the array, and the pointer outlives the cells it gave back', () => {
    const walked = last('walk', 'cpp', [7, 2, 9]);
    expect(values(walked)).toEqual({ p: '1012' });
    expect(walked.array!.pointers).toEqual([{ name: 'p', at: 3 }]);
    const [freed, end] = codeSteps('alloc', 'cpp', [2]).steps.slice(-2);
    expect(freed.array).toMatchObject({ cells: [{ state: 'skip' }, { state: 'skip' }], pointers: [{ name: 'p', at: 0 }] });
    expect(values(freed).p).toBe('5000');
    expect(end.array!.pointers).toEqual([]);
});

it('leaves a and b alone when it swaps copies', () => {
    for (const step of codeSteps('swapval', 'cpp', [3, 7]).steps.slice(1)) expect(values(step)).toMatchObject({ a: '3', b: '7' });
    expect(values(last('swapptr', 'cpp', [3, 7]))).toEqual({ x: null, y: null, tam: null, a: '7', b: '3' });
});

it('prime and power agree with the slow way', () => {
    for (const lang of ['cpp', 'python'] as const) {
        for (let x = 0; x <= 120; x++) {
            const prime = Array.from({ length: x }, (_, i) => i + 1).filter((d) => x % d === 0).length === 2;
            expect(last('prime', lang, [x]).out).toBe(prime ? 'giữ lại\n' : 'bỏ ra\n');
        }
        for (const [a, b] of [[3, 13], [9999, 255], [2, 10], [5, 0], [1000, 1], [7, 128]]) {
            let slow = 1;
            for (let i = 0; i < b; i++) slow = (slow * a) % 1000;
            expect(last('power', lang, [a, b]).out).toBe(`${slow}\n`);
        }
    }
});

it('makes the variable of a function anew at every call and keeps the one outside', () => {
    for (const lang of ['cpp', 'python'] as const) {
        const { source, steps } = codeSteps('scope', lang, [3]);
        expect(steps.at(-1)!.out).toBe('1 1\n1 2\n1 3\n');
        expect(values(steps.at(-1)!)).toEqual({ rieng: null, chung: '3' });
        const calls = steps.filter((s) => /^(demLuot|dem_luot)\(/.test(s.part)).map((s) => s.line);
        const first = source.split('\n').findIndex((l) => /^\s*(demLuot|dem_luot)\(/.test(l));
        expect(calls).toEqual([0, 0, 1, 1, 2, 2].map((i) => first + i));
    }
});

it('keeps kq times a to the power b while it halves b', () => {
    const power = (a: number, b: number): number => (b ? (a * power(a, b - 1)) % 1000 : 1);
    for (const step of codeSteps('power', 'cpp', [3, 13]).steps.filter((s) => s.part === 'b > 0')) {
        const { a, b, kq } = values(step);
        expect((Number(kq) * power(Number(a), Number(b))) % 1000).toBe(power(3, 13));
    }
});

it('names a part that stands in one line of the program', () => {
    for (const algo of CODE_ALGOS) {
        for (const lang of CPP_ONLY.includes(algo) ? ['cpp' as const] : ['cpp' as const, 'python' as const]) {
            const { source, steps } = codeSteps(algo, lang, [2, 3, 0]);
            const lines = source.split('\n');
            expect(steps[0]).toMatchObject({ line: -1, out: '' });
            // A function may end with the same line in two places, or be called on several lines.
            for (const { line, part } of steps.slice(1)) expect(lines.flatMap((l, i) => (l.includes(part) && !(/^return|^dem_?[lL]uot/.test(part) && i !== line) ? i : []))).toEqual([line]);
        }
    }
});

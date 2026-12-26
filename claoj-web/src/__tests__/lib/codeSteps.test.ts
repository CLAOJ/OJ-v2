import { CODE_ALGOS, codeSteps, parseCode, type CodeAlgo, type CodeLang } from '@/lib/codeSteps';

const last = (algo: CodeAlgo, lang: CodeLang, input: number[]) => codeSteps(algo, lang, input).steps.at(-1)!;
const values = (step: ReturnType<typeof last>) => Object.fromEntries(step.boxes.map((b) => [b.name, b.value]));

it('reads the numbers each program starts with', () => {
    expect(parseCode('sum', ' 6\n')).toEqual([6]);
    expect(parseCode('stars', '2 3')).toEqual([2, 3]);
    expect(parseCode('bonus', '0 1000')).toEqual([0, 1000]);
    for (const text of ['', '0', '9', '1 2', '-1', '1.5', 'a']) expect(parseCode('sum', text)).toBeNull();
    for (const text of ['2', '4 1', '1 5', '1 0']) expect(parseCode('stars', text)).toBeNull();
    expect(parseCode('bonus', '1001 1')).toBeNull();
});

it('prints what the lessons say', () => {
    for (const lang of ['cpp', 'python'] as const) {
        expect(last('sum', lang, [6]).out).toBe('12\n');
        expect(last('stars', lang, [2, 3]).out).toBe('***\n***\n');
    }
    expect(last('deref', 'cpp', [5, 8]).out).toBe('5\n8\n');
    expect(last('bonus', 'cpp', [12, 7]).out).toBe('12 17\n');
    expect(last('bonus', 'cpp', [7, 7]).out).toBe('17 7\n');
});

it('drops the counter after the loop in C++ and keeps it in Python', () => {
    expect(values(last('sum', 'cpp', [6]))).toEqual({ n: '6', tong: '12', i: null });
    expect(values(last('sum', 'python', [6]))).toEqual({ n: '6', tong: '12', i: '6' });
});

it('moves the pointer only when An has fewer marbles', () => {
    expect(values(last('bonus', 'cpp', [12, 7]))).toEqual({ p: '1004', a: '12', b: '17' });
    expect(values(last('bonus', 'cpp', [7, 7]))).toEqual({ p: '1000', a: '17', b: '7' });
});

it('names a part that stands in one line of the program', () => {
    for (const algo of CODE_ALGOS) {
        for (const lang of ['cpp', 'python'] as const) {
            const { source, steps } = codeSteps(algo, lang, [2, 3]);
            const lines = source.split('\n');
            expect(steps[0]).toMatchObject({ line: -1, out: '' });
            for (const { line, part } of steps.slice(1)) expect(lines.flatMap((l, i) => (l.includes(part) ? i : []))).toEqual([line]);
        }
    }
});

import type { ArrayState } from './arraySteps';

export const CODE_ALGOS = ['sum', 'stars', 'deref', 'bonus'] as const;
export type CodeAlgo = (typeof CODE_ALGOS)[number];
export type CodeLang = 'cpp' | 'python';

/** A variable and its place in memory. */
export interface CodeBox {
    name: string;
    /** `?` when it has no value yet, null when it does not exist. */
    value: string | null;
    /** Shown only in the lessons about pointers. */
    address?: number;
    /** Its value is an address. */
    pointer?: boolean;
    state: ArrayState;
}

export interface CodeStep {
    text: string;
    /** The line that runs, from 0, or -1 before the first one. */
    line: number;
    /** The part of that line that runs. */
    part: string;
    boxes: CodeBox[];
    /** Everything printed so far. */
    out: string;
}

/** How many numbers a program reads, and the least and greatest of each. */
const INPUT: Record<CodeAlgo, [number, number][]> = {
    sum: [[1, 8]],
    stars: [[1, 3], [1, 4]],
    deref: [[0, 999], [0, 999]],
    bonus: [[0, 1000], [0, 1000]],
};

/** Programs that only make sense in C++. */
export const CPP_ONLY: readonly CodeAlgo[] = ['deref', 'bonus'];

export function parseCode(algo: CodeAlgo, text: string): number[] | null {
    const words = text.trim().split(/\s+/);
    const ranges = INPUT[algo];
    if (words.length !== ranges.length || !words.every((w) => /^\d{1,4}$/.test(w))) return null;
    const values = words.map(Number);
    return values.every((v, i) => v >= ranges[i][0] && v <= ranges[i][1]) ? values : null;
}

/** The program as the lesson writes it, without the lines around `main`. */
export function codeSource(algo: CodeAlgo, lang: CodeLang, [a, b]: number[]): string {
    if (algo === 'sum') {
        return lang === 'cpp' ? `int n;
cin >> n;
long long tong = 0;
for (int i = 1; i <= n; i++) {
    if (i % 2 == 0) {
        tong += i;
    }
}
cout << tong << "\\n";` : `n = int(input())
tong = 0
for i in range(1, n + 1):
    if i % 2 == 0:
        tong += i
print(tong)`;
    }
    if (algo === 'stars') {
        return lang === 'cpp' ? `int n, m;
cin >> n >> m;
for (int i = 1; i <= n; i++) {
    for (int j = 1; j <= m; j++) {
        cout << "*";
    }
    cout << "\\n";
}` : `n, m = map(int, input().split())
for i in range(1, n + 1):
    for j in range(1, m + 1):
        print("*", end="")
    print()`;
    }
    if (algo === 'deref') {
        return `int x = ${a};
int* p = &x;
cout << *p << "\\n";
*p = ${b};
cout << x << "\\n";`;
    }
    return `int a, b;
cin >> a >> b;
int* p = &a;
if (b < a) {
    p = &b;
}
*p += 10;
cout << a << " " << b << "\\n";`;
}

/** Runs a program and keeps the variables and the screen after every line. */
class Run {
    readonly steps: CodeStep[] = [];
    private readonly lines: string[];
    private out = '';

    constructor(source: string, private readonly boxes: Omit<CodeBox, 'state'>[]) {
        this.lines = source.split('\n');
        this.push('Chương trình chưa chạy. Ô nét đứt là biến chưa được tạo.', -1, '', {}, []);
    }

    private push(text: string, line: number, part: string, set: Record<string, unknown>, read: string[]) {
        const boxes = this.boxes.map((box): CodeBox => ({
            ...box,
            state: box.value === null ? 'skip' : box.name in set ? 'mark' : read.includes(box.name) ? 'done' : 'idle',
        }));
        this.steps.push({ text, line, part, boxes, out: this.out });
    }

    /** `part` names the line, so it stands in one line only. Set a variable to null to take it away. */
    at(part: string, text: string, { set = {}, read = [], print = '' }: { set?: Record<string, number | '?' | null>; read?: string[]; print?: string } = {}) {
        for (const box of this.boxes) if (box.name in set) box.value = set[box.name] === null ? null : String(set[box.name]);
        this.out += print;
        this.push(text, this.lines.findIndex((l) => l.includes(part)), part, set, read);
    }
}

/**
 * A `for` that counts from 1 to `to`. C++ runs the three parts of its header at
 * different times and drops the counter at the end; Python has one line and keeps it.
 */
function count(run: Run, lang: CodeLang, i: string, n: string, to: number, start: string, body: (value: number) => void) {
    const range = `for ${i} in range(1, ${n} + 1):`;
    if (lang === 'cpp') run.at(`int ${i} = 1`, start, { set: { [i]: 1 } });
    for (let v = 1; v <= to; v++) {
        if (lang === 'cpp') run.at(`${i} <= ${n}`, `${v} <= ${to} là đúng, nên vào vòng lặp.`, { read: [i, n] });
        else run.at(range, v === 1 ? `${i} nhận số đầu tiên của range: 1.` : `Quay lại đầu vòng lặp: ${i} nhận số tiếp theo là ${v}.`, { set: { [i]: v } });
        body(v);
        if (lang === 'cpp') run.at(`${i}++`, `Hết một lượt: ${i} tăng thêm 1, thành ${v + 1}.`, { set: { [i]: v + 1 } });
    }
    if (lang === 'cpp') run.at(`${i} <= ${n}`, `${to + 1} <= ${to} là sai, nên thoát vòng lặp.`, { read: [i, n] });
    else run.at(range, `Đã dùng hết các số từ 1 đến ${to}, nên thoát vòng lặp.`, { read: [i] });
}

const PROGRAMS: Record<CodeAlgo, (lang: CodeLang, input: number[], source: string) => Run> = {
    sum: (lang, [n], source) => {
        const run = new Run(source, ['n', 'tong', 'i'].map((name) => ({ name, value: null })));
        const cpp = lang === 'cpp';
        const end = cpp ? ';' : '';
        if (cpp) run.at('int n;', 'Tạo biến n. Dấu ? nghĩa là n chưa có giá trị xác định.', { set: { n: '?' } });
        run.at(cpp ? 'cin >> n;' : 'n = int(input())', `Đọc ${n} từ dữ liệu vào, cất vào n.`, { set: { n } });
        let tong = 0;
        run.at(cpp ? 'long long tong = 0;' : 'tong = 0', 'Tạo biến tong, ban đầu bằng 0.', { set: { tong } });
        count(run, lang, 'i', 'n', n, 'Bắt đầu vòng lặp: tạo i = 1. Phần này chỉ chạy một lần.', (i) => {
            const even = i % 2 === 0;
            run.at(cpp ? 'if (i % 2 == 0)' : 'if i % 2 == 0:', `${i} chia 2 dư ${i % 2}: ${even ? 'số chẵn, nên chạy lệnh bên trong if.' : 'số lẻ, nên bỏ qua lệnh bên trong if.'}`, { read: ['i'] });
            if (!even) return;
            tong += i;
            run.at(`tong += i${end}`, `Cộng ${i} vào tong: ${tong - i} + ${i} = ${tong}.`, { set: { tong }, read: ['i'] });
        });
        run.at(cpp ? 'cout << tong << "\\n";' : 'print(tong)', `In tong ra màn hình: ${tong}.${cpp ? ' Hết vòng lặp nên không còn i.' : ''}`, { set: cpp ? { i: null } : {}, read: ['tong'], print: `${tong}\n` });
        return run;
    },
    stars: (lang, [n, m], source) => {
        const run = new Run(source, ['n', 'm', 'i', 'j'].map((name) => ({ name, value: null })));
        const cpp = lang === 'cpp';
        if (cpp) run.at('int n, m;', 'Tạo hai biến n và m. Dấu ? nghĩa là chưa có giá trị xác định.', { set: { n: '?', m: '?' } });
        run.at(cpp ? 'cin >> n >> m;' : 'n, m = map(int, input().split())', `Đọc n = ${n} và m = ${m} từ dữ liệu vào.`, { set: { n, m } });
        count(run, lang, 'i', 'n', n, 'Bắt đầu vòng ngoài: tạo i = 1. Phần này chỉ chạy một lần.', (i) => {
            count(run, lang, 'j', 'm', m, `Hàng ${i}: vòng trong chạy từ đầu, tạo j = 1.`, (j) => run.at(cpp ? 'cout << "*";' : 'print("*", end="")', `In dấu * thứ ${j} của hàng ${i}.`, { print: '*' }));
            run.at(cpp ? 'cout << "\\n";' : 'print()', `Hàng ${i} đã đủ ${m} dấu *, nên xuống dòng.`, { set: cpp ? { j: null } : {}, print: '\n' });
        });
        return run;
    },
    deref: (_, [x, y], source) => {
        const run = new Run(source, [{ name: 'p', value: null, address: 2000, pointer: true }, { name: 'x', value: null, address: 1000 }]);
        run.at(`int x = ${x};`, `Tạo ô x ở địa chỉ 1000, cất số ${x} vào trong.`, { set: { x } });
        run.at('int* p = &x;', '&x là địa chỉ của x. Tạo ô p và cất số 1000 vào, nên p trỏ đến x.', { set: { p: 1000 } });
        run.at('cout << *p << "\\n";', `p ghi 1000. Đến ô ở địa chỉ 1000, đọc được ${x} và in ra.`, { read: ['p', 'x'], print: `${x}\n` });
        run.at(`*p = ${y};`, `p ghi 1000. Đến ô ở địa chỉ 1000, cất số ${y} vào. Ô đó chính là x.`, { set: { x: y }, read: ['p'] });
        run.at('cout << x << "\\n";', `In x ra màn hình: ${y}. Không có dòng nào gán cho x, mà x đã đổi.`, { read: ['x'], print: `${y}\n` });
        return run;
    },
    bonus: (_, [a, b], source) => {
        const run = new Run(source, [{ name: 'p', value: null, address: 2000, pointer: true }, { name: 'a', value: null, address: 1000 }, { name: 'b', value: null, address: 1004 }]);
        run.at('int a, b;', 'Tạo hai ô a và b. Dấu ? nghĩa là chưa có giá trị xác định.', { set: { a: '?', b: '?' } });
        run.at('cin >> a >> b;', `Đọc a = ${a} và b = ${b} từ dữ liệu vào.`, { set: { a, b } });
        run.at('int* p = &a;', 'Tạo ô p, cất địa chỉ của a là 1000. Tạm chọn Tèo.', { set: { p: 1000 } });
        const less = b < a;
        run.at('if (b < a)', `${b} < ${a} là ${less ? 'đúng, nên chạy lệnh bên trong if.' : 'sai, nên bỏ qua lệnh bên trong if.'}`, { read: ['a', 'b'] });
        if (less) run.at('p = &b;', 'p nhận địa chỉ của b là 1004, nên giờ p trỏ đến b.', { set: { p: 1004 } });
        const [name, sum] = less ? ['b', b + 10] : ['a', a + 10];
        run.at('*p += 10;', `p ghi ${less ? 1004 : 1000}, tức là ô ${name}. Cộng 10 vào ô đó: ${sum - 10} + 10 = ${sum}.`, { set: { [name]: sum }, read: ['p'] });
        const last = less ? [a, sum] : [sum, b];
        run.at('cout << a << " " << b << "\\n";', `In a và b ra màn hình: ${last.join(' ')}.`, { read: ['a', 'b'], print: `${last.join(' ')}\n` });
        return run;
    },
};

export function codeSteps(algo: CodeAlgo, lang: CodeLang, input: number[]): { source: string; steps: CodeStep[] } {
    const source = codeSource(algo, lang, input);
    return { source, steps: PROGRAMS[algo](lang, input, source).steps };
}

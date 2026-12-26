import type { ArrayCell, ArrayState } from './arraySteps';

export const CODE_ALGOS = ['sum', 'stars', 'best', 'typo', 'deref', 'bonus', 'swapval', 'swapptr', 'walk', 'alloc', 'prime', 'power', 'scope'] as const;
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
    /** The function it belongs to, when a program calls one. */
    frame?: string;
    state: ArrayState;
}

export interface CodeStep {
    text: string;
    /** The line that runs, from 0, or -1 before the first one. */
    line: number;
    /** The part of that line that runs. */
    part: string;
    boxes: CodeBox[];
    array?: {
        name: string;
        /** Null where the array has no place. */
        cells: (ArrayCell | null)[];
        /** The address of the first cell; without it the indexes are shown. */
        first?: number;
        /** The variables that say which cell they are on. */
        pointers: { name: string; at: number }[];
    };
    /** Everything printed so far. */
    out: string;
}

/** The least and greatest of each number a program reads. */
const INPUT: Partial<Record<CodeAlgo, [number, number][]>> = {
    sum: [[1, 8]],
    stars: [[1, 3], [1, 4]],
    deref: [[0, 999], [0, 999]],
    bonus: [[0, 1000], [0, 1000]],
    swapval: [[-999, 999], [-999, 999]],
    swapptr: [[-999, 999], [-999, 999]],
    alloc: [[1, 5]],
    prime: [[0, 120]],
    power: [[1, 9999], [0, 255]],
    scope: [[1, 4]],
};
/** The same for programs that read a list: how short and long it can be, and its numbers. */
const LIST: Partial<Record<CodeAlgo, { count: [number, number]; range: [number, number] }>> = {
    best: { count: [2, 7], range: [-99, 999] },
    typo: { count: [1, 7], range: [0, 999] },
    walk: { count: [1, 5], range: [0, 99] },
};

/** Programs that only make sense in C++. */
export const CPP_ONLY: readonly CodeAlgo[] = ['deref', 'bonus', 'swapval', 'swapptr', 'walk', 'alloc'];

export function parseCode(algo: CodeAlgo, text: string): number[] | null {
    const words = text.trim().split(/\s+/);
    const list = LIST[algo];
    const ranges = list ? words.map(() => list.range) : INPUT[algo]!;
    if (list && (words.length < list.count[0] || words.length > list.count[1])) return null;
    if (words.length !== ranges.length || !words.every((w) => /^-?\d{1,4}$/.test(w))) return null;
    const values = words.map(Number);
    return values.every((v, i) => v >= ranges[i][0] && v <= ranges[i][1]) ? values : null;
}

/** The program as the lesson writes it, without the lines around `main`. */
export function codeSource(algo: CodeAlgo, lang: CodeLang, input: number[]): string {
    const [a, b] = input;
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
    if (algo === 'best') {
        return lang === 'cpp' ? `// đã đọc n và dãy a
int viTri = 0;
for (int i = 1; i < n; i++) {
    if (a[i] > a[viTri]) {
        viTri = i;
    }
}
cout << a[viTri] << " ";
cout << viTri + 1 << "\\n";` : `# đã đọc n và dãy a
vi_tri = 0
for i in range(1, n):
    if a[i] > a[vi_tri]:
        vi_tri = i
print(a[vi_tri], vi_tri + 1)`;
    }
    if (algo === 'typo') {
        return lang === 'cpp' ? `// đã đọc n
vector<int> a;
for (int i = 0; i < n; i++) {
    int x; cin >> x;
    if (x != 0) {
        a.push_back(x);
    } else if (!a.empty()) {
        a.pop_back();
    }
}
cout << a.size() << "\\n";` : `# đã đọc n số vào day
a = []
for x in day:
    if x != 0:
        a.append(x)
    elif len(a) > 0:
        a.pop()
print(len(a))`;
    }
    if (algo === 'swapval') {
        return `void hoanDoi(int x, int y) {
    int tam = x;
    x = y;
    y = tam;
}

int main() {
    int a = ${a}, b = ${b};
    hoanDoi(a, b);
    cout << a << " " << b << "\\n";
}`;
    }
    if (algo === 'swapptr') {
        return `void hoanDoi(int* x, int* y) {
    int tam = *x;
    *x = *y;
    *y = tam;
}

int main() {
    int a = ${a}, b = ${b};
    hoanDoi(&a, &b);
    cout << a << " " << b << "\\n";
}`;
    }
    if (algo === 'walk') {
        const n = input.length;
        return `int a[${n}] = {${input.join(', ')}};
for (int* p = a; p != a + ${n}; p++) {
    cout << *p << " ";
}`;
    }
    if (algo === 'alloc') {
        return `int n;
cin >> n;
int* p = new int[n];
for (int i = 0; i < n; i++) {
    p[i] = i * 10;
}
cout << p[n - 1] << "\\n";
delete[] p;
p = nullptr;`;
    }
    if (algo === 'prime') {
        return lang === 'cpp' ? `bool laNguyenTo(int x) {
    if (x < 2) {
        return false;
    }
    for (int i = 2; i * i <= x; i++) {
        if (x % i == 0) {
            return false;
        }
    }
    return true;
}

int main() {
    int so;
    cin >> so;
    if (laNguyenTo(so)) {
        cout << "giữ lại\\n";
    } else {
        cout << "bỏ ra\\n";
    }
}` : `def la_nguyen_to(x):
    if x < 2:
        return False
    i = 2
    while i * i <= x:
        if x % i == 0:
            return False
        i += 1
    return True

so = int(input())
if la_nguyen_to(so):
    print("giữ lại")
else:
    print("bỏ ra")`;
    }
    if (algo === 'power') {
        return lang === 'cpp' ? `const long long M = 1000;
long long a, b;
cin >> a >> b;
long long kq = 1;
a %= M;
while (b > 0) {
    if (b % 2 == 1) kq = kq * a % M;
    a = a * a % M;
    b /= 2;
}
cout << kq << "\\n";` : `M = 1000
a, b = map(int, input().split())
kq = 1
a %= M
while b > 0:
    if b % 2 == 1:
        kq = kq * a % M
    a = a * a % M
    b //= 2
print(kq)`;
    }
    if (algo === 'scope') {
        return lang === 'cpp' ? `int chung = 0;

void demLuot() {
    int rieng = 0;
    rieng++;
    chung++;
    cout << rieng << " " << chung << "\\n";
}

int main() {
${'    demLuot();\n'.repeat(a)}}` : `chung = 0

def dem_luot():
    global chung
    rieng = 0
    rieng += 1
    chung += 1
    print(rieng, chung)

${Array(a).fill('dem_luot()').join('\n')}`;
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

/** An array beside the variables. */
interface ArraySetup {
    name: string;
    /** The most cells it ever has. */
    slots: number;
    cells: Cells;
    first?: number;
    /** The variables that hold an index of it. */
    indexes?: string[];
}
/** What each cell holds: `?` for no value yet, null for a place that is not (or no longer) the array's. */
type Cells = (number | '?' | null)[];

interface Change {
    /** New values; null takes the variable away. */
    set?: Record<string, number | '?' | 'nullptr' | null>;
    read?: string[];
    print?: string;
    cells?: Cells;
    /** The cells this step wrote and read. */
    wrote?: number[];
    seen?: number[];
    /** Which of the lines with this part runs, from 0, when the program repeats it. */
    nth?: number;
}

/** Runs a program and keeps the variables and the screen after every line. */
class Run {
    readonly steps: CodeStep[] = [];
    private readonly lines: string[];
    private out = '';

    constructor(source: string, private readonly boxes: Omit<CodeBox, 'state'>[], private readonly array?: ArraySetup) {
        this.lines = source.split('\n');
        this.push('Chương trình chưa chạy. Ô nét đứt là biến chưa được tạo.', -1, '', {});
    }

    private push(text: string, line: number, part: string, { set = {}, read = [], wrote = [], seen = [] }: Change) {
        const boxes = this.boxes.map((box): CodeBox => ({
            ...box,
            state: box.value === null ? 'skip' : box.name in set ? 'mark' : read.includes(box.name) ? 'done' : 'idle',
        }));
        this.steps.push({ text, line, part, boxes, out: this.out, array: this.array && this.look(this.array, wrote, seen) });
    }

    private look({ name: title, slots, cells, first, indexes = [] }: ArraySetup, wrote: number[], seen: number[]): CodeStep['array'] {
        return {
            name: title,
            first,
            cells: Array.from({ length: slots }, (_, i): ArrayCell | null => {
                const value = cells[i];
                if (value === undefined) return null;
                if (value === null) return { text: '', state: 'skip' };
                return { text: String(value), state: wrote.includes(i) ? 'mark' : seen.includes(i) ? 'done' : 'idle' };
            }),
            pointers: this.boxes.flatMap(({ name, value, pointer }) => {
                if (value === null || !(pointer || indexes.includes(name))) return [];
                const at = pointer ? (Number(value) - first!) / 4 : Number(value);
                return at >= 0 && at < slots ? [{ name, at }] : [];
            }),
        };
    }

    /** `part` names the line, so it stands in one line only, or `nth` says which. */
    at(part: string, text: string, change: Change = {}) {
        const { set = {}, print = '', cells, nth = 0 } = change;
        for (const box of this.boxes) if (box.name in set) box.value = set[box.name] === null ? null : String(set[box.name]);
        if (cells && this.array) this.array.cells = cells;
        this.out += print;
        this.push(text, this.lines.flatMap((l, i) => (l.includes(part) ? i : []))[nth], part, change);
    }
}

/**
 * A `for` that counts up by one. C++ runs the three parts of its header at
 * different times and drops the counter at the end; Python has one line and keeps it.
 */
interface Count { i: string; from: number; op: '<' | '<='; n: string; to: number; start: string; /** Variables made inside the loop. */ inner?: string[] }
function count(run: Run, lang: CodeLang, { i, from, op, n, to, start, inner = [] }: Count, body: (value: number) => void) {
    const cpp = lang === 'cpp';
    const last = op === '<' ? to - 1 : to;
    const range = `for ${i} in range(${from}, ${n}${op === '<' ? '' : ' + 1'}):`;
    if (cpp) run.at(`int ${i} = ${from}`, start, { set: { [i]: from } });
    for (let v = from; v <= last; v++) {
        if (cpp) run.at(`${i} ${op} ${n}`, `${v} ${op} ${to} là đúng, nên vào vòng lặp.`, { read: [i, n] });
        else run.at(range, v === from ? `${i} nhận số đầu tiên của range: ${v}.` : `Quay lại đầu vòng lặp: ${i} nhận số tiếp theo là ${v}.`, { set: { [i]: v } });
        body(v);
        if (cpp) run.at(`${i}++`, `Hết một lượt: ${i} tăng thêm 1, thành ${v + 1}.`, { set: { [i]: v + 1, ...Object.fromEntries(inner.map((name) => [name, null])) } });
    }
    if (cpp) run.at(`${i} ${op} ${n}`, `${last + 1} ${op} ${to} là sai, nên thoát vòng lặp.`, { read: [i, n] });
    else run.at(range, `Đã dùng hết các số từ ${from} đến ${last}, nên thoát vòng lặp.`, { read: [i] });
}

const fresh = (...names: string[]) => names.map((name) => ({ name, value: null }));

/** The two swaps: `x` and `y` get copies of the values, or the addresses. */
function swap(source: string, [a, b]: number[], byAddress: boolean): Run {
    const run = new Run(source, [
        ...fresh('x', 'y').map((box) => ({ ...box, frame: 'hoanDoi', pointer: byAddress })),
        { name: 'tam', value: null, frame: 'hoanDoi' },
        ...fresh('a', 'b').map((box, i) => ({ ...box, frame: 'main', address: byAddress ? 1000 + 4 * i : undefined })),
    ]);
    const call = byAddress ? 'hoanDoi(&a, &b);' : 'hoanDoi(a, b);';
    run.at(`int a = ${a}, b = ${b};`, `Chương trình bắt đầu từ main: tạo a = ${a} và b = ${b}.`, { set: { a, b } });
    if (byAddress) {
        run.at(call, 'Gọi hàm: tạo x và y, cất địa chỉ của a và của b vào.', { set: { x: 1000, y: 1004 } });
        run.at('int tam = *x;', `x ghi 1000. Đến ô 1000 đọc được ${a}, cất vào tam.`, { set: { tam: a }, read: ['x', 'a'] });
        run.at('*x = *y;', `Lấy số ${b} ở ô 1004, cất vào ô 1000. Ô đó chính là a.`, { set: { a: b }, read: ['x', 'y', 'b'] });
        run.at('*y = tam;', `y ghi 1004. Cất số ${a} vào ô 1004. Ô đó chính là b.`, { set: { b: a }, read: ['y', 'tam'] });
    } else {
        run.at(call, 'Gọi hàm: tạo x và y, chép giá trị của a và b vào.', { set: { x: a, y: b }, read: ['a', 'b'] });
        run.at('int tam = x;', `Tạo tam, cất giá trị của x là ${a}.`, { set: { tam: a }, read: ['x'] });
        run.at('x = y;', `x nhận giá trị của y là ${b}. Biến a trong main không đổi.`, { set: { x: b }, read: ['y'] });
        run.at('y = tam;', `y nhận giá trị của tam là ${a}. Biến b trong main không đổi.`, { set: { y: a }, read: ['tam'] });
    }
    run.at(call, 'Hàm chạy xong, trở về main. Các biến x, y, tam mất đi.', { set: { x: null, y: null, tam: null } });
    const last = byAddress ? `${b} ${a}` : `${a} ${b}`;
    run.at('cout << a << " " << b << "\\n";', `In a và b ra màn hình: ${last}. ${byAddress ? 'Hai số đã đổi chỗ.' : 'Hai biến gốc vẫn như cũ.'}`, { read: ['a', 'b'], print: `${last}\n` });
    return run;
}

const PROGRAMS: Record<CodeAlgo, (lang: CodeLang, input: number[], source: string) => Run> = {
    sum: (lang, [n], source) => {
        const run = new Run(source, fresh('n', 'tong', 'i'));
        const cpp = lang === 'cpp';
        const end = cpp ? ';' : '';
        if (cpp) run.at('int n;', 'Tạo biến n. Dấu ? nghĩa là n chưa có giá trị xác định.', { set: { n: '?' } });
        run.at(cpp ? 'cin >> n;' : 'n = int(input())', `Đọc ${n} từ dữ liệu vào, cất vào n.`, { set: { n } });
        let tong = 0;
        run.at(cpp ? 'long long tong = 0;' : 'tong = 0', 'Tạo biến tong, ban đầu bằng 0.', { set: { tong } });
        count(run, lang, { i: 'i', from: 1, op: '<=', n: 'n', to: n, start: 'Bắt đầu vòng lặp: tạo i = 1. Phần này chỉ chạy một lần.' }, (i) => {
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
        const run = new Run(source, fresh('n', 'm', 'i', 'j'));
        const cpp = lang === 'cpp';
        if (cpp) run.at('int n, m;', 'Tạo hai biến n và m. Dấu ? nghĩa là chưa có giá trị xác định.', { set: { n: '?', m: '?' } });
        run.at(cpp ? 'cin >> n >> m;' : 'n, m = map(int, input().split())', `Đọc n = ${n} và m = ${m} từ dữ liệu vào.`, { set: { n, m } });
        count(run, lang, { i: 'i', from: 1, op: '<=', n: 'n', to: n, start: 'Bắt đầu vòng ngoài: tạo i = 1. Phần này chỉ chạy một lần.' }, (i) => {
            count(run, lang, { i: 'j', from: 1, op: '<=', n: 'm', to: m, start: `Hàng ${i}: vòng trong chạy từ đầu, tạo j = 1.` }, (j) => run.at(cpp ? 'cout << "*";' : 'print("*", end="")', `In dấu * thứ ${j} của hàng ${i}.`, { print: '*' }));
            run.at(cpp ? 'cout << "\\n";' : 'print()', `Hàng ${i} đã đủ ${m} dấu *, nên xuống dòng.`, { set: cpp ? { j: null } : {}, print: '\n' });
        });
        return run;
    },
    best: (lang, a, source) => {
        const cpp = lang === 'cpp';
        const name = cpp ? 'viTri' : 'vi_tri';
        const run = new Run(source, [{ name: 'n', value: String(a.length) }, ...fresh(name, 'i')], { name: 'Mảng a', slots: a.length, cells: a, indexes: [name, 'i'] });
        let best = 0;
        run.at(cpp ? 'int viTri = 0;' : 'vi_tri = 0', `Tạm coi số đầu tiên là lớn nhất: a[0] = ${a[0]}.`, { set: { [name]: 0 }, seen: [0] });
        count(run, lang, { i: 'i', from: 1, op: '<', n: 'n', to: a.length, start: 'Bắt đầu vòng lặp từ phần tử thứ hai: tạo i = 1.' }, (i) => {
            const more = a[i] > a[best];
            run.at(cpp ? 'if (a[i] > a[viTri])' : 'if a[i] > a[vi_tri]:', `a[${i}] > a[${best}], tức là ${a[i]} > ${a[best]}: ${more ? 'đúng.' : 'sai, nên bỏ qua.'}`, { read: ['i', name], seen: [i, best] });
            if (!more) return;
            best = i;
            run.at(cpp ? 'viTri = i;' : 'vi_tri = i', `Số lớn nhất đến lúc này là a[${i}] = ${a[i]}, nên ${name} = ${i}.`, { set: { [name]: i }, read: ['i'] });
        });
        const shift = `cộng 1 vì đề đánh số từ 1: ${best} + 1 = ${best + 1}.`;
        if (cpp) {
            run.at('cout << a[viTri] << " ";', `In số lớn nhất: a[${best}] = ${a[best]}. Hết vòng lặp nên không còn i.`, { set: { i: null }, read: [name], seen: [best], print: `${a[best]} ` });
            run.at('cout << viTri + 1 << "\\n";', `In vị trí, ${shift}`, { read: [name], print: `${best + 1}\n` });
        } else {
            run.at('print(a[vi_tri], vi_tri + 1)', `In a[${best}] = ${a[best]} và vị trí, ${shift}`, { read: [name], seen: [best], print: `${a[best]} ${best + 1}\n` });
        }
        return run;
    },
    typo: (lang, input, source) => {
        const cpp = lang === 'cpp';
        const run = new Run(source, cpp ? [{ name: 'n', value: String(input.length) }, ...fresh('i', 'x')] : fresh('x'), { name: 'Mảng a', slots: input.length, cells: [] });
        const a: number[] = [];
        const edit = (x: number) => {
            run.at(cpp ? 'if (x != 0)' : 'if x != 0:', x ? `${x} khác 0 là đúng: đây là số cần giữ.` : '0 khác 0 là sai: Tèo muốn xóa, nên xét nhánh tiếp theo.', { read: ['x'] });
            if (x) {
                a.push(x);
                run.at(cpp ? 'a.push_back(x);' : 'a.append(x)', `Thêm ${x} vào cuối mảng. Mảng có ${a.length} phần tử.`, { read: ['x'], cells: [...a], wrote: [a.length - 1] });
                return;
            }
            const last = a.length - 1;
            run.at(cpp ? 'else if (!a.empty())' : 'elif len(a) > 0:', a.length ? 'Mảng không rỗng, nên xóa được.' : 'Mảng đang rỗng, nên không làm gì.', { seen: a.length ? [last] : [] });
            if (a.length) run.at(cpp ? 'a.pop_back();' : 'a.pop()', `Bỏ phần tử cuối là ${a.pop()}. Mảng còn ${a.length} phần tử.`, { cells: [...a] });
        };
        run.at(cpp ? 'vector<int> a;' : 'a = []', 'Tạo mảng a, ban đầu rỗng.');
        if (cpp) {
            count(run, lang, { i: 'i', from: 0, op: '<', n: 'n', to: input.length, start: 'Bắt đầu vòng lặp: tạo i = 0.', inner: ['x'] }, (i) => {
                run.at('int x; cin >> x;', `Đọc số Tèo gõ lần thứ ${i + 1}: x = ${input[i]}.`, { set: { x: input[i] } });
                edit(input[i]);
            });
        } else {
            input.forEach((x, i) => {
                run.at('for x in day:', `x nhận số Tèo gõ lần thứ ${i + 1}: ${x}.`, { set: { x } });
                edit(x);
            });
            run.at('for x in day:', 'Đã xét hết các số Tèo gõ, nên thoát vòng lặp.', { read: ['x'] });
        }
        run.at(cpp ? 'cout << a.size() << "\\n";' : 'print(len(a))', `In số phần tử còn lại: ${a.length}.`, { set: cpp ? { i: null } : {}, seen: a.map((_, i) => i), print: `${a.length}\n` });
        return run;
    },
    swapval: (_, input, source) => swap(source, input, false),
    swapptr: (_, input, source) => swap(source, input, true),
    walk: (_, a, source) => {
        const n = a.length;
        const end = 1000 + 4 * n;
        const run = new Run(source, [{ name: 'p', value: null, pointer: true }], { name: 'Mảng a', slots: n + 1, cells: [], first: 1000 });
        run.at(`int a[${n}] = {${a.join(', ')}};`, `Tạo mảng a gồm ${n} ô liền nhau, bắt đầu từ địa chỉ 1000.`, { cells: [...a, null], wrote: a.map((_, i) => i) });
        run.at('int* p = a', 'Tên a cho địa chỉ của a[0], nên p nhận 1000.', { set: { p: 1000 } });
        a.forEach((value, i) => {
            const address = 1000 + 4 * i;
            run.at(`p != a + ${n}`, `a + ${n} là ${end}. ${address} khác ${end}, nên vào vòng lặp.`, { read: ['p'] });
            run.at('cout << *p << " ";', `Đến ô ${address}, đọc được ${value} và in ra.`, { read: ['p'], seen: [i], print: `${value} ` });
            run.at('p++', `p đi tiếp một phần tử: ${address} + 4 = ${address + 4}.`, { set: { p: address + 4 } });
        });
        run.at(`p != a + ${n}`, `p đã bằng a + ${n}, vị trí ngay sau phần tử cuối. Thoát vòng lặp.`, { read: ['p'] });
        return run;
    },
    alloc: (lang, [n], source) => {
        const run = new Run(source, [{ name: 'p', value: null, pointer: true }, ...fresh('n', 'i')], { name: 'Vùng nhớ xin bằng new', slots: n, cells: [], first: 5000, indexes: ['i'] });
        run.at('int n;', 'Tạo biến n. Dấu ? nghĩa là n chưa có giá trị xác định.', { set: { n: '?' } });
        run.at('cin >> n;', `Đọc ${n} từ dữ liệu vào, cất vào n.`, { set: { n } });
        const cells: Cells = Array(n).fill('?');
        run.at('int* p = new int[n];', `Xin ${n} ô liền nhau, p giữ địa chỉ ô đầu. Các ô chưa có giá trị.`, { set: { p: 5000 }, read: ['n'], cells: [...cells], wrote: cells.map((_, i) => i) });
        count(run, lang, { i: 'i', from: 0, op: '<', n: 'n', to: n, start: 'Bắt đầu vòng lặp: tạo i = 0.' }, (i) => {
            cells[i] = i * 10;
            run.at('p[i] = i * 10;', `Đi tiếp ${i} phần tử từ 5000 là ô ${5000 + 4 * i}. Cất ${i * 10} vào.`, { read: ['p', 'i'], cells: [...cells], wrote: [i] });
        });
        run.at('cout << p[n - 1] << "\\n";', `In phần tử cuối: p[${n - 1}] = ${n * 10 - 10}. Hết vòng lặp nên không còn i.`, { set: { i: null }, read: ['p', 'n'], seen: [n - 1], print: `${n * 10 - 10}\n` });
        run.at('delete[] p;', `Trả lại ${n} ô. p vẫn ghi 5000, nhưng không được dùng nữa.`, { read: ['p'], cells: Array(n).fill(null) });
        run.at('p = nullptr;', 'Gán nullptr cho p, để không dùng nhầm vùng nhớ đã trả.', { set: { p: 'nullptr' } });
        return run;
    },
    prime: (lang, [so], source) => {
        const cpp = lang === 'cpp';
        const run = new Run(source, [
            ...fresh('x', 'i').map((box) => ({ ...box, frame: cpp ? 'laNguyenTo' : 'la_nguyen_to' })),
            { name: 'so', value: null, frame: cpp ? 'main' : 'ngoài hàm' },
        ]);
        const no = cpp ? 'return false;' : 'return False';
        const call = cpp ? 'laNguyenTo(so)' : 'if la_nguyen_to(so):';
        if (cpp) run.at('int so;', 'Chương trình bắt đầu từ main: tạo biến so.', { set: { so: '?' } });
        run.at(cpp ? 'cin >> so;' : 'so = int(input())', `Đọc ${so} từ dữ liệu vào, cất vào so.`, { set: { so } });
        run.at(call, `Gọi hàm: tạo x, chép ${so} từ so vào.`, { set: { x: so }, read: ['so'] });
        /** Tries the numbers one by one, as the function does. */
        const check = () => {
            run.at(cpp ? 'if (x < 2)' : 'if x < 2:', `${so} < 2 là ${so < 2 ? 'đúng.' : 'sai, nên đi tiếp xuống dưới.'}`, { read: ['x'] });
            if (so < 2) {
                run.at(no, `Hàm dừng ngay và trả về ${cpp ? 'false' : 'False'}: ${so} không phải số nguyên tố.`);
                return false;
            }
            run.at(cpp ? 'int i = 2' : 'i = 2', 'Thử từ 2: tạo i = 2.', { set: { i: 2 } });
            for (let i = 2; ; i++) {
                const more = i * i <= so;
                run.at('i * i <= x', `${i} × ${i} = ${i * i} ${more ? `không quá ${so}, nên thử i = ${i}.` : `đã vượt ${so}, nên thoát vòng lặp.`}`, { read: ['i', 'x'] });
                if (!more) break;
                const left = so % i;
                run.at(cpp ? 'if (x % i == 0)' : 'if x % i == 0:', `${so} chia ${i} dư ${left}${left ? `: ${i} không phải ước.` : `: ${i} là một ước.`}`, { read: ['x', 'i'] });
                if (!left) {
                    run.at(no, `Hàm dừng ngay và trả về ${cpp ? 'false' : 'False'}, không thử tiếp nữa.`, { nth: 1 });
                    return false;
                }
                run.at(cpp ? 'i++' : 'i += 1', `Thử số tiếp theo: i = ${i + 1}.`, { set: { i: i + 1 } });
            }
            run.at(cpp ? 'return true;' : 'return True', `Không tìm thấy ước nào: hàm trả về ${cpp ? 'true' : 'True'}.`, { set: cpp ? { i: null } : {} });
            return true;
        };
        const prime = check();
        run.at(call, `Trở lại chỗ gọi hàm, nhận được ${cpp ? prime : prime ? 'True' : 'False'}. Các biến của hàm mất đi.`, { set: { x: null, i: null } });
        const said = prime ? 'giữ lại' : 'bỏ ra';
        run.at(cpp ? `cout << "${said}\\n";` : `print("${said}")`, `${so} ${prime ? 'là' : 'không phải'} số nguyên tố: in ra ${said}.`, { print: `${said}\n` });
        return run;
    },
    power: (lang, input, source) => {
        const cpp = lang === 'cpp';
        const end = cpp ? ';' : '';
        const run = new Run(source, fresh('a', 'b', 'kq'));
        let [a, b] = input;
        let kq = 1;
        const cut = (x: number) => (x < 1000 ? `${x}.` : `${x}, chia 1000 dư ${x % 1000}.`);
        if (cpp) run.at('long long a, b;', 'Tạo hai biến a và b. Dấu ? nghĩa là chưa có giá trị xác định.', { set: { a: '?', b: '?' } });
        run.at(cpp ? 'cin >> a >> b;' : 'a, b = map(int, input().split())', `Đọc a = ${a} và b = ${b} từ dữ liệu vào.`, { set: { a, b } });
        run.at(cpp ? 'long long kq = 1;' : 'kq = 1', 'Tạo kq = 1. Mỗi lần xét lại b > 0, kq × aᵇ vẫn có cùng số dư với phép tính ban đầu.', { set: { kq } });
        a %= 1000;
        run.at(`a %= M${end}`, input[0] < 1000 ? `a đã nhỏ hơn 1000 nên vẫn là ${a}.` : `${input[0]} chia 1000 dư ${a}, cất lại vào a.`, { set: { a } });
        while (b > 0) {
            run.at('b > 0', `${b} > 0 là đúng, nên vào vòng lặp.`, { read: ['b'] });
            const odd = b % 2 === 1;
            run.at('b % 2 == 1', `${b} là số ${odd ? 'lẻ: tách ra một số a, nhân vào kq.' : 'chẵn: không cần nhân vào kq.'}`, { read: ['b'] });
            if (odd) {
                run.at(`kq = kq * a % M${end}`, `${kq} × ${a} = ${cut(kq * a)}`, { set: { kq: (kq * a) % 1000 }, read: ['a'] });
                kq = (kq * a) % 1000;
            }
            run.at(`a = a * a % M${end}`, `Bình phương a: ${a} × ${a} = ${cut(a * a)}`, { set: { a: (a * a) % 1000 } });
            a = (a * a) % 1000;
            run.at(cpp ? 'b /= 2;' : 'b //= 2', `Chia đôi số mũ, bỏ phần lẻ: b = ${b >> 1}.`, { set: { b: b >> 1 } });
            b >>= 1;
        }
        run.at('b > 0', '0 > 0 là sai, nên thoát vòng lặp.', { read: ['b'] });
        run.at(cpp ? 'cout << kq << "\\n";' : 'print(kq)', `In kq ra màn hình: ${kq}.`, { read: ['kq'], print: `${kq}\n` });
        return run;
    },
    scope: (lang, [calls], source) => {
        const cpp = lang === 'cpp';
        const call = cpp ? 'demLuot();' : 'dem_luot()';
        const run = new Run(source, [
            { name: 'rieng', value: null, frame: cpp ? 'demLuot' : 'dem_luot' },
            { name: 'chung', value: null, frame: 'ngoài hàm' },
        ]);
        run.at(cpp ? 'int chung = 0;' : 'chung = 0', 'Tạo chung = 0 ở ngoài mọi hàm. Biến này còn đến hết chương trình.', { set: { chung: 0 } });
        for (let i = 1; i <= calls; i++) {
            // In Python the line that defines the function holds the same text.
            const nth = cpp ? i - 1 : i;
            run.at(call, `Gọi hàm lần ${i}.`, { nth });
            if (!cpp) run.at('global chung', 'Báo trước: chung trong hàm này là biến ở ngoài hàm.');
            run.at(cpp ? 'int rieng = 0;' : 'rieng = 0', `Tạo một biến rieng mới, bằng 0.${i > 1 ? ' Biến rieng của lần gọi trước đã mất.' : ''}`, { set: { rieng: 0 } });
            run.at(cpp ? 'rieng++;' : 'rieng += 1', 'rieng tăng từ 0 lên 1.', { set: { rieng: 1 } });
            run.at(cpp ? 'chung++;' : 'chung += 1', `chung tăng từ ${i - 1} lên ${i}.`, { set: { chung: i } });
            run.at(cpp ? 'cout << rieng << " " << chung << "\\n";' : 'print(rieng, chung)', `In ra màn hình: 1 ${i}.`, { read: ['rieng', 'chung'], print: `1 ${i}\n` });
            run.at(call, `Hàm chạy xong: rieng mất đi, chung vẫn còn và bằng ${i}.`, { set: { rieng: null }, nth });
        }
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

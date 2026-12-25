import type { ArrayState } from './arraySteps';

export type Peg = 0 | 1 | 2;
export const PEGS = ['A', 'B', 'C'] as const;

/** A call that has not returned yet, and which of its three jobs it is on. */
export interface HanoiCall { disks: number; from: Peg; to: Peg; spare: Peg; job: 0 | 1 | 2 | 3 }

export interface HanoiStep {
    text: string;
    moves: number;
    /** The disks on each peg, from the bottom up. */
    pegs: number[][];
    /** The colour of disk `i + 1`. */
    states: ArrayState[];
    /** The open calls, the first one first. */
    calls: HanoiCall[];
}

/** The number of disks, 1 to 5, or null. */
export const parseDisks = (text: string) => (/^[1-5]$/.test(text.trim()) ? Number(text) : null);

export function hanoiSteps(n: number): HanoiStep[] {
    const pegs: number[][] = [Array.from({ length: n }, (_, i) => n - i), [], []];
    const calls: HanoiCall[] = [];
    const steps: HanoiStep[] = [];
    let moves = 0;

    const show = (text: string, state: (disk: number) => ArrayState) => steps.push({
        text,
        moves,
        pegs: pegs.map((p) => [...p]),
        states: Array.from({ length: n }, (_, i) => state(i + 1)),
        calls: calls.map((c) => ({ ...c })),
    });
    const move = (disk: number, from: Peg, to: Peg, before: string) => {
        pegs[to].push(pegs[from].pop()!);
        moves++;
        show(`${before} chuyển đĩa ${disk} từ ${PEGS[from]} sang ${PEGS[to]}.`, (d) => (d === disk ? 'compare' : 'idle'));
    };
    const run = (disks: number, from: Peg, to: Peg, spare: Peg) => {
        const call: HanoiCall = { disks, from, to, spare, job: 0 };
        calls.push(call);
        if (disks === 1) {
            move(1, from, to, 'Chỉ có 1 đĩa:');
        } else {
            const above = (d: number): ArrayState => (d < disks ? 'mark' : 'idle');
            call.job = 1;
            show(`Đĩa ${disks} đang bị đè. Việc 1: chuyển ${disks - 1} đĩa ở trên từ ${PEGS[from]} sang ${PEGS[spare]}.`, above);
            run(disks - 1, from, spare, to);
            call.job = 2;
            move(disks, from, to, 'Việc 2:');
            call.job = 3;
            show(`Việc 3: chuyển ${disks - 1} đĩa từ ${PEGS[spare]} sang ${PEGS[to]}, đặt lên đĩa ${disks}.`, above);
            run(disks - 1, spare, to, from);
        }
        calls.pop();
    };

    show(`Cần chuyển ${n} đĩa từ A sang C.`, () => 'idle');
    run(n, 0, 2, 1);
    show(`Xong: ${n} đĩa đã ở cọc C, sau ${moves} lần chuyển.`, () => 'done');
    return steps;
}

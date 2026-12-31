import { parseVisual } from '@/lib/lessonVisual';
import { parseTrace } from '@/lib/traceSteps';

const code = 'int n;\ncin >> n;\ncout << n;';
const spec = (...steps: unknown[]) => `${code}\n===\n${steps.map((s) => JSON.stringify(s)).join('\n')}`;
const start = [0, {}, [], '', 'Bắt đầu'];

it('adds up what is printed and tells which values changed', () => {
    const trace = parseTrace(spec([1, { n: '?' }, [], '', 'a'], [2, { n: '6', i: '1' }, [], '6 | ', 'b'], [3, { n: '6' }, [], '"\n', 'c']))!;
    expect(trace.source).toBe(code);
    expect(trace.steps.map((s) => s.out)).toEqual(['', '6 | ', '6 | "\n']);
    expect(trace.steps[0].vars).toEqual([{ name: 'n', value: '?', changed: false }]);
    expect(trace.steps[1].vars.map((v) => v.changed)).toEqual([true, true]);
    expect(trace.steps[2].vars).toEqual([{ name: 'n', value: '6', changed: false }]);
});

it('reads containers, also empty ones and tables', () => {
    const table = { kind: 'vector', name: 'a', rows: [['1', '2'], ['3', '4']], now: [1, 0] };
    const empty = { kind: 'stack', name: 's', rows: [[]] };
    expect(parseTrace(spec(start, [1, {}, [table, empty], '', 'a']))!.steps[1].holders).toEqual([table, empty]);
});

const holder = (h: object) => spec(start, [1, {}, [{ kind: 'stack', name: 's', rows: [['1']], ...h }], '', 'a']);
it.each([
    ['no program', `===\n${JSON.stringify(start)}\n${JSON.stringify(start)}`],
    ['no steps', code],
    ['one step', spec(start)],
    ['too many steps', spec(...Array(81).fill(start))],
    ['a long program', `${'x;\n'.repeat(41)}===\n${JSON.stringify(start)}\n${JSON.stringify(start)}`],
    ['broken JSON', `${code}\n===\n[0,{}\n[1`],
    ['an object for a step', spec(start, {})],
    ['null for a step', spec(start, null)],
    ['a line past the program', spec(start, [4, {}, [], '', 'a'])],
    ['half a line', spec(start, [1.5, {}, [], '', 'a'])],
    ['a number for a value', spec(start, [1, { n: 6 }, [], '', 'a'])],
    ['a list of variables', spec(start, [1, ['n'], [], '', 'a'])],
    ['too many variables', spec(start, [1, Object.fromEntries([...'abcdefghi'].map((c) => [c, '1'])), [], '', 'a'])],
    ['no text', spec(start, [1, {}, [], '', ''])],
    ['a number printed', spec(start, [1, {}, [], 6, 'a'])],
    ['an unknown container', holder({ kind: 'heap' })],
    ['two rows in a stack', holder({ rows: [['1'], ['2']] })],
    ['a number in a container', holder({ rows: [[1]] })],
    ['no rows', holder({ rows: [] })],
    ['a long row', holder({ rows: [Array(13).fill('1')] })],
    ['a cell outside', holder({ now: [0, 1] })],
    ['a null container', spec(start, [1, {}, [null], '', 'a'])],
])('refuses %s', (_, text) => {
    expect(parseTrace(text)).toBeNull();
});

it('is a kind of visual, without a name on its first line', () => {
    expect(parseVisual(`trace\n${spec(start, start)}`)).toEqual({ type: 'trace', trace: parseTrace(spec(start, start)) });
    expect(parseVisual(`trace sum\n${spec(start, start)}`)).toBeNull();
});

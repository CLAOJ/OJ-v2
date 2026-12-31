import { ARRAY_ALGOS, parseArray, type ArrayAlgo, type ArrayInput } from './arraySteps';
import { CODE_ALGOS, parseCode, type CodeAlgo } from './codeSteps';
import { parseTable, TABLE_ALGOS, type TableAlgo, type TableInput } from './tableSteps';
import { parseTree, TREE_ALGOS, type TreeAlgo, type TreeInput } from './treeSteps';
import { GRAPH_ALGOS, parseGraphInput, type GraphAlgo, type GraphInput } from './graphSteps';
import { parseGrid } from './gridSteps';
import { parseDisks } from './hanoiSteps';
import { NET_ALGOS, parseNet, type NetAlgo, type NetInput } from './netSteps';
import { LINE_ALGOS, parseStations, parseThree, type Line, type LineAlgo, type Station } from './lineSteps';
import { parsePoints, parseTurn, type Point } from './pointSteps';
import { parseValues, SORTS, type Sort } from './sortSteps';
import { parseTrace, type Trace } from './traceSteps';

export type LessonVisual =
    | { type: 'sort'; sort: Sort; values: number[] }
    | { type: 'graph'; algo: GraphAlgo; input: GraphInput }
    | { type: 'array'; algo: ArrayAlgo; text: string; input: ArrayInput }
    | { type: 'tree'; algo: TreeAlgo; text: string; input: TreeInput }
    | { type: 'table'; algo: TableAlgo; text: string; input: TableInput }
    | { type: 'net'; algo: NetAlgo; text: string; input: NetInput }
    | { type: 'code'; algo: CodeAlgo; text: string; input: number[] }
    | { type: 'trace'; trace: Trace }
    | { type: 'grid'; rows: string[] }
    | { type: 'hanoi'; disks: number }
    | { type: 'turn'; points: Point[] }
    | { type: 'hull'; points: Point[] }
    | { type: 'three'; lines: Line[] }
    | { type: 'lines'; algo: LineAlgo; stations: Station[] };

/**
 * Reads the inside of a ```visual block. The first line names the drawing and the
 * rest is its data, written like a problem's input:
 *   sort bubble 5 2 4 1
 *   graph dijkstra, then `n m` and one `u v w` per line
 *   grid, then rows of `.`, `#` and `S`
 *   array and a name from ARRAY_ALGOS, then the input of that lesson's problem
 *   tree and a name from TREE_ALGOS, then the input of that lesson's problem
 *   net and a name from NET_ALGOS, then the input of that lesson's problem
 *   table and a name from TABLE_ALGOS, then the input of that lesson's problem
 *   code and a name from CODE_ALGOS, then the numbers the program starts with
 *   trace, then a program, a line `===` and the steps of one run of it, see parseTrace
 *   hanoi, then the number of disks on the same line
 *   points turn, then three lines `x y`; points hull, then `n` and n lines `x y`
 *   lines three, then three lines `k b`; lines cht or lines lichao, then `n` and n lines `x t p`
 */
export function parseVisual(spec: string): LessonVisual | null {
    const [, type, name, rest] = /^(sort|graph|grid|points|lines|array|tree|net|table|code|trace|hanoi)\b[ \t]*(\w*)\s*([^]*)$/.exec(spec.trim()) ?? [];
    if (type === 'sort') {
        const sort = SORTS.find((s) => s === name);
        const values = rest.includes('\n') ? null : parseValues(rest);
        return sort && values ? { type, sort, values } : null;
    }
    if (type === 'graph') {
        const algo = GRAPH_ALGOS.find((a) => a === name);
        const input = algo && parseGraphInput(algo, rest);
        return input ? { type, algo, input } : null;
    }
    if (type === 'points' && (name === 'turn' || name === 'hull')) {
        const points = name === 'turn' ? parseTurn(rest) : parsePoints(rest);
        return points && { type: name, points };
    }
    if (type === 'lines' && name === 'three') {
        const lines = parseThree(rest);
        return lines && { type: name, lines };
    }
    if (type === 'lines') {
        const algo = LINE_ALGOS.find((a) => a === name);
        const stations = algo && parseStations(algo, rest);
        return stations ? { type, algo, stations } : null;
    }
    if (type === 'array') {
        const algo = ARRAY_ALGOS.find((a) => a === name);
        const input = algo && parseArray(algo, rest);
        return input ? { type, algo, text: rest, input } : null;
    }
    if (type === 'tree') {
        const algo = TREE_ALGOS.find((a) => a === name);
        const input = algo && parseTree(algo, rest);
        return input ? { type, algo, text: rest, input } : null;
    }
    if (type === 'net') {
        const algo = NET_ALGOS.find((a) => a === name);
        const input = algo && parseNet(algo, rest);
        return input ? { type, algo, text: rest, input } : null;
    }
    if (type === 'table') {
        const algo = TABLE_ALGOS.find((a) => a === name);
        const input = algo && parseTable(algo, rest);
        return input ? { type, algo, text: rest, input } : null;
    }
    if (type === 'code') {
        const algo = CODE_ALGOS.find((a) => a === name);
        const input = algo && parseCode(algo, rest);
        return input ? { type, algo, text: rest, input } : null;
    }
    if (type === 'trace') {
        const trace = name ? null : parseTrace(rest);
        return trace && { type, trace };
    }
    if (type === 'hanoi') {
        const disks = rest ? null : parseDisks(name);
        return disks ? { type, disks } : null;
    }
    const rows = type === 'grid' && !name ? parseGrid(rest) : null;
    return rows ? { type: 'grid', rows } : null;
}

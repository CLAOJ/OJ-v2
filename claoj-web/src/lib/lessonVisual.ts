import { GRAPH_ALGOS, parseGraphInput, type GraphAlgo, type GraphInput } from './graphSteps';
import { parseGrid } from './gridSteps';
import { parseValues, SORTS, type Sort } from './sortSteps';

export type LessonVisual =
    | { type: 'sort'; sort: Sort; values: number[] }
    | { type: 'graph'; algo: GraphAlgo; input: GraphInput }
    | { type: 'grid'; rows: string[] };

/**
 * Reads the inside of a ```visual block. The first line names the drawing and the
 * rest is its data, written like a problem's input:
 *   sort bubble 5 2 4 1
 *   graph dijkstra, then `n m` and one `u v w` per line
 *   grid, then rows of `.`, `#` and `S`
 */
export function parseVisual(spec: string): LessonVisual | null {
    const [, type, name, rest] = /^(sort|graph|grid)\b[ \t]*(\w*)\s*([^]*)$/.exec(spec.trim()) ?? [];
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
    const rows = type === 'grid' && !name ? parseGrid(rest) : null;
    return rows ? { type: 'grid', rows } : null;
}

# Step-by-step drawings in lessons

A fenced block with the language `visual` becomes a drawing that the reader can step through,
play, and try on their own data. A block that cannot be read stays an ordinary code block, so check
the preview after writing one. The data is written like a problem's input.

| First line | Data | The reader can change |
|---|---|---|
| `sort <name> 5 2 4 1` | 2 to 10 numbers from 1 to 99, on the same line. Names: `bubble`, `selection`, `insertion`, `merge`, `quick` | the numbers |
| `graph dfs`, `graph stack`, `graph bfs` | `n m`, then `m` lines `u v`, undirected | the graph, the start vertex |
| `graph dijkstra` | `n m`, then `m` lines `u v w`, undirected, `w` from 1 to 99 | the graph, the start vertex |
| `graph bellman` | `n m`, then `m` lines `u v w`, directed, `w` from -99 to 99 | the graph, the start vertex |
| `graph topo` | `n m`, then `m` lines `u v`, directed | the graph |
| `graph kruskal` | `n m`, then `m` lines `u v w`, undirected, `w` from 1 to 99 | the graph |
| `graph dsu` | `n q`, then `q` lines `1 u v` (join) or `2 u` (size of the group) | the events |
| `array prefix`, `array sparse` | `n q`, `n` numbers from 0 to 99, then `q` lines `l r` | the data |
| `array diff` | `n m`, then `m` lines `l r k` | the data |
| `array pair`, `array window`, `array answer` | `n` and the target, then `n` numbers | the data |
| `array bound` | `n q`, `n` numbers that never fall, then `q` numbers | the data |
| `array visible`, `array maxima` | `n`, or `n k`, then `n` numbers | the data |
| `array sieve`, `array linear` | `n` from 2 to 50 | `n` |
| `tree heap` | up to 12 numbers on one line: 1 to 99 adds, 0 takes out the largest | the data |
| `tree fenwick`, `tree segment` | `n q`, then for `segment` the `n` numbers, then `q` lines `1 i x` or `2 l r` | the data |
| `tree lca` | `n q`, `n - 1` edges, then `q` lines `u v` | the data |
| `tree trie` | `n`, then one name of 1 to 6 letters per line | the data |
| `tree treap` | `q`, then one operation per line: `1 k x`, `2 k`, `3 l r` or `4 k` | the data |
| `net scc` | `n m`, then `m` lines `u v`, directed | the data |
| `net bridge` | `n m`, then `m` lines `u v`, undirected; the same edge at most twice | the data |
| `net matching` | `n m k`, then `k` lines: person `u`, machine `v` | the data |
| `net flow` | `n m k`, `n` and then `m` capacities from 0 to 9, then `k` lines: student `i`, shift `j` | the data |
| `net euler` | `n`, then `n` dominoes `a b` | the data |
| `net twosat` | `n m`, then `m` lines `sang a b`, `khac a b` or `cung a b` | the data |
| `tree party` | `n`, `n` scores from 1 to 9, then `n - 1` edges `u v`; vertex 1 is the root | the data |
| `table coins` | `n k`, then `k` notes | the data |
| `table mango`, `table streak` | `n`, then `n` numbers; `streak` also takes negative ones | the data |
| `table paths` | `n m`, then `n` rows of `.` and `#` | the data |
| `table knapsack` | `n w`, then `n` lines: weight, value | the data |
| `table assign` | `n`, then an `n` by `n` table | the data |
| `table floyd` | `n m q`, `m` lines `u v w`, undirected, then `q` lines `u v` | the data |
| `table sos` | `k n q`, `n` bitmasks, then `q` bitmasks, in decimal | the data |
| `table split` | `n k`, then `n` numbers from 1 to 9 | the data |
| `hanoi 3` | the number of disks, 1 to 5, on the same line | the number of disks |
| `points turn` | three lines `x y` for A, B and C, from 0 to 12 | drags the points |
| `points hull` | `n` from 3 to 10, then `n` lines `x y`, from 0 to 12 | the points, by typing or dragging |
| `lines three` | three lines `k b`, `k` falling from at most 5 to at least 0, `b` from 0 to 20 | drags the lines up and down |
| `lines cht`, `lines lichao` | `n` from 2 to 6, then `n` stations `x t p`: `x` rising from 0 to 20, `t` from 0 to 99, `p` from 1 to 20 and falling for `cht` | the stations |
| `grid` | 2 to 8 rows of 2 to 8 cells: `.` free, `#` wall, `S` a start | the walls |
| `trace` | a program, a line `===`, then the steps of one run of it, see below | nothing |

Arrays have at most 10 numbers, 8 for `prefix` and `diff`; the exact limits are in `parseArray`. The limits for trees are in `parseTree`, those for `net` in `parseNet`, those for `table` in `parseTable`.

Graphs have 2 to 8 vertices, 1 to 14 edges, and no loop or repeated edge. Edges are visited in the
order they are written. A grid without `S` goes from the first cell to the last; with `S` it spreads
from every one of them.

````
```visual
graph dijkstra
4 4
1 2 10
1 3 2
3 2 3
2 4 4
```
````

### Any program, line by line

`trace` holds a C++ or Python program of up to 40 lines and 2 to 80 steps, one JSON array per line:
`[line, {"name": "value"}, [container], "printed", "text"]`. `line` counts from 1, 0 is before the program
starts; `printed` is only what this step prints. A container is
`{"kind": "stack", "name": "s", "rows": [["1", "2"]], "now": [0, 1]}`: `kind` is `vector`, `stack`, `queue`,
`deque`, `priority_queue`, `set`, `map`, `list`, `dict` or `heapq`, and only a `vector` or `list` may have more than one row. `now` is the row and
column being looked at and can be left out. A stack lists its top last; the queues list the next one out first.
All values are strings. Read by `claoj-web/src/lib/traceSteps.ts`.

````
```visual
trace
int n = 2;
cout << n * 3;
===
[1, {"n": "2"}, [], "", "n is 2."]
[2, {"n": "2"}, [], "6", "Prints 2 * 3."]
```
````

Deploy the web code before saving a lesson that uses a new kind of drawing; until then readers see
the raw block.

Code: `claoj-web/src/lib/lessonVisual.ts` reads the block, `*Steps.ts` next to it work out the steps, and `components/lessons/*Visual.tsx` draw them.

## Review questions

A `quiz` block becomes review questions, shown one at a time. Nothing is saved or counted.

````
```quiz
? What does BFS use?
- A stack
+ A queue
> The vertex reached first is left first.
```
````

`?` starts a question, `+` is the right option, `-` a wrong one and `>` the explanation; other lines
continue the part above them. Each question needs 2 to 5 options, exactly one of them right, and an
explanation. All parts are Markdown; use a fence of four backticks when a question contains code.
Read by `claoj-web/src/lib/lessonQuiz.ts`, drawn by `components/lessons/Quiz.tsx`.

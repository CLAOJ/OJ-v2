package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

// mockProblem is a problem that can really be graded: solve makes the expected
// outputs, and the sources are what the mock users "submitted".
type mockProblem struct {
	code, name, typ, group string
	points                 float64
	difficulty             float64 // 0 easy .. 1 hard; drives the mock verdicts
	hidden                 bool    // only in the running contest
	story, input, output   string
	limits                 string
	sampleIn, sampleOut    string
	gen                    func(r *rand.Rand) string
	solve                  func(in string) string
	cpp, py                string
	wrong                  string // Python; gets some tests wrong
}

func (p mockProblem) statement() string {
	return fmt.Sprintf("%s\n\n## Dữ liệu vào\n\n%s\n\n## Dữ liệu ra\n\n%s\n\n## Ràng buộc\n\n%s\n\n"+
		"## Ví dụ\n\n### Input\n\n```\n%s\n```\n\n### Output\n\n```\n%s\n```",
		p.story, p.input, p.output, p.limits, strings.TrimSpace(p.sampleIn), strings.TrimSpace(p.sampleOut))
}

func ints(in string) []int {
	var out []int
	for _, f := range strings.Fields(in) {
		var n int
		fmt.Sscan(f, &n)
		out = append(out, n)
	}
	return out
}

func line(v any) string { return fmt.Sprintln(v) }

// list is "n\na1 .. an\n" with values in lo..hi.
func list(r *rand.Rand, n, lo, hi int) string {
	var b strings.Builder
	fmt.Fprintln(&b, n)
	for i := range n {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprint(&b, lo+r.IntN(hi-lo+1))
	}
	b.WriteByte('\n')
	return b.String()
}

var problems = []mockProblem{
	{
		code: "aplusb", name: "A cộng B", typ: "implementation", group: "basic", points: 1, difficulty: 0.05,
		story: "Cho hai số nguyên $a$ và $b$. Hãy tính tổng của chúng.",
		input: "Một dòng chứa hai số nguyên $a$ và $b$.", output: "In ra $a + b$.",
		limits:   "- $|a|, |b| \\le 10^{18}$",
		sampleIn: "3 4\n", sampleOut: "7\n",
		gen: func(r *rand.Rand) string {
			return fmt.Sprintln(r.Int64N(2e18)-1e18, r.Int64N(2e18)-1e18)
		},
		solve: func(in string) string { v := ints(in); return line(v[0] + v[1]) },
		cpp:   "#include <iostream>\nint main() {\n    long long a, b;\n    std::cin >> a >> b;\n    std::cout << a + b << \"\\n\";\n}\n",
		py:    "a, b = map(int, input().split())\nprint(a + b)\n",
		wrong: "a, b = map(int, input().split())\nprint(int(float(a) + float(b)))\n",
	},
	{
		code: "maxarray", name: "Số lớn nhất", typ: "implementation", group: "basic", points: 2, difficulty: 0.15,
		story: "Cho dãy $n$ số nguyên. Hãy tìm số lớn nhất trong dãy.",
		input: "Dòng đầu chứa $n$. Dòng thứ hai chứa $n$ số nguyên $a_i$.", output: "In ra số lớn nhất.",
		limits:   "- $1 \\le n \\le 1000$\n- $|a_i| \\le 10^9$",
		sampleIn: "5\n-3 8 2 8 1\n", sampleOut: "8\n",
		gen:   func(r *rand.Rand) string { return list(r, 1+r.IntN(1000), -1e9, r.IntN(2)*1e9-1) },
		solve: func(in string) string { return line(slices.Max(ints(in)[1:])) },
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n;\n    cin >> n;\n    long long best = LLONG_MIN, x;\n    while (n--) { cin >> x; best = max(best, x); }\n    cout << best << \"\\n\";\n}\n",
		py:    "input()\nprint(max(map(int, input().split())))\n",
		wrong: "input()\nbest = 0\nfor x in map(int, input().split()):\n    best = max(best, x)\nprint(best)\n",
	},
	{
		code: "palin", name: "Xâu đối xứng", typ: "string", group: "basic", points: 3, difficulty: 0.25,
		story: "Một xâu là đối xứng nếu đọc xuôi hay đọc ngược đều như nhau. Hãy kiểm tra xâu $s$.",
		input: "Một dòng chứa xâu $s$ gồm các chữ cái thường.", output: "In ra `YES` nếu $s$ đối xứng, ngược lại in ra `NO`.",
		limits:   "- $1 \\le |s| \\le 1000$",
		sampleIn: "abcba\n", sampleOut: "YES\n",
		gen: func(r *rand.Rand) string {
			b := make([]byte, 1+r.IntN(500))
			for i := range b {
				b[i] = byte('a' + r.IntN(26))
			}
			rev := slices.Clone(b)
			slices.Reverse(rev)
			s := append(b, rev...)
			if r.IntN(2) == 0 {
				s[len(s)/3] = 'a' + (s[len(s)/3]-'a'+1)%26
			}
			return string(s) + "\n"
		},
		solve: func(in string) string {
			b := []byte(strings.TrimSpace(in))
			rev := slices.Clone(b)
			slices.Reverse(rev)
			if slices.Equal(b, rev) {
				return "YES\n"
			}
			return "NO\n"
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    string s;\n    cin >> s;\n    cout << (equal(s.begin(), s.end(), s.rbegin()) ? \"YES\" : \"NO\") << \"\\n\";\n}\n",
		py:    "s = input().strip()\nprint(\"YES\" if s == s[::-1] else \"NO\")\n",
		wrong: "s = input().strip()\nprint(\"YES\" if s[0] == s[-1] else \"NO\")\n",
	},
	{
		code: "prefixsum", name: "Tổng đoạn", typ: "data-structures", group: "practice", points: 5, difficulty: 0.4,
		story:    "Cho dãy $n$ số nguyên và $q$ truy vấn. Mỗi truy vấn hỏi tổng các số từ vị trí $l$ đến $r$.",
		input:    "Dòng đầu chứa $n$. Dòng thứ hai chứa $n$ số nguyên $a_i$. Dòng thứ ba chứa $q$. Mỗi dòng trong $q$ dòng tiếp theo chứa $l$ và $r$.",
		output:   "Với mỗi truy vấn, in ra tổng trên một dòng.",
		limits:   "- $1 \\le n, q \\le 2000$\n- $|a_i| \\le 10^9$\n- $1 \\le l \\le r \\le n$",
		sampleIn: "4\n1 2 3 4\n2\n1 4\n2 3\n", sampleOut: "10\n5\n",
		gen: func(r *rand.Rand) string {
			n, q := 2+r.IntN(1999), 1+r.IntN(2000)
			var b strings.Builder
			b.WriteString(list(r, n, -1e9, 1e9))
			fmt.Fprintln(&b, q)
			for range q {
				l := 1 + r.IntN(n)
				fmt.Fprintln(&b, l, l+r.IntN(n-l+1))
			}
			return b.String()
		},
		solve: func(in string) string {
			v := ints(in)
			n := v[0]
			sum := make([]int, n+1)
			for i := range n {
				sum[i+1] = sum[i] + v[i+1]
			}
			var b strings.Builder
			for q := v[n+2:]; len(q) > 0; q = q[2:] {
				fmt.Fprintln(&b, sum[q[1]]-sum[q[0]-1])
			}
			return b.String()
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n, q;\n    cin >> n;\n    vector<long long> s(n + 1);\n    for (int i = 1; i <= n; i++) { cin >> s[i]; s[i] += s[i - 1]; }\n    cin >> q;\n    while (q--) { int l, r; cin >> l >> r; cout << s[r] - s[l - 1] << \"\\n\"; }\n}\n",
		py:    "n = int(input())\ns = [0]\nfor x in map(int, input().split()):\n    s.append(s[-1] + x)\nfor _ in range(int(input())):\n    l, r = map(int, input().split())\n    print(s[r] - s[l - 1])\n",
		wrong: "n = int(input())\ns = [0]\nfor x in map(int, input().split()):\n    s.append(s[-1] + x)\nfor _ in range(int(input())):\n    l, r = map(int, input().split())\n    print(s[r] - s[l])\n",
	},
	{
		code: "fibmod", name: "Fibonacci", typ: "math", group: "practice", points: 5, difficulty: 0.45,
		story: "Dãy Fibonacci: $F_0 = 0$, $F_1 = 1$, $F_n = F_{n-1} + F_{n-2}$. Hãy tính $F_n \\bmod (10^9 + 7)$.",
		input: "Một số nguyên $n$.", output: "In ra $F_n \\bmod (10^9 + 7)$.",
		limits:   "- $0 \\le n \\le 10^5$",
		sampleIn: "10\n", sampleOut: "55\n",
		gen: func(r *rand.Rand) string { return line(r.IntN(1e5 + 1)) },
		solve: func(in string) string {
			a, b := 0, 1
			for range ints(in)[0] {
				a, b = b, (a+b)%1_000_000_007
			}
			return line(a)
		},
		cpp:   "#include <iostream>\nint main() {\n    int n;\n    std::cin >> n;\n    long long a = 0, b = 1;\n    while (n--) { long long c = (a + b) % 1000000007; a = b; b = c; }\n    std::cout << a << \"\\n\";\n}\n",
		py:    "a, b = 0, 1\nfor _ in range(int(input())):\n    a, b = b, (a + b) % (10**9 + 7)\nprint(a)\n",
		wrong: "a, b = 0, 1\nfor _ in range(int(input())):\n    a, b = b, (a + b) % (10**9 + 9)\nprint(a)\n",
	},
	{
		code: "mazebfs", name: "Mê cung", typ: "graphs", group: "practice", points: 8, difficulty: 0.6,
		story: "Cho mê cung $n \\times m$, ô `.` đi được, ô `#` là tường. Tìm số bước ít nhất từ góc trên trái đến góc dưới phải, mỗi bước sang một ô chung cạnh.",
		input: "Dòng đầu chứa $n$ và $m$. Mỗi dòng trong $n$ dòng tiếp theo chứa $m$ ký tự.", output: "In ra số bước ít nhất, hoặc `-1` nếu không đến được.",
		limits:   "- $1 \\le n, m \\le 60$\n- Ô xuất phát và ô đích luôn đi được.",
		sampleIn: "3 4\n..#.\n#...\n..#.\n", sampleOut: "5\n",
		gen: func(r *rand.Rand) string {
			n, m := 2+r.IntN(59), 2+r.IntN(59)
			var b strings.Builder
			fmt.Fprintln(&b, n, m)
			for i := range n {
				for j := range m {
					if r.IntN(4) == 0 && i+j > 0 && i+j < n+m-2 {
						b.WriteByte('#')
					} else {
						b.WriteByte('.')
					}
				}
				b.WriteByte('\n')
			}
			return b.String()
		},
		solve: func(in string) string {
			f := strings.Fields(in)
			g := f[2:]
			n, m := len(g), len(g[0])
			dist := map[[2]int]int{{0, 0}: 0}
			for queue := [][2]int{{0, 0}}; len(queue) > 0; queue = queue[1:] {
				at := queue[0]
				for _, d := range [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
					to := [2]int{at[0] + d[0], at[1] + d[1]}
					if to[0] < 0 || to[1] < 0 || to[0] >= n || to[1] >= m || g[to[0]][to[1]] == '#' {
						continue
					}
					if _, seen := dist[to]; !seen {
						dist[to] = dist[at] + 1
						queue = append(queue, to)
					}
				}
			}
			if d, ok := dist[[2]int{n - 1, m - 1}]; ok {
				return line(d)
			}
			return "-1\n"
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n, m;\n    cin >> n >> m;\n    vector<string> g(n);\n    for (auto &row : g) cin >> row;\n    vector<vector<int>> d(n, vector<int>(m, -1));\n    queue<pair<int, int>> q;\n    q.push({0, 0});\n    d[0][0] = 0;\n    int dx[] = {0, 1, 0, -1}, dy[] = {1, 0, -1, 0};\n    while (!q.empty()) {\n        auto [x, y] = q.front();\n        q.pop();\n        for (int k = 0; k < 4; k++) {\n            int u = x + dx[k], v = y + dy[k];\n            if (u < 0 || v < 0 || u >= n || v >= m || g[u][v] == '#' || d[u][v] >= 0) continue;\n            d[u][v] = d[x][y] + 1;\n            q.push({u, v});\n        }\n    }\n    cout << d[n - 1][m - 1] << \"\\n\";\n}\n",
		py:    "from collections import deque\nn, m = map(int, input().split())\ng = [input().strip() for _ in range(n)]\nd = {(0, 0): 0}\nq = deque(d)\nwhile q:\n    x, y = q.popleft()\n    for u, v in ((x, y + 1), (x + 1, y), (x, y - 1), (x - 1, y)):\n        if 0 <= u < n and 0 <= v < m and g[u][v] == \".\" and (u, v) not in d:\n            d[u, v] = d[x, y] + 1\n            q.append((u, v))\nprint(d.get((n - 1, m - 1), -1))\n",
		wrong: "n, m = map(int, input().split())\nprint(n + m - 2)\n",
	},
	{
		code: "knapsack", name: "Cái túi", typ: "dp", group: "practice", points: 10, difficulty: 0.7,
		story: "Có $n$ đồ vật, đồ vật thứ $i$ nặng $w_i$ và có giá trị $v_i$. Chọn một số đồ vật có tổng khối lượng không quá $W$ sao cho tổng giá trị lớn nhất.",
		input: "Dòng đầu chứa $n$ và $W$. Mỗi dòng trong $n$ dòng tiếp theo chứa $w_i$ và $v_i$.", output: "In ra tổng giá trị lớn nhất.",
		limits:   "- $1 \\le n \\le 50$\n- $1 \\le W, w_i \\le 1000$\n- $1 \\le v_i \\le 10^6$",
		sampleIn: "3 5\n3 30\n2 25\n4 50\n", sampleOut: "55\n",
		gen: func(r *rand.Rand) string {
			n := 10 + r.IntN(41)
			var b strings.Builder
			fmt.Fprintln(&b, n, 200+r.IntN(801))
			for range n {
				fmt.Fprintln(&b, 1+r.IntN(300), 1+r.IntN(1e6))
			}
			return b.String()
		},
		solve: func(in string) string {
			v := ints(in)
			best := make([]int, v[1]+1)
			for it := v[2:]; len(it) > 0; it = it[2:] {
				for c := v[1]; c >= it[0]; c-- {
					best[c] = max(best[c], best[c-it[0]]+it[1])
				}
			}
			return line(best[v[1]])
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n, W;\n    cin >> n >> W;\n    vector<long long> f(W + 1);\n    while (n--) {\n        int w, v;\n        cin >> w >> v;\n        for (int c = W; c >= w; c--) f[c] = max(f[c], f[c - w] + v);\n    }\n    cout << f[W] << \"\\n\";\n}\n",
		py:    "n, W = map(int, input().split())\nf = [0] * (W + 1)\nfor _ in range(n):\n    w, v = map(int, input().split())\n    for c in range(W, w - 1, -1):\n        f[c] = max(f[c], f[c - w] + v)\nprint(f[W])\n",
		wrong: "n, W = map(int, input().split())\nitems = [tuple(map(int, input().split())) for _ in range(n)]\nitems.sort(key=lambda t: -t[1] / t[0])\ntotal = 0\nfor w, v in items:\n    if w <= W:\n        W -= w\n        total += v\nprint(total)\n",
	},
	{
		code: "lis", name: "Dãy con tăng dài nhất", typ: "dp", group: "practice", points: 12, difficulty: 0.8,
		story: "Cho dãy $n$ số nguyên. Tìm độ dài dãy con tăng nghiêm ngặt dài nhất.",
		input: "Dòng đầu chứa $n$. Dòng thứ hai chứa $n$ số nguyên $a_i$.", output: "In ra độ dài tìm được.",
		limits:   "- $1 \\le n \\le 1000$\n- $1 \\le a_i \\le 100$",
		sampleIn: "6\n5 1 4 2 4 3\n", sampleOut: "3\n",
		gen: func(r *rand.Rand) string { return list(r, 500+r.IntN(501), 1, 100) },
		solve: func(in string) string {
			var tail []int
			for _, x := range ints(in)[1:] {
				i, _ := slices.BinarySearch(tail, x)
				if i == len(tail) {
					tail = append(tail, x)
				} else {
					tail[i] = x
				}
			}
			return line(len(tail))
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n, x;\n    cin >> n;\n    vector<int> t;\n    while (n--) {\n        cin >> x;\n        auto it = lower_bound(t.begin(), t.end(), x);\n        if (it == t.end()) t.push_back(x); else *it = x;\n    }\n    cout << t.size() << \"\\n\";\n}\n",
		py:    "from bisect import bisect_left\ninput()\nt = []\nfor x in map(int, input().split()):\n    i = bisect_left(t, x)\n    if i == len(t):\n        t.append(x)\n    else:\n        t[i] = x\nprint(len(t))\n",
		wrong: "from bisect import bisect_right\ninput()\nt = []\nfor x in map(int, input().split()):\n    i = bisect_right(t, x)\n    if i == len(t):\n        t.append(x)\n    else:\n        t[i] = x\nprint(len(t))\n",
	},
	{
		code: "digitsum", name: "Tổng chữ số", typ: "math", group: "contest", points: 3, difficulty: 0.15, hidden: true,
		story: "Tính tổng các chữ số của số nguyên dương $n$.",
		input: "Một số nguyên $n$.", output: "In ra tổng các chữ số của $n$.",
		limits:   "- $1 \\le n \\le 10^{18}$",
		sampleIn: "2026\n", sampleOut: "10\n",
		gen: func(r *rand.Rand) string { return line(1 + r.Int64N(1e18)) },
		solve: func(in string) string {
			sum := 0
			for _, c := range strings.TrimSpace(in) {
				sum += int(c - '0')
			}
			return line(sum)
		},
		cpp:   "#include <iostream>\nint main() {\n    long long n, s = 0;\n    std::cin >> n;\n    for (; n; n /= 10) s += n % 10;\n    std::cout << s << \"\\n\";\n}\n",
		py:    "print(sum(map(int, input().strip())))\n",
		wrong: "n = int(input())\nprint(n % 9 or 9)\n",
	},
	{
		code: "coins", name: "Đổi tiền", typ: "dp", group: "contest", points: 7, difficulty: 0.55, hidden: true,
		story: "Có $n$ loại đồng xu, mỗi loại có vô hạn đồng. Dùng ít đồng xu nhất để được đúng $S$ đồng.",
		input: "Dòng đầu chứa $n$ và $S$. Dòng thứ hai chứa $n$ mệnh giá $c_i$.", output: "In ra số đồng xu ít nhất, hoặc `-1` nếu không thể.",
		limits:   "- $1 \\le n \\le 10$\n- $1 \\le S \\le 5000$\n- $1 \\le c_i \\le 100$",
		sampleIn: "3 6\n1 3 4\n", sampleOut: "2\n",
		gen: func(r *rand.Rand) string {
			n := 2 + r.IntN(9)
			coins := make([]string, n)
			for i := range coins {
				coins[i] = fmt.Sprint(2 + r.IntN(99))
			}
			return fmt.Sprintf("%d %d\n%s\n", n, 100+r.IntN(4901), strings.Join(coins, " "))
		},
		solve: func(in string) string {
			v := ints(in)
			const inf = 1 << 30
			f := make([]int, v[1]+1)
			for s := 1; s <= v[1]; s++ {
				f[s] = inf
				for _, c := range v[2:] {
					if c <= s {
						f[s] = min(f[s], f[s-c]+1)
					}
				}
			}
			if f[v[1]] >= inf {
				return "-1\n"
			}
			return line(f[v[1]])
		},
		cpp:   "#include <bits/stdc++.h>\nusing namespace std;\nint main() {\n    int n, S;\n    cin >> n >> S;\n    vector<int> c(n), f(S + 1, 1e9);\n    for (int &x : c) cin >> x;\n    f[0] = 0;\n    for (int s = 1; s <= S; s++)\n        for (int x : c)\n            if (x <= s) f[s] = min(f[s], f[s - x] + 1);\n    cout << (f[S] >= 1e9 ? -1 : f[S]) << \"\\n\";\n}\n",
		py:    "n, S = map(int, input().split())\ncoins = list(map(int, input().split()))\nINF = 10**9\nf = [0] + [INF] * S\nfor s in range(1, S + 1):\n    for c in coins:\n        if c <= s and f[s - c] + 1 < f[s]:\n            f[s] = f[s - c] + 1\nprint(f[S] if f[S] < INF else -1)\n",
		wrong: "n, S = map(int, input().split())\ncount = 0\nfor c in sorted(map(int, input().split()), reverse=True):\n    count += S // c\n    S %= c\nprint(count if S == 0 else -1)\n",
	},
}

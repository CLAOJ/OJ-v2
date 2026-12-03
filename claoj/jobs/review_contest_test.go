package jobs

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
)

var contestStart = time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)

// cppCopy is a realistic solution; the renamed copies of it share its shape.
const cppCopy = `#include <bits/stdc++.h>
using namespace std;

long long solveCase(const vector<long long> &a, long long k) {
    long long best = 0;
    long long cur = 0;
    for (size_t i = 0; i < a.size(); ++i) {
        cur = max(a[i], cur + a[i]);
        best = max(best, cur);
    }
    if (best < k) {
        return -1;
    }
    return best - k;
}

int countWindows(const vector<int> &arr, int width) {
    int found = 0;
    int run = 0;
    for (size_t i = 0; i < arr.size(); ++i) {
        if (arr[i] % 2 == 0) {
            run++;
        } else {
            run = 0;
        }
        if (run >= width) {
            found++;
        }
    }
    return found;
}

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int tests;
    cin >> tests;
    while (tests--) {
        int n;
        long long k;
        cin >> n >> k;
        vector<long long> a(n);
        for (auto &x : a) cin >> x;
        cout << solveCase(a, k) << "\n";
    }
    return 0;
}
`

// cppBrute is a subtask brute force, the kind of code many contestants write the same way.
const cppBrute = `#include <bits/stdc++.h>
using namespace std;

long long bruteCount(const vector<int> &a, int target) {
    int n = a.size();
    long long count = 0;
    for (int mask = 1; mask < (1 << n); ++mask) {
        long long sum = 0;
        for (int b = 0; b < n; ++b) {
            if (mask & (1 << b)) {
                sum += a[b];
            }
        }
        if (sum == target) {
            count++;
        }
    }
    return count;
}

long long bruteBest(const vector<int> &a, int limit) {
    int n = a.size();
    long long best = -1;
    for (int mask = 1; mask < (1 << n); ++mask) {
        long long sum = 0;
        int len = 0;
        for (int b = 0; b < n; ++b) {
            if (mask & (1 << b)) {
                sum += a[b];
                len++;
            }
        }
        if (sum <= limit && len > 0) {
            best = max(best, sum);
        }
    }
    return best;
}

int main() {
    int tests;
    cin >> tests;
    while (tests--) {
        int n, target;
        cin >> n >> target;
        vector<int> a(n);
        for (auto &x : a) {
            cin >> x;
        }
        cout << bruteCount(a, target) << " " << bruteBest(a, target) << "\n";
    }
    return 0;
}
`

// cppBfs is unrelated to the others: a graph shortest-path solution.
const cppBfs = `#include <bits/stdc++.h>
using namespace std;

struct Edge {
    int to;
    int cost;
};

vector<vector<Edge>> graph;
vector<int> dist;

void addEdge(int u, int v, int w) {
    graph[u].push_back({v, w});
    graph[v].push_back({u, w});
}

void dijkstra(int source) {
    priority_queue<pair<int, int>, vector<pair<int, int>>, greater<pair<int, int>>> pq;
    dist.assign(graph.size(), INT_MAX);
    dist[source] = 0;
    pq.push({0, source});
    while (!pq.empty()) {
        auto [d, u] = pq.top();
        pq.pop();
        if (d != dist[u]) continue;
        for (auto &e : graph[u]) {
            if (d + e.cost < dist[e.to]) {
                dist[e.to] = d + e.cost;
                pq.push({dist[e.to], e.to});
            }
        }
    }
}

int main() {
    int nodes, edges;
    scanf("%d %d", &nodes, &edges);
    graph.assign(nodes + 1, {});
    for (int i = 0; i < edges; ++i) {
        int u, v, w;
        scanf("%d %d %d", &u, &v, &w);
        addEdge(u, v, w);
    }
    dijkstra(1);
    for (int v = 1; v <= nodes; ++v) {
        printf("%d ", dist[v] == INT_MAX ? -1 : dist[v]);
    }
    printf("\n");
    return 0;
}
`

// cppStrings is another unrelated solution: a string DP with recursion and a map.
const cppStrings = `#include <bits/stdc++.h>
using namespace std;

map<string, int> memo;

int countWays(const string &s, int pos) {
    if (pos == (int)s.size()) return 1;
    auto key = s.substr(pos);
    if (memo.count(key)) return memo[key];
    int total = 0;
    if (s[pos] != '0') {
        total += countWays(s, pos + 1);
    }
    if (pos + 1 < (int)s.size() && stoi(s.substr(pos, 2)) <= 26) {
        total += countWays(s, pos + 2);
    }
    return memo[key] = total;
}

bool isPalindrome(const string &t) {
    int l = 0, r = (int)t.size() - 1;
    while (l < r) {
        if (t[l++] != t[r--]) return false;
    }
    return true;
}

int main() {
    int q;
    cin >> q;
    cin.ignore();
    while (q--) {
        string line;
        getline(cin, line);
        memo.clear();
        cout << countWays(line, 0) << (isPalindrome(line) ? " yes" : " no") << "\n";
    }
    return 0;
}
`

var (
	identRename = regexp.MustCompile(`\b[A-Za-z_]\w*\b`)
	copyNames   = map[string]string{"solveCase": "giaiCase", "best": "ketQua", "cur": "hienTai", "a": "day",
		"arr": "mang", "found": "demDay", "run": "chayDai", "width": "doRong", "tests": "soTest",
		"x": "phanTu", "i": "chiSo", "k": "nguong", "countWindows": "demCuaSo"}
	bruteNames = map[string]string{"bruteCount": "demTong", "bruteBest": "tongLonNhat", "count": "dem",
		"sum": "tong", "best": "lonNhat", "len": "doDai", "mask": "tapCon", "target": "mucTieu",
		"limit": "nguong", "tests": "soTest", "x": "phanTu", "a": "day", "b": "bit"}
)

// renamed replaces identifiers listed in names. Shapes ignore identifiers, so the result has the same shape as src.
func renamed(src string, names map[string]string) string {
	return identRename.ReplaceAllStringFunc(src, func(w string) string {
		if r, ok := names[w]; ok {
			return r
		}
		return w
	})
}

// linesProgram returns a program of exactly n non-blank lines.
func linesProgram(n int) string {
	lines := []string{"#include <bits/stdc++.h>", "using namespace std;", "int main() {", "    int total = 0;"}
	for i := 0; len(lines) < n-2; i++ {
		lines = append(lines, fmt.Sprintf("    total += %d;", i))
	}
	return strings.Join(append(lines, "    return 0;", "}"), "\n") + "\n"
}

func contestProblem(id uint, code string) models.Problem {
	return models.Problem{ID: id, Code: code, Name: "Problem " + code, Points: 100, TimeLimit: 2,
		MemoryLimit: 262144, Description: "Given an array, answer each query."}
}

func contestSub(id, pid uint, code, src string, at time.Time) ReviewSubmission {
	return ReviewSubmission{ID: id, ProblemID: pid, ProblemCode: code, Language: "CPP17", Result: "AC",
		Points: 100, Date: at, Source: src}
}

func contestUser(name string, start time.Time, subs ...ReviewSubmission) ContestUser {
	return ContestUser{Username: name, Start: start, Subs: subs}
}

func aiRef(id, pid uint, src, effort string) models.PlagiarismAIReference {
	model := "deepseek-x/" + effort
	return models.PlagiarismAIReference{ID: id, ProblemID: pid, Language: "CPP17", Source: src,
		Origin: "generated", Model: &model}
}

// simpleContest gives each name one accepted submission on problem A; IDs are 1..n in the order given.
func simpleContest(names ...string) ContestReviewInput {
	programs := []string{cppCopy, cppBfs, cppStrings, cppBrute}
	in := ContestReviewInput{Problems: []models.Problem{contestProblem(1, "A")}}
	for i, n := range names {
		at := contestStart.Add(time.Duration(i+1) * time.Minute)
		in.Users = append(in.Users, contestUser(n, contestStart, contestSub(uint(i+1), 1, "A", programs[i%len(programs)], at)))
	}
	return in
}

// factLine returns the timeline line of submission id in prompt.
func factLine(t *testing.T, prompt string, id uint) string {
	t.Helper()
	marker := fmt.Sprintf("- #%d ", id)
	for _, line := range strings.Split(prompt, "\n") {
		if strings.HasPrefix(line, marker) {
			return line
		}
	}
	t.Fatalf("no timeline line for #%d in prompt", id)
	return ""
}

func TestContestPrefix_SameForAllUsers(t *testing.T) {
	in := ContestReviewInput{
		Problems: []models.Problem{contestProblem(1, "A")},
		Refs:     map[uint][]models.PlagiarismAIReference{1: {aiRef(7, 1, cppCopy, "off")}},
		Users: []ContestUser{
			contestUser("alice", contestStart, contestSub(1, 1, "A", cppCopy, contestStart.Add(5*time.Minute))),
			contestUser("bob", contestStart, contestSub(2, 1, "A", cppBfs, contestStart.Add(9*time.Minute))),
		},
	}
	prefix := ContestPrefix(in)
	idx := newShapeIndex(in)
	pa, _, _ := ContestUserPrompt(in, idx, in.Users[0], 1<<30)
	pb, _, _ := ContestUserPrompt(in, idx, in.Users[1], 1<<30)
	if !strings.HasPrefix(pa, prefix) || !strings.HasPrefix(pb, prefix) {
		t.Fatal("a contestant's prompt does not start with ContestPrefix")
	}
	if pa[len(prefix):] == pb[len(prefix):] {
		t.Fatal("the per-contestant parts are identical")
	}
	if !strings.Contains(prefix, "#### AI reference ref7 (off)") {
		t.Fatalf("prefix lacks the reference header:\n%s", prefix)
	}
}

func TestContestUserPrompt_FactsLine(t *testing.T) {
	at := contestStart.Add(12 * time.Minute)
	u := contestUser("carol", contestStart,
		contestSub(10, 1, "A", linesProgram(7), at),
		contestSub(11, 1, "A", linesProgram(26), at.Add(11*time.Second)))
	in := ContestReviewInput{Problems: []models.Problem{contestProblem(1, "A")}, Users: []ContestUser{u}}
	prompt, _, _ := ContestUserPrompt(in, newShapeIndex(in), u, 1<<30)

	first := factLine(t, prompt, 10)
	if !strings.Contains(first, "@12.0min (first)") {
		t.Errorf("first line = %q, want @12.0min (first)", first)
	}
	if !strings.Contains(first, "SKELETON? next #11 11s later has 26 lines") {
		t.Errorf("first line = %q, want SKELETON flag", first)
	}
	if second := factLine(t, prompt, 11); !strings.Contains(second, "(11s after previous)") {
		t.Errorf("second line = %q, want (11s after previous)", second)
	}
}

func TestContestUserPrompt_SimilarDirection(t *testing.T) {
	in := ContestReviewInput{
		Problems: []models.Problem{contestProblem(1, "A")},
		Users: []ContestUser{
			contestUser("alice", contestStart, contestSub(1, 1, "A", cppCopy, contestStart.Add(10*time.Minute))),
			contestUser("bob", contestStart, contestSub(2, 1, "A", renamed(cppCopy, copyNames), contestStart.Add(40*time.Minute))),
			contestUser("carol", contestStart, contestSub(3, 1, "A", cppBfs, contestStart.Add(20*time.Minute))),
			contestUser("dave", contestStart, contestSub(4, 1, "A", cppStrings, contestStart.Add(25*time.Minute))),
			contestUser("erin", contestStart, contestSub(5, 1, "A", cppBrute, contestStart.Add(30*time.Minute))),
		},
	}
	idx := newShapeIndex(in)
	aPrompt, _, _ := ContestUserPrompt(in, idx, in.Users[0], 1<<30)
	bPrompt, bMatches, _ := ContestUserPrompt(in, idx, in.Users[1], 1<<30)

	if l := factLine(t, bPrompt, 2); !strings.Contains(l, "which was submitted EARLIER") {
		t.Errorf("bob's line = %q, want EARLIER", l)
	}
	if l := factLine(t, aPrompt, 1); !strings.Contains(l, "which was submitted LATER") {
		t.Errorf("alice's line = %q, want LATER", l)
	}
	if !strings.Contains(bPrompt, "## OTHER CONTESTANTS' MATCHED CODE") || !strings.Contains(bPrompt, cppCopy) {
		t.Error("bob's prompt does not carry alice's source under the matched-code section")
	}
	if len(bMatches) != 1 || !bMatches[0].Earlier || bMatches[0].Pct < 90 {
		t.Errorf("bob's matches = %+v, want one earlier match at >= 90%%", bMatches)
	}
}

func TestContestUserPrompt_SubtaskBruteForceNotSimilar(t *testing.T) {
	// bob's file holds the brute force renamed plus other subtasks: the shared part is
	// well under half of his program, so it must not count as a copy.
	bob := renamed(cppBrute, bruteNames) + "\n" + cppBfs + "\n" + cppStrings
	in := ContestReviewInput{
		Problems: []models.Problem{contestProblem(1, "A")},
		Users: []ContestUser{
			contestUser("alice", contestStart, contestSub(1, 1, "A", cppBrute, contestStart.Add(10*time.Minute))),
			contestUser("bob", contestStart, contestSub(2, 1, "A", bob, contestStart.Add(40*time.Minute))),
		},
	}
	idx := newShapeIndex(in)
	for i, u := range in.Users {
		prompt, matches, _ := ContestUserPrompt(in, idx, u, 1<<30)
		if strings.Contains(prompt, "SIMILAR") || len(matches) != 0 {
			t.Errorf("%s: unexpected similarity (matches %+v)", in.Users[i].Username, matches)
		}
	}
}

func TestContestUserPrompt_MedianUsesRawScores(t *testing.T) {
	// dave's program holds the first 60% of carol's brute force plus unrelated code: a
	// contained part that fails the 50% rule. Raw best scores are about 0.6 for carol and
	// dave, so the typical match on this problem is about 60%, not 0%.
	bruteLines := strings.Split(cppBrute, "\n")
	davePart := renamed(strings.Join(bruteLines[:len(bruteLines)*6/10], "\n"), bruteNames)
	in := ContestReviewInput{
		Problems: []models.Problem{contestProblem(1, "A")},
		Users: []ContestUser{
			contestUser("alice", contestStart, contestSub(1, 1, "A", cppCopy, contestStart.Add(10*time.Minute))),
			contestUser("bob", contestStart, contestSub(2, 1, "A", renamed(cppCopy, copyNames), contestStart.Add(20*time.Minute))),
			contestUser("carol", contestStart, contestSub(3, 1, "A", cppBrute, contestStart.Add(15*time.Minute))),
			contestUser("dave", contestStart, contestSub(4, 1, "A", davePart+"\n"+cppBfs, contestStart.Add(30*time.Minute))),
			contestUser("erin", contestStart, contestSub(5, 1, "A", cppStrings, contestStart.Add(35*time.Minute))),
		},
	}
	idx := newShapeIndex(in)
	prompt, _, _ := ContestUserPrompt(in, idx, in.Users[0], 1<<30)
	line := factLine(t, prompt, 1)
	if !strings.Contains(line, "SIMILAR") {
		t.Fatalf("alice's line = %q, want a SIMILAR flag", line)
	}
	if strings.Contains(line, "(typical best match on this problem 0%)") {
		t.Errorf("alice's line = %q: typical match came from filtered scores, want the raw median", line)
	}
}

func TestContestUserPrompt_TemplateChanged(t *testing.T) {
	oldTmpl := "#define FOR for\n#define el endl\n#define speed ios::sync_with_stdio(false)\n#define ll long long\n"
	newTmpl := "#define FORD for\n#define SZ(x) ((int)(x).size())\n#define str string\nusing maximum = long long;\n"
	at := contestStart
	u := contestUser("frank", contestStart,
		contestSub(1, 1, "A", oldTmpl+cppCopy, at.Add(1*time.Minute)),
		contestSub(2, 1, "A", oldTmpl+cppBfs, at.Add(5*time.Minute)),
		contestSub(3, 1, "A", oldTmpl+newTmpl+cppBrute, at.Add(9*time.Minute)),
		contestSub(4, 1, "A", oldTmpl+newTmpl+"#define MOD 1000000007\n"+cppStrings, at.Add(12*time.Minute)))
	in := ContestReviewInput{Problems: []models.Problem{contestProblem(1, "A")}, Users: []ContestUser{u}}
	prompt, _, _ := ContestUserPrompt(in, newShapeIndex(in), u, 1<<30)

	if l := factLine(t, prompt, 3); !strings.Contains(l, "TEMPLATE_CHANGED: macros/aliases never used in their earlier submissions: FORD, SZ, maximum, str") {
		t.Errorf("line 3 = %q, want TEMPLATE_CHANGED with the four new names", l)
	}
	if l := factLine(t, prompt, 2); strings.Contains(l, "TEMPLATE_CHANGED") {
		t.Errorf("line 2 = %q, want no template flag", l)
	}
	if l := factLine(t, prompt, 4); strings.Contains(l, "TEMPLATE_CHANGED") {
		t.Errorf("line 4 = %q: one new name must not flag", l)
	}
}

func TestContestUserPrompt_TemplateNeedsEarlierNames(t *testing.T) {
	// The first attempt names no macros, so a later burst of new names is not a template change.
	newTmpl := "#define FORD for\n#define SZ(x) ((int)(x).size())\n#define str string\nusing maximum = long long;\n"
	at := contestStart
	u := contestUser("hank", contestStart,
		contestSub(1, 1, "A", cppBfs, at.Add(1*time.Minute)),
		contestSub(2, 1, "A", newTmpl+cppBrute, at.Add(5*time.Minute)))
	in := ContestReviewInput{Problems: []models.Problem{contestProblem(1, "A")}, Users: []ContestUser{u}}
	prompt, _, _ := ContestUserPrompt(in, newShapeIndex(in), u, 1<<30)
	if l := factLine(t, prompt, 2); strings.Contains(l, "TEMPLATE_CHANGED") {
		t.Errorf("line 2 = %q: earlier submission had no template names, want no TEMPLATE_CHANGED", l)
	}
}

func TestContestUserPrompt_AIRefSimilar(t *testing.T) {
	in := ContestReviewInput{
		Problems: []models.Problem{contestProblem(1, "A")},
		Refs:     map[uint][]models.PlagiarismAIReference{1: {aiRef(7, 1, cppCopy, "off")}},
		Users: []ContestUser{
			contestUser("alice", contestStart, contestSub(1, 1, "A", renamed(cppCopy, copyNames), contestStart.Add(10*time.Minute))),
			contestUser("bob", contestStart, contestSub(2, 1, "A", cppBfs, contestStart.Add(20*time.Minute))),
			contestUser("carol", contestStart, contestSub(3, 1, "A", cppStrings, contestStart.Add(25*time.Minute))),
		},
	}
	prompt, matches, _ := ContestUserPrompt(in, newShapeIndex(in), in.Users[0], 1<<30)
	if l := factLine(t, prompt, 1); !strings.Contains(l, "AI_REF_SIMILAR") {
		t.Errorf("alice's line = %q, want AI_REF_SIMILAR", l)
	}
	if len(matches) != 1 || !matches[0].AIRef || matches[0].Pct < 90 || matches[0].Other != "AI ref 7" {
		t.Errorf("matches = %+v, want one AI ref match at >= 90%%", matches)
	}
}

func TestContestUserPrompt_Truncates(t *testing.T) {
	at := contestStart
	u := contestUser("gina", contestStart,
		contestSub(1, 1, "A", cppBfs, at.Add(1*time.Minute)),
		contestSub(2, 1, "A", cppStrings, at.Add(2*time.Minute)),
		contestSub(3, 1, "A", cppBrute, at.Add(3*time.Minute)),
		contestSub(4, 1, "A", cppCopy, at.Add(4*time.Minute)))
	u.Subs[0].Result, u.Subs[1].Result, u.Subs[2].Result = "WA", "WA", "WA"
	in := ContestReviewInput{Problems: []models.Problem{contestProblem(1, "A")}, Users: []ContestUser{u}}
	idx := newShapeIndex(in)

	full, _, truncated := ContestUserPrompt(in, idx, u, 1<<30)
	if truncated {
		t.Fatal("prompt within the limit reported truncated")
	}
	short, _, truncated := ContestUserPrompt(in, idx, u, len(full)/2)
	if !truncated {
		t.Fatal("prompt over the limit not reported truncated")
	}
	if !strings.Contains(short, "(source omitted; see facts)") {
		t.Error("no omitted-source placeholder")
	}
	if !strings.Contains(short, cppCopy) {
		t.Error("the accepted source was dropped")
	}
	if !strings.Contains(short, cppBfs) {
		t.Error("the first attempt's source was dropped")
	}
	if strings.Contains(short, cppStrings) {
		t.Error("a middle attempt's source was kept")
	}
}

func TestReviewContest_WarmsThenFansOut(t *testing.T) {
	in := simpleContest("dave", "bob", "alice", "carol")
	fake := &contestFake{}
	rows := ReviewContest(context.Background(), fake, in, 5*time.Second)

	if len(rows) != 4 {
		t.Fatalf("got %d rows, want 4", len(rows))
	}
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.Username] = true
	}
	for _, n := range []string{"alice", "bob", "carol", "dave"} {
		if !seen[n] {
			t.Errorf("no row for %s", n)
		}
	}
	// Users are sorted by name, so alice is the warm-up call: it must end before any other starts.
	if len(fake.log) < 2 || fake.log[0] != "start:alice" || fake.log[1] != "end:alice" {
		t.Fatalf("call log = %v, want alice's call to finish before the others start", fake.log)
	}
}

func TestReviewContest_BudgetMarksNotReviewed(t *testing.T) {
	in := simpleContest("alice", "bob", "carol", "dave", "erin", "frank")
	fake := &contestFake{wait: map[string]bool{"bob": true, "carol": true, "dave": true, "erin": true, "frank": true}}
	rows := ReviewContest(context.Background(), fake, in, 200*time.Millisecond)

	got := map[string]string{}
	for _, r := range rows {
		got[r.Username] = r.Verdict
	}
	if got["alice"] != "clean" {
		t.Errorf("alice = %q, want clean", got["alice"])
	}
	for _, n := range []string{"bob", "carol", "dave", "erin", "frank"} {
		if got[n] != "not_reviewed" {
			t.Errorf("%s = %q, want not_reviewed", n, got[n])
		}
	}
}

func TestReviewContest_SortOrder(t *testing.T) {
	in := simpleContest("alice", "bob", "carol", "dave", "erin", "frank")
	fake := &contestFake{
		reply: map[string]string{
			"bob":   `{"verdict":"suspicious","summary":"s","evidence":[]}`,
			"carol": `{"verdict":"clean","summary":"s","evidence":[{"kind":"other","text":"x","submissions":[3]}]}`,
			"dave": `{"verdict":"likely_cheat","summary":"s","evidence":[` +
				`{"kind":"copy","text":"a","submissions":[4]},{"kind":"ai","text":"b","submissions":[4]},` +
				`{"kind":"other","text":"c","submissions":[4]}]}`,
			"erin": `{"verdict":"likely_cheat","summary":"s","evidence":[` +
				`{"kind":"copy","text":"a","submissions":[5]},{"kind":"ai","text":"b","submissions":[5]}]}`,
		},
		err: map[string]error{"frank": errors.New("boom")},
	}
	rows := ReviewContest(context.Background(), fake, in, 5*time.Second)

	var got []string
	for _, r := range rows {
		got = append(got, r.Username)
	}
	want := []string{"dave", "erin", "bob", "frank", "carol", "alice"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

// contestFake answers each review by the contestant named in its prompt and records call starts and ends.
type contestFake struct {
	mu    sync.Mutex
	log   []string
	reply map[string]string // username -> raw reply; default is a clean verdict
	err   map[string]error  // username -> call error
	wait  map[string]bool   // username -> block until the context ends
}

func (f *contestFake) event(s string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.log = append(f.log, s)
}

func (f *contestFake) Complete(ctx context.Context, msgs []ChatMessage) (ChatReply, error) {
	user := contestUserIn(msgs[1].Content)
	f.event("start:" + user)
	defer f.event("end:" + user)
	if f.wait[user] {
		// Sleeps well past the budget; the budget's cancel ends it first.
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
		return ChatReply{}, ctx.Err()
	}
	if err := f.err[user]; err != nil {
		return ChatReply{}, err
	}
	reply := f.reply[user]
	if reply == "" {
		reply = `{"verdict":"clean","summary":"ok","evidence":[]}`
	}
	return ChatReply{Content: reply}, nil
}

func (f *contestFake) Model() string { return "fake" }

func contestUserIn(prompt string) string {
	_, rest, _ := strings.Cut(prompt, "# CONTESTANT ")
	name, _, _ := strings.Cut(rest, "\n")
	return name
}

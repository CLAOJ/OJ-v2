package jobs

import (
	"strings"
	"testing"
)

// bruteForce is a 40-line-ish brute force solution used as a subtask-1 program.
const bruteForce = `int countPairs(const vector<int> &a, int target) {
    int count = 0;
    for (size_t i = 0; i < a.size(); ++i) {
        for (size_t j = i + 1; j < a.size(); ++j) {
            if (a[i] + a[j] == target) {
                count++;
            }
        }
    }
    return count;
}

int longestRun(const vector<int> &a) {
    int best = 0;
    int cur = 0;
    for (size_t i = 0; i < a.size(); ++i) {
        if (a[i] > 0) {
            cur++;
            best = max(best, cur);
        } else {
            cur = 0;
        }
    }
    return best;
}

int sumOfMaxes(const vector<int> &a) {
    int total = 0;
    for (size_t i = 0; i < a.size(); ++i) {
        int m = a[i];
        for (size_t j = i; j < a.size(); ++j) {
            m = max(m, a[j]);
            total += m;
        }
    }
    return total;
}

`

// renamedBruteForce is the same brute force with every identifier renamed.
const renamedBruteForce = `int solveCnt(const vector<int> &v, int t) {
    int c = 0;
    for (size_t p = 0; p < v.size(); ++p) {
        for (size_t q = p + 1; q < v.size(); ++q) {
            if (v[p] + v[q] == t) {
                c++;
            }
        }
    }
    return c;
}

int bestStreak(const vector<int> &v) {
    int bb = 0;
    int cc = 0;
    for (size_t p = 0; p < v.size(); ++p) {
        if (v[p] > 0) {
            cc++;
            bb = max(bb, cc);
        } else {
            cc = 0;
        }
    }
    return bb;
}

int sumOfPrefixMax(const vector<int> &v) {
    int acc = 0;
    for (size_t p = 0; p < v.size(); ++p) {
        int mx = v[p];
        for (size_t q = p; q < v.size(); ++q) {
            mx = max(mx, v[q]);
            acc += mx;
        }
    }
    return acc;
}
`

// unrelatedA and unrelatedB are two helper functions with different shape.
const unrelatedA = `struct Edge { int to; long long w; };

vector<long long> dijkstra(int src, const vector<vector<Edge>> &g) {
    const long long INF = (long long)4e18;
    vector<long long> dist(g.size(), INF);
    priority_queue<pair<long long, int>, vector<pair<long long, int>>, greater<pair<long long, int>>> pq;
    dist[src] = 0;
    pq.push({0, src});
    while (!pq.empty()) {
        auto [d, u] = pq.top();
        pq.pop();
        if (d != dist[u]) continue;
        for (auto &e : g[u]) {
            if (d + e.w < dist[e.to]) {
                dist[e.to] = d + e.w;
                pq.push({dist[e.to], e.to});
            }
        }
    }
    return dist;
}
`

const unrelatedB = `string compressText(const string &s) {
    string out;
    size_t i = 0;
    while (i < s.size()) {
        size_t j = i;
        while (j < s.size() && s[j] == s[i]) j++;
        out += s[i];
        out += to_string(j - i);
        i = j;
    }
    return out;
}

bool isPalindrome(const string &s) {
    int l = 0, r = (int)s.size() - 1;
    while (l < r) {
        if (s[l] != s[r]) return false;
        l++;
        r--;
    }
    return true;
}
`

// unrelatedC is a third helper: a sieve and a matrix power, unrelated to the brute force.
const unrelatedC = `vector<int> sieve(int n) {
    vector<bool> composite(n + 1, false);
    vector<int> primes;
    for (int i = 2; i <= n; ++i) {
        if (composite[i]) continue;
        primes.push_back(i);
        for (long long j = (long long)i * i; j <= n; j += i) {
            composite[j] = true;
        }
    }
    return primes;
}

typedef vector<vector<long long>> Mat;

Mat mulMod(const Mat &x, const Mat &y, long long mod) {
    int s = (int)x.size();
    Mat z(s, vector<long long>(s, 0));
    for (int i = 0; i < s; ++i)
        for (int k = 0; k < s; ++k) {
            if (x[i][k] == 0) continue;
            for (int j = 0; j < s; ++j) {
                z[i][j] = (z[i][j] + x[i][k] * y[k][j]) % mod;
            }
        }
    return z;
}

Mat matPow(Mat base, long long e, long long mod) {
    int s = (int)base.size();
    Mat res(s, vector<long long>(s, 0));
    for (int i = 0; i < s; ++i) res[i][i] = 1;
    while (e > 0) {
        if (e & 1) res = mulMod(res, base, mod);
        base = mulMod(base, base, mod);
        e >>= 1;
    }
    return res;
}
`

func TestOverlap_SubtaskInsideBiggerFile(t *testing.T) {
	big := unrelatedA + "\n" + renamedBruteForce + "\n" + unrelatedB + "\n" + unrelatedC + "\n" +
		"int main() {\n    ios::sync_with_stdio(false);\n    cin.tie(nullptr);\n" +
		"    int n;\n    cin >> n;\n    cout << n << endl;\n    return 0;\n}\n"
	if got := len(strings.Split(strings.TrimSpace(big), "\n")); got < 100 {
		t.Fatalf("fixture too short: %d lines", got)
	}
	small, large := Overlap(ShapeOf(bruteForce), ShapeOf(big))
	if small < 0.7 {
		t.Errorf("small = %.3f, want >= 0.7", small)
	}
	if large >= 0.5 {
		t.Errorf("large = %.3f, want < 0.5", large)
	}
}

func TestTemplateNames(t *testing.T) {
	src := `#include <bits/stdc++.h>
using namespace std;
#define FORD(i,a,b) for (int i = (a); i < (b); ++i)
#define SZ(a) ((int)(a).size())
using str=string;
typedef long long ll;
template <class T> bool maximum(T &a, T b) {
    if (a < b) { a = b; return true; }
    return false;
}
int main() { return 0; }
`
	got := TemplateNames(src)
	want := []string{"FORD", "SZ", "str", "maximum", "ll"}
	if len(got) != len(want) {
		t.Fatalf("TemplateNames = %v, want exactly %v", got, want)
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("missing %q in %v", name, got)
		}
	}
}

func TestFingerprint_IndentAndNaming(t *testing.T) {
	src := "int main() {\n" +
		"\tint ketQua = 0;\n" +
		"\tint so_chuoi = 1;\n" +
		"    ketQua += so_chuoi;\n" +
		"    return ketQua;\n" +
		"}\n"
	f := FingerprintOf(src)
	if f.Tab != 2 || f.Sp4 != 2 || f.Sp2 != 0 {
		t.Errorf("indent counts Tab=%d Sp2=%d Sp4=%d, want Tab=2 Sp2=0 Sp4=2", f.Tab, f.Sp2, f.Sp4)
	}
	if f.Camel != 1 || f.Snake != 1 {
		t.Errorf("naming counts Camel=%d Snake=%d, want 1 and 1", f.Camel, f.Snake)
	}
	if got := strings.Join(f.Flags(), ","); got != "MIXED_INDENT,MIXED_NAMING" {
		t.Errorf("Flags = %q", got)
	}
}

func TestFingerprint_KeywordsNotNaming(t *testing.T) {
	src := "int main() {\n\tvector<int> v;\n\tv.push_back(1);\n\tint ketQua = lower_bound(v.begin(), v.end(), 1) - v.begin();\n\treturn ketQua;\n}\n"
	f := FingerprintOf(src)
	if f.Camel != 1 || f.Snake != 0 {
		t.Errorf("Camel=%d Snake=%d, want Camel=1 Snake=0", f.Camel, f.Snake)
	}
	for _, flag := range f.Flags() {
		if flag == "MIXED_NAMING" {
			t.Errorf("unexpected MIXED_NAMING from library names")
		}
	}
}

func TestFingerprint_LibraryAndQualifiedNamesNotNaming(t *testing.T) {
	src := "#include <ext/pb_ds/assoc_container.hpp>\n" +
		"int main() {\n" +
		"\tios_base::sync_with_stdio(false);\n" +
		"\tvector<int> v;\n" +
		"\tsize_t n = 0;\n" +
		"\tv.emplace_back(make_pair(1, 2).first);\n" +
		"\tint ketQua = n;\n" +
		"\treturn ketQua;\n" +
		"}\n"
	f := FingerprintOf(src)
	if f.Snake != 0 || f.Camel != 1 {
		t.Errorf("Camel=%d Snake=%d, want Camel=1 Snake=0", f.Camel, f.Snake)
	}
	for _, flag := range f.Flags() {
		if flag == "MIXED_NAMING" {
			t.Errorf("unexpected MIXED_NAMING from library/qualified names")
		}
	}
}

func TestFingerprint_RealSnakeStillMixes(t *testing.T) {
	src := "int main() {\n\tint ketQua = 0;\n\tint so_chuoi = 1;\n\treturn ketQua + so_chuoi;\n}\n"
	f := FingerprintOf(src)
	if f.Camel != 1 || f.Snake != 1 {
		t.Fatalf("Camel=%d Snake=%d, want 1 and 1", f.Camel, f.Snake)
	}
	if got := strings.Join(f.Flags(), ","); got != "MIXED_NAMING" {
		t.Errorf("Flags = %q, want MIXED_NAMING", got)
	}
}

func TestFingerprint_TemplateCRLFSameAsLF(t *testing.T) {
	lf := "#define N 100\nusing str=string;\nint main() { return N; }\n"
	crlf := strings.ReplaceAll(lf, "\n", "\r\n")
	a, b := FingerprintOf(lf).Template, FingerprintOf(crlf).Template
	if a == "" || a != b {
		t.Errorf("Template LF=%q CRLF=%q, want equal and non-empty", a, b)
	}
}

func TestFingerprint_TemplateHashChanges(t *testing.T) {
	a := "#define N 100\nint main() { return N; }\n"
	b := "#define N 200\nint main() { return N; }\n"
	fa, fb := FingerprintOf(a), FingerprintOf(b)
	if fa.Template == "" || fb.Template == "" {
		t.Fatalf("expected non-empty templates, got %q and %q", fa.Template, fb.Template)
	}
	if fa.Template == fb.Template {
		t.Errorf("templates should differ when only #define differs: %q", fa.Template)
	}
	plain := "int main() { return 0; }\n"
	if got := FingerprintOf(plain).Template; got != "" {
		t.Errorf("Template = %q, want empty when no define/using/typedef/pragma", got)
	}
}

func TestShape_RenameInvariant(t *testing.T) {
	original := `#include <bits/stdc++.h>
using namespace std;
#define FOR(i,a,b) for (int i = (a); i < (b); ++i)
typedef long long ll;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int n;
    cin >> n;
    vector<ll> a(n);
    FOR(i, 0, n) cin >> a[i];
    ll best = 0, cur = 0;
    FOR(i, 0, n) {
        cur = max(cur + a[i], a[i]);
        best = max(best, cur);
    }
    ll total = 0;
    FOR(i, 0, n) total += a[i];
    if (best <= 0) {
        cout << 0 << endl;
        return 0;
    }
    cout << best << " " << total << endl;
    return 0;
}
`
	renamed := `#include <bits/stdc++.h>
using namespace std;
#define FOR(x,lo,hi) for(int x=lo;x<hi;x++)
typedef long long ll;

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    int cnt;
    cin >> cnt;
    vector<ll> vals(cnt);
    FOR(k, 0, cnt) cin >> vals[k];
    ll bst = 0, cr = 0;
    FOR(k, 0, cnt)
    {
        cr = max(cr + vals[k], vals[k]);
        bst = max(bst, cr);
    }
    ll tot = 0;
    FOR(k, 0, cnt) tot += vals[k];
    if (bst <= 0)
    {
        cout << 0 << endl;
        return 0;
    }
    cout << bst << " " << tot << endl;
    return 0;
}
`
	c := Containment(ShapeOf(original), ShapeOf(renamed))
	if c < 0.95 {
		t.Errorf("Containment = %.3f, want >= 0.95", c)
	}
}

func TestShape_DifferentCode(t *testing.T) {
	c := Containment(ShapeOf(unrelatedA+unrelatedB), ShapeOf(bruteForce))
	if c >= 0.4 {
		t.Errorf("Containment = %.3f, want < 0.4", c)
	}
}

func TestShape_TinyIsZero(t *testing.T) {
	tiny := "#include <bits/stdc++.h>\nusing namespace std;\nint main(){\n}\n"
	if len(ShapeOf(tiny)) >= shapeMinShingles {
		t.Fatalf("fixture not tiny: %d shingles", len(ShapeOf(tiny)))
	}
	if c := Containment(ShapeOf(tiny), ShapeOf(bruteForce)); c != 0 {
		t.Errorf("Containment(tiny, big) = %v, want 0", c)
	}
	if s, l := Overlap(ShapeOf(bruteForce), ShapeOf(tiny)); s != 0 || l != 0 {
		t.Errorf("Overlap(big, tiny) = %v, %v, want 0, 0", s, l)
	}
}

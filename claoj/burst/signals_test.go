package burst

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Submission #191031, from the confirmed AI burst.
const tcStyleSource = `#include <iostream>
#include <utility>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int n;
    unsigned long long k;
    if (!(cin >> n >> k)) return 0;

    char src = 'A', dst = 'C', aux = 'B';
    while (n > 0) {
        unsigned long long half = 1ULL << (n - 1);
        if (k == half) {
            cout << n << ' ' << src << ' ' << dst << '\n';
            break;
        } else if (k < half) {
            swap(dst, aux);
            --n;
        } else {
            k -= half;
            swap(src, aux);
            --n;
        }
    }
    return 0;
}
`

// A typical human competitive-programming template.
const humanSource = "#include <bits/stdc++.h>\n#define ll long long\n#define FOR(i,a,b) for(int i=a;i<=b;i++)\nusing namespace std;\nint n,a[100005];\nint main(){\n\tios_base::sync_with_stdio(0);cin.tie(0);\n\tfreopen(\"a.inp\",\"r\",stdin);\n\tcin>>n;\n\tFOR(i,1,n) cin>>a[i];\n\tll s=0;\n\tfor(int i=1;i<=n;i++) s+=a[i];\n\tcout<<s<<endl;\n}\n"

func TestAIFingerprint(t *testing.T) {
	require.True(t, AIFingerprint(tcStyleSource))
	require.True(t, AIFingerprint(strings.ReplaceAll(tcStyleSource, "\n", "\r\n")), "CRLF sources score the same")
	require.False(t, AIFingerprint(humanSource))

	// The input guard alone no longer decides: macros and tabs outweigh it.
	guarded := strings.Replace(humanSource, "cin>>n;", "if(!(cin>>n)) return 0;", 1)
	require.False(t, AIFingerprint(guarded))

	python := "import sys\nn = int(input())\nif n:\n    print(n)\n"
	require.False(t, AIFingerprint(python), "markers are C++-only")
}

func TestCascadeIndent(t *testing.T) {
	cascade := "int main() {\n    int n;\n        cin >> n;\n            return 0;\n                x;\n                    y;\n                        z;\n"
	require.True(t, CascadeIndent(cascade))

	flat := "int main() {\nint n;\ncin >> n;\nreturn 0;\n}\nint x;\n"
	require.False(t, CascadeIndent(flat))

	require.False(t, CascadeIndent("a\n    b\n        c\n"), "fewer than six non-blank lines")
}

func TestIsBlankTemplate(t *testing.T) {
	tpl := "int main() {\n    return 0;\n}\n"
	require.True(t, IsBlankTemplate("\n"+tpl+"  \n", tpl))
	require.False(t, IsBlankTemplate(tpl+"// changed\n", tpl))
}

func TestScoreOf_Order(t *testing.T) {
	tc := ScoreOf(Signals{FingerprintShare: 0.9, LifetimeShare: 0.9, HardnessJump: true})
	homework := ScoreOf(Signals{FingerprintShare: 0, LifetimeShare: 0.9, CascadeIndent: 1})
	require.Greater(t, tc, homework)
}

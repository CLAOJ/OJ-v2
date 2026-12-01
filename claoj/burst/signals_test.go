package burst

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const tcStyleSource = `#include <iostream>
#include <vector>
#include <algorithm>
using namespace std;

int main() {
    int n;
    if (!(cin >> n)) return 0;
    vector<int> a(n);
    for (int i = 0; i < n; i++) cin >> a[i];
    sort(a.begin(), a.end());
    cout << a[0] << "\n";
    return 0;
}
`

func TestAIFingerprint(t *testing.T) {
	require.True(t, AIFingerprint(tcStyleSource))

	macro := `#include <bits/stdc++.h>
using namespace std;
int main() {
    int n;
    if (!(cin >> n)) return 0;
    cout << n << "\n";
}`
	require.False(t, AIFingerprint(macro), "the macro template is the archive user's style")

	python := "import sys\nn = int(input())\nif n:\n    print(n)\n"
	require.False(t, AIFingerprint(python))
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

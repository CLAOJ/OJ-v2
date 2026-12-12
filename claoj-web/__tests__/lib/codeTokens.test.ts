import { dedentBeforeClose, newlineAt, tokenize } from '@/lib/codeTokens';

const join = (src: string, lang: string) => tokenize(src, lang).map(t => t.text).join('');

test('tokens join back into the exact source, whatever the language', () => {
    const samples: [string, string][] = [
        ['CPP17', '#include <bits/stdc++.h>\nusing namespace std;\n/* block\n comment */ int main() { long long x = 1\'000\'000LL; cout << "a\\"b" << \'c\'; // tail\n}\n'],
        ['CPP17', 'int a = 1; /* never closed\nstill comment'],
        ['PY3', 'def f(x):\n    """doc\n    string"""\n    return x * 2  # twice\nprint(f(3), \'ok\')\n'],
        ['PAS', 'program P;\nvar n: longint;\n{ comment }\nbegin\n  readln(n); (* other *)\n  writeln(\'it\'\'s\', n);\nend.\n'],
        ['JAVA8', 'public class Main { public static void main(String[] a) { System.out.println(1.5e3); } }'],
        ['TEXT', 'anything at all { ( "'],
        ['CPP17', ''],
        ['CPP17', '"unterminated\nnext line'],
    ];
    for (const [lang, src] of samples) expect(join(src, lang)).toBe(src);
});

test('C++ keywords, strings, comments, numbers and the preprocessor get their own colours', () => {
    const kinds = Object.fromEntries(
        tokenize('#include <cstdio>\nint main() { return 42; } // done\n"s"', 'CPP17')
            .filter(t => t.kind)
            .map(t => [t.text.trim(), t.kind])
    );
    expect(kinds['#include <cstdio>']).toBe('pre');
    expect(kinds.int).toBe('kw');
    expect(kinds.main).toBe('fn');
    expect(kinds.return).toBe('ctl');
    expect(kinds['42']).toBe('num');
    expect(kinds['// done']).toBe('com');
    expect(kinds['"s"']).toBe('str');
});

test('Pascal keywords match in any case', () => {
    const kinds = tokenize('BEGIN WriteLn(1) End.', 'PAS').filter(t => t.kind).map(t => t.kind);
    expect(kinds).toEqual(['kw', 'fn', 'num', 'kw']);
});

test('Enter keeps the indent and adds a level after an opening bracket', () => {
    expect(newlineAt('    x = 1;', 10, 'CPP17')).toEqual({ text: '\n    ', caret: 5 });
    expect(newlineAt('int main() {', 12, 'CPP17')).toEqual({ text: '\n    ', caret: 5 });
    expect(newlineAt('for i in a:', 11, 'PY3')).toEqual({ text: '\n    ', caret: 5 });
    expect(newlineAt('begin', 5, 'PAS')).toEqual({ text: '\n    ', caret: 5 });
    expect(newlineAt('x:', 2, 'CPP17')).toEqual({ text: '\n', caret: 1 });
});

test('Enter between braces puts the closing one on its own line', () => {
    expect(newlineAt('  if (a) {}', 10, 'CPP17')).toEqual({ text: '\n      \n  ', caret: 7 });
});

test('typing } on a blank indented line steps back one level', () => {
    expect(dedentBeforeClose('{\n        ', 10)).toBe(4);
    expect(dedentBeforeClose('{\n  ', 4)).toBe(2);
    expect(dedentBeforeClose('{\n\t\t', 4)).toBe(1);
    expect(dedentBeforeClose('{\n    x', 7)).toBe(0);
    expect(dedentBeforeClose('{\n', 2)).toBe(0);
});

import { carryOver, languagesFor, otherOptions, parseArgs, setOption, FIELDS } from '@/lib/graderArgs';

describe('setOption', () => {
    it('gives back the saved text, byte for byte, once nothing differs', () => {
        const saved = '{"type" : "testlib",  "lang":"CPP17", "flags":["-O3"]}';
        const changed = setOption(saved, 'lang', 'CPP20', saved, 'CPP17');
        expect(JSON.parse(changed)).toEqual({ type: 'testlib', lang: 'CPP20', flags: ['-O3'] });
        expect(setOption(changed, 'lang', 'CPP17', saved, 'CPP17')).toBe(saved);
    });
    it('leaves a default out that was not saved', () => {
        expect(setOption('', 'precision', 6, '', 6)).toBe('');
        expect(setOption('{"precision":3}', 'precision', 6, '', 6)).toBe('');
        expect(setOption('{"precision":3}', 'precision', 6, '{"precision":3}', 6)).toBe('{"precision":6}');
    });
    it('takes an option out', () => expect(setOption('{"precision":3}', 'precision', undefined, '{"precision":4}', 6)).toBe(''));
    it('changes nothing in text that is not valid', () => expect(setOption('{"lang":', 'lang', 'C', '', 'CPP17')).toBe('{"lang":'));
});

it('reads only objects', () => {
    expect(parseArgs(' ')).toEqual({});
    expect(parseArgs('null')).toEqual({});
    for (const text of ['[1]', '"a"', '3', '{"a":']) expect(parseArgs(text)).toBeNull();
});

it('carries over what the next type takes too', () => {
    expect(carryOver('{"precision":3,"error_mode":"absolute"}', 'floatsabs')).toBe('{"precision":3}');
    expect(carryOver('{"precision":3}', 'standard')).toBe('');
});

it('names the options without a field', () => {
    expect(otherOptions({ lang: 'C', flags: [] }, FIELDS.bridged)).toEqual(['flags']);
    expect(otherOptions({ lang: 'C' })).toEqual(['lang']);
});

it('offers the languages that fit the file', () => {
    const languages = [{ key: 'CPP17', name: '', extensions: ['.cpp'] }, { key: 'PAS', name: '', extensions: ['.pas'] }, { key: 'PY3', name: '', extensions: ['.py'], interactor_only: true }];
    const keys = (file: string, interactor = false) => languagesFor(file, languages, interactor).map(l => l.key);
    expect(keys('a.PAS')).toEqual(['PAS']);
    expect(keys('')).toEqual(['CPP17', 'PAS']);
    expect(keys('a.py', true)).toEqual(['PY3']);
});

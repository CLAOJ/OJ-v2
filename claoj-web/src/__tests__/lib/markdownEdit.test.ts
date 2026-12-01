import { insertText, prefixLines, wrapCodeBlock, wrapSelection } from '@/lib/markdownEdit';

describe('markdownEdit', () => {
    it('wraps the selection and keeps it selected', () => {
        expect(wrapSelection('a bc d', 2, 4, '**', '**', 'bold')).toEqual({ value: 'a **bc** d', start: 4, end: 6 });
    });

    it('wraps a placeholder when nothing is selected', () => {
        const e = wrapSelection('ab', 1, 1, '`', '`', 'code');
        expect(e.value).toBe('a`code`b');
        expect(e.value.slice(e.start, e.end)).toBe('code');
    });

    it('prefixes every touched line', () => {
        expect(prefixLines('x\none\ntwo\ny', 4, 8, '> ').value).toBe('x\n> one\n> two\ny');
        expect(prefixLines('a\nb', 0, 3, i => `${i + 1}. `).value).toBe('1. a\n2. b');
        expect(prefixLines('', 0, 0, '- ').value).toBe('- ');
    });

    it('inserts text at the cursor', () => {
        expect(insertText('ab', 1, 1, 'X')).toEqual({ value: 'aXb', start: 2, end: 2 });
    });

    it('puts a code fence on its own lines', () => {
        const mid = wrapCodeBlock('see x here', 4, 5, 'cpp', 'code');
        expect(mid.value).toBe('see \n```cpp\nx\n```\n here');
        expect(mid.value.slice(mid.start, mid.end)).toBe('x');
        expect(wrapCodeBlock('', 0, 0, 'cpp', 'code').value).toBe('```cpp\ncode\n```');
        expect(wrapCodeBlock('a\n\nb', 2, 2, 'cpp', 'code').value).toBe('a\n```cpp\ncode\n```\nb');
    });
});

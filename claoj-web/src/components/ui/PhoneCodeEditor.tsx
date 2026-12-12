'use client';

// The code editor for touch screens. Monaco does not support mobile browsers
// (typing through a phone keyboard drops and doubles characters), so phones
// get a native textarea, which every keyboard and IME handles, with the
// highlighted source drawn underneath it in the same font. While it has focus
// a row of the symbols phone keyboards bury (braces, semicolons, < >) sits on
// top of the keyboard.

import { useEffect, useMemo, useRef, useState, type CSSProperties } from 'react';
import { useTheme } from 'next-themes';
import { useTranslations } from 'next-intl';
import { ChevronLeft, ChevronRight, Undo2 } from 'lucide-react';
import { cn } from '@/lib/utils';
import { INDENT, dedentBeforeClose, newlineAt, tokenize, type TokenKind } from '@/lib/codeTokens';

interface PhoneCodeEditorProps {
    value: string;
    onChange: (value: string) => void;
    language?: string;
}

// VS Code's Dark+ and Light+ colours, the same ones Monaco shows on desktop.
const COLORS: Record<'dark' | 'light', Record<TokenKind, string>> = {
    dark: { kw: '#569cd6', ctl: '#c586c0', ty: '#4ec9b0', str: '#ce9178', num: '#b5cea8', com: '#6a9955', pre: '#c586c0', fn: '#dcdcaa' },
    light: { kw: '#0000ff', ctl: '#af00db', ty: '#267f99', str: '#a31515', num: '#098658', com: '#008000', pre: '#af00db', fn: '#795e26' },
};

// Both layers must lay text out identically or the caret drifts off the glyphs.
const TEXT: CSSProperties = {
    fontFamily: 'var(--font-mono)',
    fontSize: 14,
    lineHeight: '21px',
    tabSize: 4,
    letterSpacing: 'normal',
    fontVariantLigatures: 'none',
    whiteSpace: 'pre',
    overflowWrap: 'normal',
    wordBreak: 'normal',
    padding: '12px 16px 12px 8px',
};

const KEYS: { label: string; text: string; aria?: string }[] = [
    { label: '⇥', text: INDENT, aria: 'Tab' },
    ...'{ } ( ) [ ] ; < > = + - * / % & | ! " \' # : , . _'.split(' ').map(k => ({ label: k, text: k })),
];

// Pixels between the bottom of the layout viewport and the top of the phone
// keyboard, so the symbol row can sit right on the keyboard.
function useKeyboardInset(active: boolean) {
    const [inset, setInset] = useState(0);
    useEffect(() => {
        const vv = window.visualViewport;
        if (!active || !vv) return;
        const update = () => setInset(Math.max(0, window.innerHeight - vv.height - vv.offsetTop));
        update();
        vv.addEventListener('resize', update);
        vv.addEventListener('scroll', update);
        return () => {
            vv.removeEventListener('resize', update);
            vv.removeEventListener('scroll', update);
        };
    }, [active]);
    return inset;
}

export default function PhoneCodeEditor({ value, onChange, language = 'CPP17' }: PhoneCodeEditorProps) {
    const t = useTranslations('Problems.phoneEditor');
    const { resolvedTheme } = useTheme();
    const dark = resolvedTheme !== 'light';
    const palette = COLORS[dark ? 'dark' : 'light'];
    const ta = useRef<HTMLTextAreaElement>(null);
    const ownEdit = useRef(false);
    const [focused, setFocused] = useState(false);
    const inset = useKeyboardInset(focused);

    const tokens = useMemo(() => tokenize(value, language), [value, language]);
    const lineCount = useMemo(() => value.split('\n').length, [value]);

    // Insert through the browser's editing command so the phone's own undo
    // keeps working; setRangeText is the fallback where it is refused.
    const insert = (text: string, caretFromStart = text.length, removeBefore = 0) => {
        const el = ta.current;
        if (!el) return;
        el.focus();
        const start = el.selectionStart - removeBefore;
        const end = el.selectionEnd;
        if (removeBefore) el.setSelectionRange(start, end);
        ownEdit.current = true;
        let ok = false;
        try { ok = document.execCommand('insertText', false, text); } catch { /* unsupported */ }
        ownEdit.current = false;
        if (!ok) {
            el.setRangeText(text, start, end, 'end');
            el.dispatchEvent(new Event('input', { bubbles: true }));
        }
        const caret = start + caretFromStart;
        el.setSelectionRange(caret, caret);
    };

    const enter = () => {
        const el = ta.current;
        if (!el) return;
        const nl = newlineAt(el.value, el.selectionStart, language);
        insert(nl.text, nl.caret);
    };

    // Phone keyboards often send Enter and symbols with no usable keydown, so
    // auto-indent also listens on beforeinput. The edit runs after the event,
    // since browsers refuse an editing command while one is being dispatched.
    useEffect(() => {
        const el = ta.current;
        if (!el) return;
        const onBeforeInput = (e: InputEvent) => {
            if (ownEdit.current || !e.cancelable) return;
            if (e.inputType === 'insertLineBreak' || e.inputType === 'insertParagraph') {
                e.preventDefault();
                setTimeout(enter, 0);
            } else if (e.inputType === 'insertText' && e.data === '}' && el.selectionStart === el.selectionEnd) {
                if (!dedentBeforeClose(el.value, el.selectionStart)) return;
                e.preventDefault();
                setTimeout(() => typeSymbol('}'), 0);
            }
        };
        el.addEventListener('beforeinput', onBeforeInput);
        return () => el.removeEventListener('beforeinput', onBeforeInput);
    });

    const onKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
        if (e.nativeEvent.isComposing || e.altKey || e.ctrlKey || e.metaKey) return;
        if (e.key === 'Tab' && !e.shiftKey) {
            e.preventDefault();
            insert(INDENT);
        } else if (e.key === 'Enter') {
            e.preventDefault();
            enter();
        } else if (e.key === '}') {
            // Keyboards that report the key are handled here, at once; the
            // beforeinput path above is for those that do not.
            e.preventDefault();
            typeSymbol('}');
        }
    };

    // A symbol from the row behaves like the same key typed: } steps back.
    const typeSymbol = (text: string) => {
        const el = ta.current;
        if (text === '}' && el && el.selectionStart === el.selectionEnd) {
            insert('}', 1, dedentBeforeClose(el.value, el.selectionStart));
        } else {
            insert(text);
        }
    };

    const moveCaret = (delta: number) => {
        const el = ta.current;
        if (!el) return;
        el.focus();
        const pos = Math.min(el.value.length, Math.max(0, (delta < 0 ? el.selectionStart : el.selectionEnd) + delta));
        el.setSelectionRange(pos, pos);
    };

    // The symbol row must not take focus, or the keyboard would close.
    const keep = (e: React.PointerEvent | React.MouseEvent) => e.preventDefault();
    const keyCls = 'inline-grid h-9 min-w-9 shrink-0 place-items-center rounded-md px-2 font-mono text-[15px] font-medium active:bg-primary active:text-primary-foreground';

    // A trailing newline has no line box of its own in a <pre>; the space
    // gives it one so the last empty line is as tall as the textarea's.
    const tail = value === '' || value.endsWith('\n') ? ' ' : '';

    return (
        <div className={cn('relative h-full', dark ? 'bg-[#1e1e1e] text-[#d4d4d4]' : 'bg-white text-[#1f1f1f]')}>
            <div className="h-full overflow-auto overscroll-contain">
                <div className="relative flex min-h-full w-max min-w-full">
                    <div
                        aria-hidden
                        className={cn(
                            'sticky left-0 z-10 shrink-0 select-none text-right',
                            dark ? 'bg-[#1e1e1e] text-[#6e7681]' : 'bg-white text-[#9aa4ad]'
                        )}
                        style={{ ...TEXT, padding: '12px 4px 12px 10px', minWidth: `${String(lineCount).length + 2}ch` }}
                    >
                        {Array.from({ length: lineCount }, (_, i) => i + 1).join('\n')}
                    </div>
                    <div className="relative grow">
                        <pre aria-hidden className="m-0 min-h-full bg-transparent" style={TEXT}>
                            {tokens.map((tok, i) => tok.kind
                                ? <span key={i} style={{ color: palette[tok.kind], fontStyle: tok.kind === 'com' ? 'italic' : undefined }}>{tok.text}</span>
                                : tok.text)}
                            {tail}
                        </pre>
                        <textarea
                            ref={ta}
                            value={value}
                            onChange={(e) => onChange(e.target.value)}
                            onKeyDown={onKeyDown}
                            onFocus={() => setFocused(true)}
                            onBlur={() => setFocused(false)}
                            wrap="off"
                            spellCheck={false}
                            autoCapitalize="off"
                            autoCorrect="off"
                            autoComplete="off"
                            data-gramm="false"
                            aria-label={t('label')}
                            className={cn(
                                'absolute inset-0 h-full w-full resize-none overflow-hidden border-0 bg-transparent text-transparent outline-none',
                                dark ? 'caret-white selection:bg-[#264f78]' : 'caret-black selection:bg-[#add6ff]'
                            )}
                            style={{ ...TEXT, WebkitTextFillColor: 'transparent' }}
                        />
                    </div>
                </div>
            </div>

            {focused && (
                <div
                    role="toolbar"
                    aria-label={t('symbols')}
                    onPointerDown={keep}
                    onMouseDown={keep}
                    className="fixed inset-x-0 z-[60] flex items-center gap-0.5 overflow-x-auto border-t bg-card px-1 py-1 text-foreground shadow-[0_-2px_8px_rgb(0_0_0/0.15)] [scrollbar-width:none]"
                    style={{ bottom: inset }}
                >
                    <button type="button" className={keyCls} aria-label={t('undo')} onClick={() => { ta.current?.focus(); document.execCommand('undo'); }}>
                        <Undo2 size={16} />
                    </button>
                    <button type="button" className={keyCls} aria-label={t('left')} onClick={() => moveCaret(-1)}>
                        <ChevronLeft size={18} />
                    </button>
                    <button type="button" className={keyCls} aria-label={t('right')} onClick={() => moveCaret(1)}>
                        <ChevronRight size={18} />
                    </button>
                    <span className="mx-0.5 h-5 w-px shrink-0 bg-border" />
                    {KEYS.map(k => (
                        <button key={k.label} type="button" className={keyCls} aria-label={k.aria} onClick={() => typeSymbol(k.text)}>
                            {k.label}
                        </button>
                    ))}
                </div>
            )}
        </div>
    );
}

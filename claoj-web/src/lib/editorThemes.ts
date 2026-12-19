import type { editor } from 'monaco-editor';

// Colours for the code editor themes a profile can pick ("Code editor theme").
// v1 named them after Ace's themes and stored the Ace key, so the keys match
// ACE_THEMES in profileChoices. Monaco has no copies of them, so each one is
// redrawn from its colours: background, text, current line, selection, and the
// comment / keyword / string / number / type / function colours. Both the
// desktop (Monaco) and the phone editor draw from these.

export interface EditorPalette {
    dark: boolean;
    bg: string;
    fg: string;
    line: string;
    sel: string;
    com: string;
    kw: string;
    str: string;
    num: string;
    ty: string;
    fn: string;
    /** Bold keywords (github: its keywords are plain black, only the weight marks them). */
    bold?: boolean;
}

const p = (
    dark: boolean, bg: string, fg: string, line: string, sel: string,
    com: string, kw: string, str: string, num: string, ty: string, fn: string, bold?: boolean,
): EditorPalette => ({ dark, bg, fg, line, sel, com, kw, str, num, ty, fn, bold });

//                               dark   bg        fg        line      selection comment   keyword   string    number    type      function
export const EDITOR_PALETTES: Record<string, EditorPalette> = {
    ambiance:                p(true,  '202020', 'e6e1dc', '2a2a2a', '3d3d3d', '555555', 'cda869', '8f9d6a', '78cf8a', '9b859d', 'dad085'),
    chaos:                   p(true,  '161616', 'e6e1dc', '2a2a2a', '494836', '555555', '00698f', '58c554', 'ff9900', '00698f', '00aeef'),
    chrome:                  p(false, 'ffffff', '000000', 'ededed', 'b5d5ff', '236e24', '0000ff', '1a1aa6', '0000cd', '0000ff', '3c4c72'),
    clouds:                  p(false, 'ffffff', '000000', 'fffbd1', 'bdd5fc', 'bcc8ba', 'af956f', '5d90cd', '46a609', 'c52727', 'c52727'),
    clouds_midnight:         p(true,  '191919', '929292', '232323', '3a3a3a', '3c403b', '927c5d', '5d90cd', '46a609', 'e92e2e', 'e92e2e'),
    cobalt:                  p(true,  '002240', 'ffffff', '00162a', 'b36539', '0088ff', 'ff9d00', '3ad900', 'ff628c', 'ffee80', 'ffb054'),
    crimson_editor:          p(false, 'ffffff', '404040', 'f0f0f0', 'b5d5ff', '4c886b', '0000ff', '800080', 'c00000', '800000', '0000a2'),
    dawn:                    p(false, 'f9f9f9', '080808', 'e5edf6', 'c3d2fd', '5a525f', '794938', '0b6125', '811f24', 'a71d5d', '693a17'),
    dreamweaver:             p(false, 'ffffff', '000000', 'f0f0f0', 'b5d5ff', '888888', '0000ff', 'cc0000', '0000cd', '009999', '0000a2'),
    eclipse:                 p(false, 'ffffff', '000000', 'e8f2fe', 'b5d5ff', '3f7f5f', '7f0055', '2a00ff', '000000', '7f0055', '000000'),
    github:                  p(false, 'ffffff', '000000', 'ffffcc', 'b5d5ff', '999988', '000000', 'dd1144', '009999', '445588', '990000', true),
    idle_fingers:            p(true,  '323232', 'ffffff', '3a3b3c', '5a647e', 'bc9458', 'cc7833', 'a5c261', '6c99bb', 'ffc66d', 'ffc66d'),
    katzenmilch:             p(false, 'f3f2f3', '0f0009', 'e8e5ec', 'c3b5d4', '8c9596', '674aa8', '5a5f9b', '7d5f8a', '7c4d93', '2a4b8d'),
    kr_theme:                p(true,  '0b0a09', 'fcffe0', '1b1a19', '4b4a49', '706d5b', '949c8b', 'a4a1b5', 'ffffaa', 'ffee80', '9fc28a'),
    kuroir:                  p(false, 'e8e9e8', '363636', 'e0e6b3', 'eecb7b', '949494', '005273', 'a54776', 'cd0000', '417e00', '417e00'),
    merbivore:               p(true,  '161616', 'e6e1dc', '333435', '454545', 'ad2ea4', 'fc6f09', '8ec65f', '58c554', 'fc6f09', '1edafb'),
    merbivore_soft:          p(true,  '1c1c1c', 'e6e1dc', '333435', '494949', 'ac4bb8', 'fc803a', '8ec65f', '7fc578', 'fc803a', '68c1d8'),
    mono_industrial:         p(true,  '222c28', 'ffffff', '2b3631', '6a6b5e', '666c68', 'a39e64', 'c23b00', 'e98800', 'c23b00', '588e60'),
    monokai:                 p(true,  '272822', 'f8f8f2', '3e3d32', '49483e', '75715e', 'f92672', 'e6db74', 'ae81ff', '66d9ef', 'a6e22e'),
    pastel_on_dark:          p(true,  '2c2828', '8f938f', '353030', '4d4d4d', 'a6c6ff', '757ad8', '66a968', 'f4fa9a', 'aeb2f8', 'c1c144'),
    solarized_dark:          p(true,  '002b36', '93a1a1', '073642', '274642', '657b83', '859900', '2aa198', 'd33682', 'b58900', '268bd2'),
    solarized_light:         p(false, 'fdf6e3', '586e75', 'eee8d5', 'e0dac5', '93a1a1', '859900', '2aa198', 'd33682', 'b58900', '268bd2'),
    terminal:                p(true,  '000000', 'dedede', '1a1a1a', '333333', 'ff4500', 'ff6347', 'adff2f', '87ceeb', 'ff6347', 'ffa500'),
    textmate:                p(false, 'ffffff', '000000', 'efefef', 'b5d5ff', '4c886b', '0000ff', '036a07', '0000cd', '0000ff', '0000a2'),
    tomorrow:                p(false, 'ffffff', '4d4d4c', 'efefef', 'd6d6d6', '8e908c', '8959a8', '718c00', 'f5871f', 'c99e00', '4271ae'),
    tomorrow_night:          p(true,  '1d1f21', 'c5c8c6', '282a2e', '373b41', '969896', 'b294bb', 'b5bd68', 'de935f', 'f0c674', '81a2be'),
    tomorrow_night_blue:     p(true,  '002451', 'ffffff', '00346e', '003f8e', '7285b7', 'ebbbff', 'd1f1a9', 'ffc58f', 'ffeead', 'bbdaff'),
    tomorrow_night_bright:   p(true,  '000000', 'dedede', '2a2a2a', '424242', '969896', 'c397d8', 'b9ca4a', 'e78c45', 'e7c547', '7aa6da'),
    tomorrow_night_eighties: p(true,  '2d2d2d', 'cccccc', '393939', '515151', '999999', 'cc99cc', '99cc99', 'f99157', 'ffcc66', '6699cc'),
    twilight:                p(true,  '141414', 'f8f8f8', '1b1b1b', '3b3d3f', '5f5a60', 'cda869', '8f9d6a', 'cf6a4c', 'f9ee98', 'dad085'),
    vibrant_ink:             p(true,  '0f0f0f', 'ffffff', '333333', '6699cc', '9933cc', 'ff6600', '66ff00', '99cc99', 'ffcc00', 'ffcc00'),
    xcode:                   p(false, 'ffffff', '000000', 'e8f2ff', 'b5d5ff', '008e00', 'c800a4', 'df0002', '3a00dc', 'c800a4', '450084'),
};

/** A saved key this site can draw, else "auto" (follow the site theme). */
export function knownEditorTheme(key: string | null | undefined): string {
    return key && EDITOR_PALETTES[key] ? key : 'auto';
}

/** Monaco's name for a theme key: "claoj-tomorrow-night". */
export function monacoThemeName(key: string): string {
    return `claoj-${key.replace(/_/g, '-')}`;
}

export function monacoThemeData(pal: EditorPalette): editor.IStandaloneThemeData {
    return {
        base: pal.dark ? 'vs-dark' : 'vs',
        inherit: true,
        rules: [
            { token: '', foreground: pal.fg, background: pal.bg },
            { token: 'comment', foreground: pal.com, fontStyle: 'italic' },
            { token: 'keyword', foreground: pal.kw, fontStyle: pal.bold ? 'bold' : '' },
            { token: 'string', foreground: pal.str },
            { token: 'number', foreground: pal.num },
            { token: 'type', foreground: pal.ty },
            { token: 'identifier', foreground: pal.fg },
            { token: 'delimiter', foreground: pal.fg },
            { token: 'operator', foreground: pal.fg },
        ],
        colors: {
            'editor.background': `#${pal.bg}`,
            'editor.foreground': `#${pal.fg}`,
            'editorGutter.background': `#${pal.bg}`,
            'editor.lineHighlightBackground': `#${pal.line}`,
            'editor.lineHighlightBorder': `#${pal.line}`,
            'editor.selectionBackground': `#${pal.sel}`,
            'editorCursor.foreground': `#${pal.fg}`,
            'editorLineNumber.foreground': `#${pal.com}`,
            'editorLineNumber.activeForeground': `#${pal.fg}`,
        },
    };
}

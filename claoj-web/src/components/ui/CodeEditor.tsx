'use client';

import { useTranslations } from 'next-intl';
import Editor, { type Monaco } from '@monaco-editor/react';
import { useEditorTheme } from '@/hooks/useEditorTheme';
import { EDITOR_PALETTES, monacoThemeData, monacoThemeName } from '@/lib/editorThemes';
import { resolveLanguage } from '@/lib/codeLanguage';
import { TOUCH_QUERY, useMediaQuery } from '@/hooks/useMediaQuery';
import PhoneCodeEditor from '@/components/ui/PhoneCodeEditor';

// Monaco has one theme registry per page; registering the same names again on
// the next editor's mount just overwrites them.
function defineThemes(monaco: Monaco) {
    for (const [key, pal] of Object.entries(EDITOR_PALETTES)) {
        monaco.editor.defineTheme(monacoThemeName(key), monacoThemeData(pal));
    }
}

interface CodeEditorProps {
    // Change the component key when loading a different document. Monaco
    // owns live edits so a delayed React render cannot replay older text.
    value: string;
    onChange: (value: string | undefined) => void;
    language?: string;
}

export default function CodeEditor({ value, onChange, language = 'cpp' }: CodeEditorProps) {
    const t = useTranslations('Common');
    // The profile's editor theme; "auto" follows the site theme.
    const { theme, dark } = useEditorTheme();
    const resolved = resolveLanguage(language);
    // Monaco does not support mobile browsers: on a touch screen it drops and
    // doubles what the phone keyboard types. Touch screens get a textarea-based
    // editor instead. Until the device is known, show an empty editor surface.
    const touch = useMediaQuery(TOUCH_QUERY);

    if (touch === null) return <div className="h-full bg-card" />;
    if (touch) return <PhoneCodeEditor value={value} onChange={onChange} language={language} />;

    return (
        <div className="h-full bg-card">
            <Editor
                height="100%"
                loading={t('loading')}
                // Controlled `language`, not `defaultLanguage` (which only applies
                // on mount); the prop is a DMOJ key like CPP17, so map it first.
                language={resolved === 'text' ? 'plaintext' : resolved}
                beforeMount={defineThemes}
                theme={theme === 'auto' ? (dark ? 'vs-dark' : 'light') : monacoThemeName(theme)}
                defaultValue={value}
                onChange={onChange}
                options={{
                    fontSize: 14,
                    fontFamily: 'var(--font-mono)',
                    minimap: { enabled: false },
                    scrollBeyondLastLine: false,
                    automaticLayout: true,
                    padding: { top: 16, bottom: 16 },
                }}
            />
        </div>
    );
}

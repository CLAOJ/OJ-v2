'use client';

import { useTranslations } from 'next-intl';
import { useRef, useState, type ClipboardEvent, type DragEvent, type ReactNode } from 'react';
import { ImagePlus, Images, X } from 'lucide-react';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';
import MathRenderer from '@/components/ui/MathRenderer';
import { Button } from '@/components/ui/Button';
import { FieldError, errorProps } from '@/components/admin/FormErrorList';
import { MyImagesDialog } from '@/components/common/MyImagesDialog';
import { apiErrorMessage } from '@/lib/api';
import { IMAGE_TYPES, MAX_IMAGE_BYTES, imageMarkdown, imagesOf, uploadImage } from '@/lib/imageUpload';
import { emptyStatement, joinStatement, parseStatement, type StatementExample, type StatementParts, type StatementSubtask } from '@/lib/statement';

type Mode = 'fields' | 'markdown';

interface StatementEditorProps {
    value: string;
    onChange: (value: string) => void;
    /** A PDF is a whole statement: the text may then stay empty. */
    hasPdf?: boolean;
    /** Full-markup problems are always edited as Markdown. */
    markdownOnly?: boolean;
    error?: string;
}

const fieldClass = 'w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base';

/** What one opening of a statement leaves behind: the boxes, the mode, and what the setter is told. */
interface Opened {
    mode: Mode;
    parts: StatementParts;
    /** The whole text: what the Markdown box shows and what the preview shows. */
    text: string;
    /** True when the old heading names, not the standard ones, did the split. */
    legacy: boolean;
    /** True when the text could not be split and stays in the Markdown box. */
    fallback: boolean;
    /** The free-text Subtask box is only for a statement loaded with one. */
    subtaskText: boolean;
}

/** The boxes as the active mode, with the text they belong to. */
const fieldsState = (parts: StatementParts, text: string, legacy: boolean): Opened => ({
    mode: 'fields',
    parts,
    text,
    legacy,
    fallback: false,
    subtaskText: parts.subtaskText.trim() !== '',
});

const openStatement = (value: string, markdownOnly: boolean): Opened => {
    if (markdownOnly) {
        return { mode: 'markdown', parts: emptyStatement(), text: value, legacy: false, fallback: false, subtaskText: false };
    }
    // A new problem starts with one empty example to fill in.
    if (value.trim() === '') {
        return fieldsState({ ...emptyStatement(), examples: [{ input: '', output: '', note: '' }] }, '', false);
    }
    const split = parseStatement(value);
    if (split === null) {
        return { mode: 'markdown', parts: emptyStatement(), text: value, legacy: false, fallback: true, subtaskText: false };
    }
    return fieldsState(split.parts, value, !split.standard);
};

/** One labelled box. The label goes with the box so no input is ever unlabelled. */
function Box({ id, label, value, onValue, ariaLabel, minHeight, mono, required, describedBy, error }: {
    id: string;
    label?: string;
    value: string;
    onValue: (value: string) => void;
    ariaLabel?: string;
    minHeight?: string;
    mono?: boolean;
    required?: boolean;
    /** The id and the text of the message that belongs to this box. */
    describedBy?: string;
    error?: string;
}) {
    return (
        <div className="min-w-0">
            {label && (
                <label htmlFor={id} className="text-sm font-medium text-muted-foreground block mb-2">
                    {label}
                </label>
            )}
            <textarea
                id={id}
                value={value}
                aria-label={ariaLabel}
                required={required}
                {...(describedBy && errorProps(describedBy, error))}
                // Sample input and output are shown as plain text: no image there.
                data-no-image={mono || undefined}
                onChange={(e) => onValue(e.target.value)}
                className={cn(fieldClass, minHeight ?? 'min-h-[96px]', 'resize-y', mono && 'font-mono text-base sm:text-sm')}
            />
        </div>
    );
}

/** One row of a repeated part: a numbered title, the boxes, and the button that takes it away. */
function Row({ title, removeLabel, onRemove, children }: {
    title: string;
    removeLabel: string;
    onRemove: () => void;
    children: ReactNode;
}) {
    return (
        <div className="rounded-md border p-4 space-y-3 min-w-0">
            <div className="flex items-center justify-between gap-3">
                <span className="text-sm font-medium text-muted-foreground">{title}</span>
                <button
                    type="button"
                    aria-label={removeLabel}
                    title={removeLabel}
                    onClick={onRemove}
                    className="-mr-2 inline-flex size-9 max-sm:size-10 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                    <X size={16} />
                </button>
            </div>
            {children}
        </div>
    );
}

/** One cell of a subtask row. */
function Cell({ label, value, onValue }: { label: string; value: string; onValue: (value: string) => void }) {
    return (
        <label className="block text-sm text-muted-foreground min-w-0">
            <span className="block mb-1">{label}</span>
            <input type="text" value={value} onChange={(e) => onValue(e.target.value)} className={fieldClass} />
        </label>
    );
}

export function StatementEditor({ value, onChange, hasPdf, markdownOnly, error }: StatementEditorProps) {
    const t = useTranslations('Admin.problemForm');
    const [opened, setOpened] = useState(() => openStatement(value, !!markdownOnly));
    const [preview, setPreview] = useState(false);
    const [source, setSource] = useState(value);
    // The text this editor sent upwards; any other text came from outside it.
    const [lastSent, setLastSent] = useState<string | null>(null);

    // Data that arrives after the mount — a refetch, a late load — is read again.
    if (value !== source && value !== lastSent) {
        setOpened(openStatement(value, !!markdownOnly));
        setSource(value);
    }

    /** One edit of a box: the text is written only when the setter edits. */
    const edit = (change: (parts: StatementParts) => StatementParts) => {
        const parts = change(opened.parts);
        const text = joinStatement(parts);
        setLastSent(text);
        setSource(text);
        setOpened((prev) => ({ ...prev, parts, text }));
        onChange(text);
    };

    const tImage = useTranslations('MarkdownEditor');
    const rootRef = useRef<HTMLDivElement>(null);
    const fileRef = useRef<HTMLInputElement>(null);
    // The box an image goes into: the last one the setter was typing in.
    const lastBox = useRef<HTMLTextAreaElement | null>(null);
    const [uploading, setUploading] = useState(false);
    const [picking, setPicking] = useState(false);

    const rememberBox = (target: EventTarget) => {
        if (target instanceof HTMLTextAreaElement && !target.dataset.noImage) lastBox.current = target;
    };

    const insertImage = (name: string, url: string) => {
        const box = lastBox.current?.isConnected ? lastBox.current : rootRef.current?.querySelector('textarea');
        if (!box) {
            toast.info(tImage('uploadedNoBox'));
            return;
        }
        // Going through the box's own input event works the same for every box.
        box.setRangeText(imageMarkdown(name, url), box.selectionStart, box.selectionEnd, 'end');
        box.dispatchEvent(new Event('input', { bubbles: true }));
        requestAnimationFrame(() => box.focus());
    };

    const upload = async (files: File[]) => {
        setUploading(true);
        for (const file of files) {
            if (!IMAGE_TYPES.includes(file.type)) { toast.error(tImage('invalidType')); continue; }
            if (file.size > MAX_IMAGE_BYTES) { toast.error(tImage('tooLarge')); continue; }
            try {
                insertImage(file.name, await uploadImage(file));
            } catch (err) {
                toast.error(apiErrorMessage(err, tImage('uploadFailed')));
            }
        }
        setUploading(false);
    };

    const onImages = (e: ClipboardEvent | DragEvent, data: DataTransfer) => {
        const files = imagesOf(data);
        if (files.length === 0) return;
        e.preventDefault();
        rememberBox(e.target);
        upload(files);
    };

    const patchRow = <T,>(list: T[], index: number, fields: Partial<T>) => list.map((row, i) => (i === index ? { ...row, ...fields } : row));

    // Switching never writes the text, and the preview leaves the boxes alone, so
    // coming back finds rows that are still blank.
    const switchMode = (mode: Mode) => {
        setPreview(false);
        if (mode === opened.mode) return;
        if (mode === 'markdown') {
            setOpened((prev) => ({ ...prev, mode, fallback: false }));
            return;
        }
        // The same text and choice as on opening; what cannot be split stays Markdown.
        setOpened(openStatement(opened.text, false));
    };

    const tabs = [
        ...(markdownOnly ? [] : [{ label: t('fieldsTab'), on: !preview && opened.mode === 'fields', go: () => switchMode('fields') }]),
        { label: t('markdownTab'), on: !preview && opened.mode === 'markdown', go: () => switchMode('markdown') },
        { label: t('previewTab'), on: preview, go: () => setPreview(true) },
    ];
    const tabClass = (on: boolean) => cn(
        'max-sm:min-h-10 px-2 sm:px-3 py-1 rounded text-xs font-medium whitespace-nowrap transition-colors',
        on ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'
    );
    const addButton = 'max-sm:min-h-10 px-3 py-1.5 rounded-md border text-sm font-medium hover:bg-muted transition-colors';
    const required = !hasPdf && !preview;
    const label = opened.mode === 'fields' ? t('storyLabel') : t('descriptionLabel');

    return (
        <div
            ref={rootRef}
            id="problem-statement"
            tabIndex={-1}
            className="outline-none"
            onFocusCapture={(e) => rememberBox(e.target)}
            onPaste={(e) => onImages(e, e.clipboardData)}
            onDrop={(e) => onImages(e, e.dataTransfer)}
        >
            <div className="flex flex-wrap items-center justify-between gap-3 mb-2">
                <label
                    htmlFor={opened.mode === 'fields' ? 'problem-story' : 'problem-description'}
                    className="text-sm font-medium text-muted-foreground"
                >
                    {hasPdf ? label.replace(' *', '') : label}
                </label>
                <div className="flex flex-wrap rounded-md bg-muted p-0.5">
                    {tabs.map((tab) => (
                        <button
                            key={tab.label}
                            type="button"
                            aria-pressed={tab.on}
                            onClick={tab.go}
                            className={tabClass(tab.on)}
                        >
                            {tab.label}
                        </button>
                    ))}
                </div>
            </div>

            {!preview && (
                <div className="flex flex-wrap items-center gap-2 mb-3">
                    <input
                        ref={fileRef}
                        type="file"
                        accept={IMAGE_TYPES.join(',')}
                        multiple
                        className="hidden"
                        onChange={(e) => {
                            const files = Array.from(e.target.files ?? []);
                            e.target.value = '';
                            upload(files);
                        }}
                    />
                    <Button type="button" variant="outline" size="sm" loading={uploading} onClick={() => fileRef.current?.click()}>
                        <ImagePlus className="h-4 w-4 mr-1" />
                        {tImage('image')}
                    </Button>
                    <Button type="button" variant="outline" size="sm" onClick={() => setPicking(true)}>
                        <Images className="h-4 w-4 mr-1" />
                        {tImage('myImages')}
                    </Button>
                    <span className="text-xs text-muted-foreground">{t('imageHint')}</span>
                </div>
            )}
            <MyImagesDialog open={picking} onOpenChange={setPicking} onInsert={(image) => insertImage(image.name, image.url)} />

            {opened.mode === 'fields' && !preview && (
                <div className="space-y-4">
                    {opened.legacy && (
                        <p role="status" className="text-xs text-muted-foreground">
                            {t('legacySplitHint')}
                        </p>
                    )}
                    <Box
                        id="problem-story"
                        value={opened.parts.story}
                        onValue={(text) => edit((parts) => ({ ...parts, story: text }))}
                        minHeight="min-h-[180px]"
                        // Only an empty statement is refused; some old ones have no opening text.
                        required={required && opened.text.trim() === ''}
                        describedBy="problem-statement"
                        error={error}
                    />
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <Box
                            id="problem-statement-input"
                            label={t('inputLabel')}
                            value={opened.parts.input}
                            onValue={(text) => edit((parts) => ({ ...parts, input: text }))}
                        />
                        <Box
                            id="problem-statement-output"
                            label={t('outputLabel')}
                            value={opened.parts.output}
                            onValue={(text) => edit((parts) => ({ ...parts, output: text }))}
                        />
                    </div>
                    <Box
                        id="problem-statement-limits"
                        label={t('limitsLabel')}
                        value={opened.parts.limits}
                        onValue={(text) => edit((parts) => ({ ...parts, limits: text }))}
                    />

                    <div className="space-y-3">
                        <span className="text-sm font-medium text-muted-foreground block">{t('subtaskTitle')}</span>
                        {opened.subtaskText && (
                            <Box
                                id="problem-subtask-text"
                                label={t('subtaskText')}
                                value={opened.parts.subtaskText}
                                onValue={(text) => edit((parts) => ({ ...parts, subtaskText: text }))}
                            />
                        )}
                        {opened.parts.subtasks.map((row: StatementSubtask, index: number) => (
                            <Row
                                key={index}
                                title={t('subtaskNumber', { number: index + 1 })}
                                removeLabel={t('removeSubtask', { number: index + 1 })}
                                onRemove={() => edit((parts) => ({ ...parts, subtasks: parts.subtasks.filter((_, i) => i !== index) }))}
                            >
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                    <Cell
                                        label={t('subtaskPointsLabel')}
                                        value={row.points}
                                        onValue={(value) => edit((parts) => ({ ...parts, subtasks: patchRow(parts.subtasks, index, { points: value }) }))}
                                    />
                                    <Cell
                                        label={t('subtaskConditionLabel')}
                                        value={row.condition}
                                        onValue={(value) => edit((parts) => ({ ...parts, subtasks: patchRow(parts.subtasks, index, { condition: value }) }))}
                                    />
                                </div>
                            </Row>
                        ))}
                        <button
                            type="button"
                            className={addButton}
                            onClick={() => edit((parts) => ({ ...parts, subtasks: [...parts.subtasks, { points: '', condition: '' }] }))}
                        >
                            {t('addSubtask')}
                        </button>
                    </div>

                    <div className="space-y-3">
                        <span className="text-sm font-medium text-muted-foreground block">{t('examplesTitle')}</span>
                        {opened.parts.examples.map((example: StatementExample, index: number) => (
                            <Row
                                key={index}
                                title={t('exampleNumber', { number: index + 1 })}
                                removeLabel={t('removeExample', { number: index + 1 })}
                                onRemove={() => edit((parts) => ({ ...parts, examples: parts.examples.filter((_, i) => i !== index) }))}
                            >
                                <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                                    <Box
                                        id={`problem-example-${index}-input`}
                                        value={example.input}
                                        onValue={(text) => edit((parts) => ({ ...parts, examples: patchRow(parts.examples, index, { input: text }) }))}
                                        label={t('exampleInputLabel')}
                                        ariaLabel={t('exampleInputAriaLabel', { number: index + 1 })}
                                        mono
                                    />
                                    <Box
                                        id={`problem-example-${index}-output`}
                                        value={example.output}
                                        onValue={(text) => edit((parts) => ({ ...parts, examples: patchRow(parts.examples, index, { output: text }) }))}
                                        label={t('exampleOutputLabel')}
                                        ariaLabel={t('exampleOutputAriaLabel', { number: index + 1 })}
                                        mono
                                    />
                                </div>
                                <Box
                                    id={`problem-example-${index}-note`}
                                    value={example.note}
                                    onValue={(text) => edit((parts) => ({ ...parts, examples: patchRow(parts.examples, index, { note: text }) }))}
                                    label={t('exampleNoteLabel')}
                                    ariaLabel={t('exampleNoteAriaLabel', { number: index + 1 })}
                                />
                            </Row>
                        ))}
                        <button
                            type="button"
                            className={addButton}
                            onClick={() => edit((parts) => ({ ...parts, examples: [...parts.examples, { input: '', output: '', note: '' }] }))}
                        >
                            {t('addExample')}
                        </button>
                    </div>

                    <Box
                        id="problem-statement-notes"
                        label={t('notesLabel')}
                        value={opened.parts.notes}
                        onValue={(text) => edit((parts) => ({ ...parts, notes: text }))}
                    />
                </div>
            )}

            {/* One Markdown box for the whole statement, as before. */}
            {opened.mode === 'markdown' && (
                <textarea
                    id="problem-description"
                    className={cn(
                        'w-full px-3 py-2 rounded-lg bg-card border focus:ring-2 focus:ring-primary/20 outline-none min-h-[300px] font-mono text-base sm:text-sm',
                        error && 'border-destructive',
                        preview && 'hidden'
                    )}
                    placeholder={t('descriptionPlaceholder')}
                    value={opened.text}
                    required={required}
                    {...errorProps('problem-statement', error)}
                    onChange={(e) => {
                        const text = e.target.value;
                        setLastSent(text);
                        setSource(text);
                        setOpened((prev) => ({ ...prev, text }));
                        onChange(text);
                    }}
                />
            )}

            {preview && (
                <div className="min-h-[300px] rounded-lg border bg-background px-4 py-3">
                    {opened.text.trim()
                        ? <MathRenderer content={opened.text} copyable />
                        : <p className="text-sm text-muted-foreground">{t('previewEmpty')}</p>}
                </div>
            )}

            {!preview && opened.fallback && (
                <p role="status" className="text-xs text-muted-foreground mt-1.5">
                    {t('markdownFallbackHint')}
                </p>
            )}
            {!preview && (
                <p className="text-xs text-muted-foreground mt-1.5">{t('markdownHint')}</p>
            )}
            <FieldError id="problem-statement" message={error} />
        </div>
    );
}
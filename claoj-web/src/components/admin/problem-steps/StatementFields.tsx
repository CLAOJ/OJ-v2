'use client';

import type { UseFormReturn } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { validCode } from '@/lib/problemCode';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
import { StatementEditor } from '../problem-form/StatementEditor';
import { Fold, inputClass, labelClass } from './Fold';
import { PdfField } from './PdfField';

/** Written here, or a PDF. */
export type StatementKind = 'text' | 'pdf';

/** What the solver reads. */
export function StatementFields({ form, editing, savedCode, codeFixed, mayChoose, shown, kind, onKind, file, onFile, savedPdf, markdownOnly, staff, more, onNameTyped, onCodeTyped }: {
    form: UseFormReturn<ProblemFormData>;
    editing: boolean;
    savedCode?: string;
    codeFixed?: boolean;
    /** The statement may be a PDF. */
    mayChoose?: boolean;
    /** Its part was opened. */
    shown: boolean;
    kind: StatementKind;
    onKind: (kind: StatementKind) => void;
    /** A PDF that was chosen and is not stored yet. */
    file: File | null;
    onFile: (file: File | null) => void;
    /** There is a stored PDF. */
    savedPdf?: boolean;
    /** Full-markup problems are always edited as Markdown. */
    markdownOnly?: boolean;
    /** Site staff also set what an organization does not. */
    staff?: boolean;
    /** With the fields for sharing; a new problem gets them later. */
    more?: boolean;
    onNameTyped: (name: string) => void;
    onCodeTyped: (code: string) => void;
}) {
    const t = useTranslations('Admin.problemForm');
    const tSteps = useTranslations('Admin.problemSteps');
    const { register, watch, setValue, formState: { errors, isSubmitted } } = form;
    const pdfUrl = watch('pdf_url');
    const summary = watch('summary');
    const editor = (
        <StatementEditor
            value={watch('description')}
            onChange={value => setValue('description', value, { shouldValidate: isSubmitted })}
            hasPdf={kind === 'pdf'}
            markdownOnly={markdownOnly}
            error={kind === 'text' ? errors.description?.message : undefined}
        />
    );

    return (
        <>
            <div className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                        <label htmlFor="problem-name" className={labelClass}>{t('problemNameLabel')}</label>
                        <input
                            id="problem-name"
                            type="text"
                            className={inputClass}
                            placeholder={t('problemNamePlaceholder')}
                            {...errorProps('problem-name', errors.name?.message)}
                            {...register('name', {
                                validate: name => (!name.trim() && t('problemNameRequired')) || [...name].length <= 100 || t('refusals.name_long'),
                                onChange: e => onNameTyped(e.target.value),
                            })}
                        />
                        <FieldError id="problem-name" message={errors.name?.message} />
                    </div>
                    <div>
                        <label htmlFor="problem-code" className={labelClass}>{t('problemCodeLabel')}</label>
                        <input
                            id="problem-code"
                            readOnly={codeFixed}
                            type="text"
                            className={`${inputClass} read-only:text-muted-foreground`}
                            placeholder={t('problemCodePlaceholder')}
                            autoCapitalize="none"
                            spellCheck={false}
                            {...errorProps('problem-code', errors.code?.message)}
                            {...register('code', {
                                required: t('problemCodeRequired'),
                                validate: code => code === savedCode || validCode(code) || t('refusals.code_invalid'),
                                onChange: e => onCodeTyped(e.target.value),
                            })}
                        />
                        {!codeFixed && <p className="text-muted-foreground text-xs mt-1">{t(editing ? 'codeChangeHint' : 'codeHint')}</p>}
                        <FieldError id="problem-code" message={errors.code?.message} />
                    </div>
                </div>

                {mayChoose && (
                    <fieldset>
                        <legend className={labelClass}>{t('pdf.kind')}</legend>
                        <div className="grid gap-2 sm:grid-cols-2">
                            {(['text', 'pdf'] as const).map(k => (
                                <label key={k} className="flex min-h-11 cursor-pointer items-center gap-3 rounded-lg border px-3 py-2 text-sm font-medium transition-colors hover:bg-muted/60 has-checked:border-primary has-checked:bg-primary/5">
                                    <input type="radio" name="statement-kind" className="h-4 w-4 accent-primary" checked={kind === k} onChange={() => onKind(k)} />
                                    {t(`pdf.${k}`)}
                                </label>
                            ))}
                        </div>
                    </fieldset>
                )}
                {kind === 'text' && savedPdf && (
                    <p role="status" className="rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-sm">{t('pdf.goes')}</p>
                )}

                {kind === 'pdf' ? (
                    <>
                        <PdfField shown={shown} code={savedCode} stored={pdfUrl} file={file} onFile={onFile} error={errors.description?.message} />
                        <Fold title={t('pdf.textFold')} set={watch('description').trim() ? t('pdf.textThere') : undefined}>
                            <p className="text-sm text-muted-foreground">{t('pdf.textHint')}</p>
                            {editor}
                        </Fold>
                        {staff && editing && (
                            <Fold title={t('pdf.advanced')}>
                                <div>
                                    <label htmlFor="pdf-url" className={labelClass}>{t('pdfUrlLabel')}</label>
                                    <input
                                        id="pdf-url"
                                        type="text"
                                        className={inputClass}
                                        placeholder="/pdf/statement.pdf"
                                        disabled={!!file}
                                        {...register('pdf_url', { deps: ['description'] })}
                                        {...errorProps('pdf-url', errors.pdf_url?.message)}
                                    />
                                    <FieldError id="pdf-url" message={errors.pdf_url?.message} />
                                </div>
                            </Fold>
                        )}
                    </>
                ) : editor}
            </div>

            {more && (
                <Fold title={tSteps('sharingFold')} set={summary || undefined}>
                    <div>
                        <label htmlFor="problem-summary" className={labelClass}>{t('summaryLabel')}</label>
                        <textarea id="problem-summary" className={`${inputClass} min-h-[80px]`} placeholder={t('summaryPlaceholder')} {...register('summary')} />
                    </div>
                    <div>
                        <label htmlFor="problem-og-image" className={labelClass}>{t('ogImageLabel')}</label>
                        <input
                            id="problem-og-image"
                            type="text"
                            className={inputClass}
                            placeholder="https://example.com/og-image.png"
                            maxLength={150}
                            {...register('og_image')}
                            {...errorProps('problem-og-image', errors.og_image?.message)}
                        />
                        <FieldError id="problem-og-image" message={errors.og_image?.message} />
                    </div>
                    {staff && (
                        <label className="flex min-h-10 items-center gap-2 cursor-pointer">
                            <input type="checkbox" className="rounded w-5 h-5" {...register('is_full_markup')} />
                            <span className="text-sm font-medium">{t('fullMarkupLabel')}</span>
                        </label>
                    )}
                </Fold>
            )}
        </>
    );
}

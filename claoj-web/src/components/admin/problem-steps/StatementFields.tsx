'use client';

import type { ReactNode } from 'react';
import type { UseFormReturn } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { validCode } from '@/lib/problemCode';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
import { StatementEditor } from '../problem-form/StatementEditor';
import { Fold, inputClass, labelClass } from './Fold';

/** What the solver reads. */
export function StatementFields({ form, editing, savedCode, codeFixed, offerPdfLater, markdownOnly, staff, more, onNameTyped, onCodeTyped, pdf }: {
    form: UseFormReturn<ProblemFormData>;
    editing: boolean;
    savedCode?: string;
    codeFixed?: boolean;
    /** The statement may be a PDF that is uploaded after creating the problem. */
    offerPdfLater?: boolean;
    /** Full-markup problems are always edited as Markdown. */
    markdownOnly?: boolean;
    /** Site staff also set what an organization does not. */
    staff?: boolean;
    /** With the fields for sharing; a new problem gets them later. */
    more?: boolean;
    onNameTyped: (name: string) => void;
    onCodeTyped: (code: string) => void;
    /** The upload of a PDF, for a problem that is stored. */
    pdf?: ReactNode;
}) {
    const t = useTranslations('Admin.problemForm');
    const tSteps = useTranslations('Admin.problemSteps');
    const { register, watch, setValue, formState: { errors, isSubmitted } } = form;
    const pdfUrl = watch('pdf_url');
    const summary = watch('summary');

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

                {offerPdfLater && (
                    <label className="flex min-h-10 items-center gap-2 cursor-pointer">
                        <input type="checkbox" className="rounded w-5 h-5" {...register('pdf_later', { deps: ['description'] })} />
                        <span className="text-sm font-medium">{t('pdfLaterLabel')}</span>
                    </label>
                )}

                <StatementEditor
                    value={watch('description')}
                    onChange={value => setValue('description', value, { shouldValidate: isSubmitted })}
                    hasPdf={!!pdfUrl || !!watch('pdf_later')}
                    markdownOnly={markdownOnly}
                    error={errors.description?.message}
                />
            </div>

            {(pdf || more) && (
                <Fold title={tSteps('pdfFold')} set={pdfUrl ? tSteps('pdfSet') : tSteps('pdfNone')}>
                    {pdf}
                    {staff && (
                        <div>
                            <label htmlFor="pdf-url" className={labelClass}>{t('pdfUrlLabel')}</label>
                            <input
                                id="pdf-url"
                                type="text"
                                className={inputClass}
                                placeholder="statement.pdf"
                                {...register('pdf_url', { deps: ['description'] })}
                                {...errorProps('pdf-url', errors.pdf_url?.message)}
                            />
                            <FieldError id="pdf-url" message={errors.pdf_url?.message} />
                        </div>
                    )}
                </Fold>
            )}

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

import { useState } from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { StatementEditor } from '@/components/admin/problem-form/StatementEditor';

// react-markdown ships ESM only and is not transformed here; the preview pane is
// not what these tests are about.
jest.mock('@/components/ui/MathRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <div data-testid="preview">{content}</div>,
}));

jest.mock('@/components/common/MyImagesDialog', () => ({ MyImagesDialog: () => null }));
jest.mock('@/lib/imageUpload', () => ({
    ...jest.requireActual('@/lib/imageUpload'),
    uploadImage: jest.fn(async () => '/api/media/a.png'),
}));

const legacy = 'Tính tổng.\n\n##Dữ liệu:\n+ Hai số.\n##Kết quả:\n+ Tổng.';

const oneExample = '## Ví dụ\n\n### Input\n\n```\n2 3\n```\n\n### Output\n\n```\n5\n```';

const standard = `Tính tổng.

## Dữ liệu vào

+ Hai số.

## Dữ liệu ra

+ Tổng.

${oneExample}`;

let sent: string[];

function Harness({ value = '', ...rest }: { value?: string; hasPdf?: boolean; markdownOnly?: boolean }) {
    const [current, setCurrent] = useState(value);
    return (
        <StatementEditor
            value={current}
            hasPdf={rest.hasPdf}
            markdownOnly={rest.markdownOnly}
            onChange={(next) => {
                sent.push(next);
                setCurrent(next);
            }}
        />
    );
}

const last = () => sent[sent.length - 1];

beforeEach(() => {
    sent = [];
});

describe('opening a statement', () => {
    it.each([
        ['a standard one', standard],
        ['an old one', legacy],
    ])('mounting %s does not call onChange', (_name, value) => {
        render(<Harness value={value} />);
        expect(sent).toEqual([]);
    });

    it('says so when the old heading names did the split', () => {
        render(<Harness value={legacy} />);
        expect(screen.getByRole('status')).toHaveTextContent('legacySplitHint');
    });

    it('opens an unrecognised heading in the Markdown box, with a message', () => {
        render(<Harness value={'## Cách nộp bài\n\nNộp một tệp duy nhất.'} />);
        expect(screen.getByRole('textbox', { name: 'descriptionLabel' })).toHaveValue('## Cách nộp bài\n\nNộp một tệp duy nhất.');
        expect(screen.getByText('markdownFallbackHint')).toBeInTheDocument();
        expect(sent).toEqual([]);
    });

    it('reads a value that arrives after the mount', () => {
        function LateLoad() {
            const [value, setValue] = useState('');
            return (
                <>
                    <button type="button" onClick={() => setValue(legacy)}>load</button>
                    <StatementEditor
                        value={value}
                        onChange={(next) => {
                            sent.push(next);
                            setValue(next);
                        }}
                    />
                </>
            );
        }

        render(<LateLoad />);
        expect(sent).toEqual([]);
        fireEvent.click(screen.getByRole('button', { name: 'load' }));
        expect(screen.getByRole('status')).toHaveTextContent('legacySplitHint');
        expect(screen.getByLabelText('inputLabel')).toHaveValue('+ Hai số.');
        expect(sent).toEqual([]);
    });

    it('has no fields button for a full-markup problem', () => {
        render(<Harness value={standard} markdownOnly />);
        expect(screen.queryByRole('button', { name: 'fieldsTab' })).toBeNull();
        expect(screen.getByRole('textbox', { name: 'descriptionLabel' })).toHaveValue(standard);
    });
});

describe('editing the boxes', () => {
    it('writes the joined text when one box is edited', () => {
        render(<Harness value={'Tính tổng.\n\n## Dữ liệu vào\n\n+ Hai số.'} />);
        fireEvent.change(screen.getByLabelText('inputLabel'), { target: { value: '+ Hai số a, b.' } });
        expect(last()).toBe('Tính tổng.\n\n## Dữ liệu vào\n\n+ Hai số a, b.');

        fireEvent.change(screen.getByLabelText('limitsLabel'), { target: { value: '~n \\le 10^9~.' } });
        expect(last()).toBe('Tính tổng.\n\n## Dữ liệu vào\n\n+ Hai số a, b.\n\n## Ràng buộc\n\n~n \\le 10^9~.');
    });

    it('numbers both example headings, and goes back to one', () => {
        render(<Harness value={oneExample} />);
        // The example just added is blank, so it stays out of the text until it is filled in.
        fireEvent.click(screen.getByRole('button', { name: 'addExample' }));
        expect(last()).toBe(oneExample);
        expect(screen.getAllByRole('textbox', { name: 'exampleInputAriaLabel' })).toHaveLength(2);

        fireEvent.change(screen.getAllByRole('textbox', { name: 'exampleInputAriaLabel' })[1], { target: { value: '4 5' } });
        expect(last()).toContain('## Ví dụ 1');
        expect(last()).toContain('## Ví dụ 2');

        fireEvent.click(screen.getAllByRole('button', { name: 'removeExample' })[1]);
        expect(last()).toContain('## Ví dụ\n');
        expect(last()).not.toContain('## Ví dụ 2');
    });

    it('keeps a box the user just added on screen, out of the text while it is blank', () => {
        render(<Harness />);
        expect(sent).toEqual([]);
        expect(screen.getByRole('textbox', { name: 'exampleInputAriaLabel' })).toHaveValue('');

        fireEvent.click(screen.getByRole('button', { name: 'addExample' }));
        expect(last()).toBe('');
        expect(screen.getAllByRole('textbox', { name: 'exampleInputAriaLabel' })).toHaveLength(2);

        fireEvent.click(screen.getByRole('button', { name: 'addSubtask' }));
        expect(last()).toBe('');
        expect(screen.getAllByLabelText('subtaskPointsLabel')).toHaveLength(1);
        expect(screen.getAllByLabelText('subtaskConditionLabel')).toHaveLength(1);
    });

    it('removes a subtask row', () => {
        render(<Harness value={'## Subtask\n\n| Subtask | Điểm | Điều kiện |\n|---|---|---|\n| 1 | 30% | ~n \\le 1000~ |'} />);
        expect(screen.getAllByLabelText('subtaskPointsLabel')).toHaveLength(1);
        fireEvent.click(screen.getAllByRole('button', { name: 'removeSubtask' })[0]);
        expect(last()).toBe('');
        expect(screen.queryAllByLabelText('subtaskPointsLabel')).toHaveLength(0);
    });
});

describe('the boxes and the Markdown one', () => {
    it('requires the story for a new problem', () => {
        render(<Harness />);
        expect(screen.getByRole('textbox', { name: 'storyLabel' })).toBeRequired();
    });

    it('does not require the story of a statement that has other parts', () => {
        render(<Harness value={'## Dữ liệu vào\n\nHai số.\n\n## Dữ liệu ra\n\nTổng.'} />);
        expect(screen.getByLabelText('storyLabel')).toHaveValue('');
        expect(screen.getByLabelText('storyLabel')).not.toBeRequired();
    });

    it('does not require it when the problem has a PDF', () => {
        render(<Harness hasPdf />);
        expect(screen.getByRole('textbox', { name: 'storyLabel' })).not.toBeRequired();
    });

    it('keeps the text over fields → Markdown → fields and calls onChange for none of it', () => {
        render(<Harness value={standard} />);
        fireEvent.click(screen.getByRole('button', { name: 'markdownTab' }));
        expect(screen.getByRole('textbox', { name: 'descriptionLabel' })).toHaveValue(standard);
        fireEvent.click(screen.getByRole('button', { name: 'fieldsTab' }));
        expect(screen.getByRole('textbox', { name: 'storyLabel' })).toHaveValue('Tính tổng.');
        expect(sent).toEqual([]);
    });

    it('stays in the Markdown box when the text does not split', () => {
        render(<Harness value={'## Cách nộp bài\n\nNộp một tệp duy nhất.'} />);
        fireEvent.click(screen.getByRole('button', { name: 'fieldsTab' }));
        expect(screen.getByRole('textbox', { name: 'descriptionLabel' })).toHaveValue('## Cách nộp bài\n\nNộp một tệp duy nhất.');
        expect(screen.getByText('markdownFallbackHint')).toBeInTheDocument();
        expect(sent).toEqual([]);
    });

    it('previews the whole statement', () => {
        render(<Harness value={standard} />);
        fireEvent.click(screen.getByRole('button', { name: 'previewTab' }));
        expect(screen.getByTestId('preview')).toHaveTextContent('## Dữ liệu vào');
        expect(sent).toEqual([]);
    });
});
describe('looking around without editing', () => {
    const tab = (name: string) => fireEvent.click(screen.getByRole('button', { name }));

    it('keeps a blank row over a look at the preview', () => {
        render(<Harness value={standard} />);
        tab('addExample');
        expect(screen.getAllByRole('button', { name: 'removeExample' })).toHaveLength(2);
        tab('previewTab');
        tab('fieldsTab');
        expect(screen.getAllByRole('button', { name: 'removeExample' })).toHaveLength(2);
    });

    it('comes back from the preview when a box holds a heading that does not split', () => {
        render(<Harness value={standard} />);
        fireEvent.change(screen.getByLabelText('storyLabel'), { target: { value: 'Đề.\n\n## Cách nộp bài\n\nMột tệp.' } });
        tab('previewTab');
        tab('fieldsTab');
        expect(screen.getByLabelText('storyLabel')).toHaveValue('Đề.\n\n## Cách nộp bài\n\nMột tệp.');
    });

    it('shows the stored text of an old statement as Markdown, not the text it would become', () => {
        render(<Harness value={legacy} />);
        tab('markdownTab');
        expect(screen.getByRole('textbox', { name: 'descriptionLabel' })).toHaveValue(legacy);
        expect(sent).toEqual([]);
    });
});

describe('adding an image', () => {
    const paste = async (target: HTMLElement, text = '') => {
        const file = new File(['x'], 'hình.png', { type: 'image/png' });
        await act(async () => {
            fireEvent.paste(target, { clipboardData: { files: [file], getData: () => text } });
        });
    };

    it('goes into the box it was pasted in, at the cursor', async () => {
        render(<Harness value={standard} />);
        const box = screen.getByLabelText('inputLabel') as HTMLTextAreaElement;
        box.setSelectionRange(0, 0);
        await paste(box);
        expect(box).toHaveValue('![hình](/api/media/a.png)+ Hai số.');
        expect(last()).toContain('## Dữ liệu vào\n\n![hình](/api/media/a.png)+ Hai số.');
    });

    it('never goes into a sample, but into the last box that shows images', async () => {
        render(<Harness value={standard} />);
        const output = screen.getByLabelText('outputLabel');
        fireEvent.focus(output);
        await paste(screen.getByLabelText('exampleInputAriaLabel'));
        expect(screen.getByLabelText('exampleInputAriaLabel')).toHaveValue('2 3');
        expect((output as HTMLTextAreaElement).value).toContain('![hình](/api/media/a.png)');
    });

    it('leaves copied spreadsheet cells, which carry a picture too, to the browser', async () => {
        render(<Harness value={standard} />);
        await paste(screen.getByLabelText('inputLabel'), '1\t2');
        expect(sent).toEqual([]);
    });
});

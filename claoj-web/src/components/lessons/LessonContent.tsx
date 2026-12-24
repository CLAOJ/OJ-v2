'use client';

import Markdown from '@/components/common/Markdown';
import { splitLessonMarkdown } from '@/lib/lessonMarkdown';
import CodeTabs from './CodeTabs';

/** Lesson Markdown, with each adjacent C++/Python pair shown as tabs. */
export default function LessonContent({ content }: { content: string }) {
    return (
        <div className="space-y-5">
            {splitLessonMarkdown(content).map((segment, i) =>
                segment.kind === 'md'
                    ? <Markdown key={i} content={segment.text} />
                    : <CodeTabs key={i} cpp={segment.cpp} python={segment.python} />,
            )}
        </div>
    );
}

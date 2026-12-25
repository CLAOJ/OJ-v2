'use client';

import Markdown from '@/components/common/Markdown';
import { splitLessonMarkdown } from '@/lib/lessonMarkdown';
import CodeTabs from './CodeTabs';
import SortVisual from './SortVisual';

/** Lesson Markdown, with each adjacent C++/Python pair shown as tabs and each `visual` block as steps. */
export default function LessonContent({ content }: { content: string }) {
    return (
        <div className="space-y-5">
            {splitLessonMarkdown(content).map((segment, i) => {
                if (segment.kind === 'md') return <Markdown key={i} content={segment.text} />;
                if (segment.kind === 'tabs') return <CodeTabs key={i} cpp={segment.cpp} python={segment.python} />;
                // The values are in the key so that an edited lesson starts over.
                return <SortVisual key={`${i} ${segment.sort} ${segment.values}`} sort={segment.sort} values={segment.values} />;
            })}
        </div>
    );
}

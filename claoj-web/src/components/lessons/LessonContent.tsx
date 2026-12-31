'use client';

import Markdown from '@/components/common/Markdown';
import { splitLessonMarkdown } from '@/lib/lessonMarkdown';
import ArrayVisual from './ArrayVisual';
import CodeTabs from './CodeTabs';
import CodeVisual from './CodeVisual';
import GraphVisual from './GraphVisual';
import GridVisual from './GridVisual';
import HanoiVisual from './HanoiVisual';
import { LinesVisual, ThreeLinesVisual } from './LinesVisual';
import NetVisual from './NetVisual';
import { HullVisual, TurnVisual } from './PointsVisual';
import Quiz from './Quiz';
import SortVisual from './SortVisual';
import TableVisual from './TableVisual';
import TraceVisual from './TraceVisual';
import TreeVisual from './TreeVisual';

/** Lesson Markdown, with each adjacent C++/Python pair shown as tabs and each `visual` block as steps, each `quiz` block as questions. */
export default function LessonContent({ content }: { content: string }) {
    return (
        <div className="space-y-5">
            {splitLessonMarkdown(content).map((segment, i) => {
                if (segment.kind === 'md') return <Markdown key={i} content={segment.text} />;
                if (segment.kind === 'tabs') return <CodeTabs key={i} cpp={segment.cpp} python={segment.python} />;
                // The data is in the key so that an edited lesson starts over.
                const key = `${i} ${segment.spec}`;
                if (segment.kind === 'quiz') return <Quiz key={key} questions={segment.questions} />;
                const { visual } = segment;
                if (visual.type === 'sort') return <SortVisual key={key} sort={visual.sort} values={visual.values} />;
                if (visual.type === 'array') return <ArrayVisual key={key} algo={visual.algo} text={visual.text} input={visual.input} />;
                if (visual.type === 'tree') return <TreeVisual key={key} algo={visual.algo} text={visual.text} input={visual.input} />;
                if (visual.type === 'table') return <TableVisual key={key} algo={visual.algo} text={visual.text} input={visual.input} />;
                if (visual.type === 'net') return <NetVisual key={key} algo={visual.algo} text={visual.text} input={visual.input} />;
                if (visual.type === 'graph') return <GraphVisual key={key} algo={visual.algo} input={visual.input} />;
                if (visual.type === 'code') return <CodeVisual key={key} algo={visual.algo} text={visual.text} input={visual.input} />;
                if (visual.type === 'trace') return <TraceVisual key={key} trace={visual.trace} />;
                if (visual.type === 'hanoi') return <HanoiVisual key={key} disks={visual.disks} />;
                if (visual.type === 'turn') return <TurnVisual key={key} points={visual.points} />;
                if (visual.type === 'hull') return <HullVisual key={key} points={visual.points} />;
                if (visual.type === 'three') return <ThreeLinesVisual key={key} lines={visual.lines} />;
                if (visual.type === 'lines') return <LinesVisual key={key} algo={visual.algo} stations={visual.stations} />;
                return <GridVisual key={key} rows={visual.rows} />;
            })}
        </div>
    );
}

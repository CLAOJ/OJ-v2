'use client';

import { useRef, type ReactNode, type RefObject } from 'react';
import { Reorder, useDragControls } from 'framer-motion';
import { GripVertical } from 'lucide-react';

interface SortableListProps {
    /** In the order shown. */
    ids: number[];
    onReorder: (ids: number[]) => void;
    /** After an item is let go, or moved with an arrow key. */
    onDrop?: () => void;
    /** Name of the grip of one item. */
    handleLabel: (id: number) => string;
    className?: string;
    itemClassName?: string;
    children: (id: number, index: number, handle: ReactNode) => ReactNode;
}

/** A list that is put in order by dragging the grip of an item, or with the arrow keys on it. */
export function SortableList({ ids, onReorder, onDrop, handleLabel, className, itemClassName, children }: SortableListProps) {
    const listRef = useRef<HTMLUListElement>(null);
    const move = (from: number, to: number) => {
        if (to < 0 || to >= ids.length) return;
        const next = [...ids];
        next.splice(to, 0, ...next.splice(from, 1));
        onReorder(next);
        onDrop?.();
    };
    return (
        <Reorder.Group ref={listRef} axis="y" values={ids} onReorder={onReorder} className={className}>
            {ids.map((id, i) => (
                <SortableItem key={id} id={id} listRef={listRef} label={handleLabel(id)} onMove={by => move(i, i + by)} onDrop={onDrop} className={itemClassName}>
                    {handle => children(id, i, handle)}
                </SortableItem>
            ))}
        </Reorder.Group>
    );
}

/** Only the grip starts a drag, so inputs and page scrolling keep working. */
function SortableItem({ id, listRef, label, onMove, onDrop, className, children }: {
    id: number;
    listRef: RefObject<HTMLUListElement | null>;
    label: string;
    onMove: (by: number) => void;
    onDrop?: () => void;
    className?: string;
    children: (handle: ReactNode) => ReactNode;
}) {
    const controls = useDragControls();
    return (
        <Reorder.Item
            value={id}
            dragListener={false}
            dragControls={controls}
            onDragEnd={onDrop}
            // Without this, holding a row at the screen edge scrolls past the list forever.
            dragConstraints={listRef}
            dragElastic={0}
            whileDrag={{ boxShadow: '0 4px 16px rgb(0 0 0 / 0.25)' }}
            className={className}
        >
            {children(
                <button
                    type="button"
                    aria-label={label}
                    title={label}
                    onPointerDown={e => controls.start(e)}
                    onKeyDown={e => {
                        if (e.key !== 'ArrowUp' && e.key !== 'ArrowDown') return;
                        e.preventDefault();
                        onMove(e.key === 'ArrowUp' ? -1 : 1);
                    }}
                    className="-ml-2 flex h-11 w-8 shrink-0 cursor-grab touch-none items-center justify-center rounded-md text-muted-foreground hover:text-foreground active:cursor-grabbing sm:h-9"
                >
                    <GripVertical size={18} />
                </button>,
            )}
        </Reorder.Item>
    );
}

import type { KeyboardEvent, PointerEvent, ReactNode } from 'react';

const ARROWS: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, 1], ArrowDown: [0, -1] };

interface HandleProps {
    x: number;
    y: number;
    label: string;
    /** The pointer's place, in the units of the svg. */
    onDrag: (x: number, y: number) => void;
    /** An arrow key: one step right or up is 1. */
    onNudge: (dx: number, dy: number) => void;
    children: ReactNode;
}

/** Keeps the page still under the finger; `touch-action` does not work inside an svg, and React's own listener is passive. */
function holdPage(element: SVGGElement) {
    const hold = (e: TouchEvent) => e.preventDefault();
    element.addEventListener('touchstart', hold, { passive: false });
    return () => element.removeEventListener('touchstart', hold);
}

/** Something in an svg that can be dragged, or moved with the arrow keys. */
export function Handle({ x, y, label, onDrag, onNudge, children }: HandleProps) {
    const drag = (e: PointerEvent<SVGGElement>) => {
        if (!e.currentTarget.hasPointerCapture(e.pointerId)) return;
        const matrix = e.currentTarget.ownerSVGElement?.getScreenCTM();
        if (!matrix) return;
        const at = new DOMPoint(e.clientX, e.clientY).matrixTransform(matrix.inverse());
        onDrag(at.x, at.y);
    };
    const nudge = (e: KeyboardEvent) => {
        const by = ARROWS[e.key];
        if (!by) return;
        e.preventDefault();
        onNudge(...by);
    };
    return (
        <g
            ref={holdPage}
            role="button"
            tabIndex={0}
            aria-label={label}
            className="cursor-grab outline-none active:cursor-grabbing [&:focus-visible>circle:last-of-type]:stroke-ring [&:focus-visible>circle:last-of-type]:[stroke-width:5]"
            onPointerDown={(e) => e.currentTarget.setPointerCapture(e.pointerId)}
            onPointerMove={drag}
            onKeyDown={nudge}
        >
            <circle cx={x} cy={y} r={22} fill="transparent" />
            {children}
        </g>
    );
}

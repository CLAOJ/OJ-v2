import { useEffect, useState } from 'react';

const read = () => /^#comment-\d+$/.exec(window.location.hash)?.[0].slice(1) ?? null;

/** The comment that the address points to: `id` is that of its element, `time` changes when it is asked for again. */
export function useCommentHash() {
    const [target, setTarget] = useState<{ id: string | null; time: number }>({ id: null, time: 0 });
    useEffect(() => {
        const update = () => setTarget(old => ({ id: read(), time: old.time + 1 }));
        update();
        window.addEventListener('hashchange', update);
        return () => window.removeEventListener('hashchange', update);
    }, []);
    return target;
}

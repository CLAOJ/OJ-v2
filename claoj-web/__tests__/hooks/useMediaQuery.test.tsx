import { renderToStaticMarkup } from 'react-dom/server';
import { useMediaQuery } from '@/hooks/useMediaQuery';

/** Reports what the hook answers during a render, so a server render shows the
 *  value the server HTML would carry. */
function Probe({ query, assume }: { query: string; assume: boolean }) {
    return <p>{useMediaQuery(query, assume) ? 'wide' : 'narrow'}</p>;
}

describe('useMediaQuery', () => {
    const QUERY = '(min-width: 1024px)';

    it('reports the default snapshot on the server and during hydration', () => {
        expect(renderToStaticMarkup(<Probe query={QUERY} assume={false} />)).toBe('<p>narrow</p>');
    });

    it('can answer as wide until the browser is known', () => {
        expect(renderToStaticMarkup(<Probe query={QUERY} assume={true} />)).toBe('<p>wide</p>');
    });
});
import { renderToStaticMarkup } from 'react-dom/server';
import { useMediaQuery } from '@/hooks/useMediaQuery';

/** Reports what the hook answers during a render, so a server render shows the
 *  value the server HTML would carry. */
function Probe({ query }: { query: string }) {
    const m = useMediaQuery(query);
    return <p>{m === null ? 'unknown' : m ? 'match' : 'no-match'}</p>;
}

describe('useMediaQuery', () => {
    it('is null on the server, before the browser can answer', () => {
        expect(renderToStaticMarkup(<Probe query="(min-width: 1024px)" />)).toBe('<p>unknown</p>');
    });
});

import { renderToStaticMarkup } from 'react-dom/server';
import JsonLd from '@/components/seo/JsonLd';

describe('JsonLd', () => {
  it('keeps user text inside the ld+json script (no </script> break-out)', () => {
    const name = "</script><script>globalThis.__pwned=1</script><!--";
    const html = renderToStaticMarkup(
      <JsonLd data={{ '@context': 'https://schema.org', '@type': 'Person', name }} />
    );

    expect(html.match(/<script/g)).toHaveLength(1);
    const body = html.replace(/^<script[^>]*>/, '').replace(/<\/script>$/, '');
    expect(JSON.parse(body).name).toBe(name);
  });
});

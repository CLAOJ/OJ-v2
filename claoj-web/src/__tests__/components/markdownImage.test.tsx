import { renderToStaticMarkup } from 'react-dom/server';
import { MarkdownImage } from '@/components/common/markdownImage';

describe('MarkdownImage', () => {
  it('lazy-loads and async-decodes by default, keeping alt', () => {
    const html = renderToStaticMarkup(<MarkdownImage src="x.png" alt="a" />);

    expect(html).toContain('loading="lazy"');
    expect(html).toContain('decoding="async"');
    expect(html).toContain('alt="a"');
  });

  it('keeps an explicit width and drops the react-markdown node prop', () => {
    const html = renderToStaticMarkup(<MarkdownImage src="x.png" width="500px" node={{}} />);

    expect(html).toContain('width="500px"');
    expect(html).not.toContain('node=');
  });

  it('keeps a caller-provided loading value', () => {
    const html = renderToStaticMarkup(<MarkdownImage src="x.png" loading="eager" />);

    expect(html).toContain('loading="eager"');
  });
});
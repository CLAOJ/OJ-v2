// lib/seo.ts pulls next-intl/server (ESM) for pageMetadata; this test only
// exercises a pure builder.
jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));

import { editorialMetaValues } from '@/lib/seo';

describe('editorialMetaValues', () => {
  it('uses the problem name when there is one', () => {
    expect(editorialMetaValues('farm', 'Trang trại rau')).toEqual({ code: 'farm', name: 'Trang trại rau' });
  });

  it('falls back to the code when the name is empty or missing', () => {
    expect(editorialMetaValues('farm', '')).toEqual({ code: 'farm', name: 'farm' });
    expect(editorialMetaValues('farm', undefined)).toEqual({ code: 'farm', name: 'farm' });
    expect(editorialMetaValues('farm', null)).toEqual({ code: 'farm', name: 'farm' });
  });
});
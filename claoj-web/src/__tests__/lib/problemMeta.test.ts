// lib/seo.ts pulls next-intl/server (ESM) for pageMetadata; this test only
// exercises a pure builder.
jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));

import { problemMetaValues } from '@/lib/seo';

describe('problemMetaValues', () => {
  it('formats points and the AC rate for the description', () => {
    expect(problemMetaValues({ code: 'triangular', name: 'Số tam giác', points: 1.5, ac_rate: 68.4 }))
      .toEqual({ code: 'triangular', name: 'Số tam giác', points: '1.5', acRate: 68 });
  });

  it('drops the trailing zeros of a whole-point value', () => {
    expect(problemMetaValues({ code: 'aplusb', name: 'A+B', points: 10, ac_rate: 50 }).points).toBe('10');
    expect(problemMetaValues({ code: 'aplusb', name: 'A+B', points: 1, ac_rate: 50 }).points).toBe('1');
  });

  it('uses 0 for a rate that is not a number', () => {
    expect(problemMetaValues({ code: 'x', name: 'X', points: 1, ac_rate: NaN }).acRate).toBe(0);
  });
});
// The component files import lib/seo for SITE_URL, which pulls next-intl/server
// (ESM) for pageMetadata; these tests exercise the pure builders.
jest.mock('next-intl/server', () => ({ getTranslations: jest.fn() }));

import { SITE_URL } from '@/lib/seo';
import { problemJsonLd } from '@/components/seo/ProblemJsonLd';
import { articleJsonLd } from '@/components/seo/ArticleJsonLd';
import { contestJsonLd } from '@/components/seo/ContestJsonLd';
import { personJsonLd } from '@/components/seo/PersonJsonLd';
import type { BlogPostDetail, ContestDetail, ProblemDetail, UserDetail } from '@/types';

const problem: ProblemDetail = {
  id: 1,
  code: 'farm',
  name: 'Trang trại rau',
  description: 'Raise vegetables.',
  is_full_markup: false,
  points: 1.5,
  partial: false,
  user_count: 10,
  ac_rate: 68,
  group: 'Basics',
  is_solved: false,
  is_attempted: false,
  time_limit: 1,
  memory_limit: 256,
  languages: [],
  types: [{ name: 'Toán học' }],
  authors: [{ username: 'nnktrang' }],
};

const avatar = 'https://avatars.example/u/1.png';

const article: BlogPostDetail = {
  id: 7,
  title: 'Nguồn',
  slug: 'mot-so-nguon',
  authors: [{ username: 'nnktrang', avatar_url: avatar }],
  publish_on: '2026-01-02T00:00:00Z',
  summary: 'Vài nguồn học.',
  content: 'Nội dung bài viết.',
  score: 0,
  visible: true,
  sticky: false,
};

const contest: ContestDetail = {
  key: 'c1',
  name: 'Kỳ thi tháng 1',
  start_time: '2026-01-01T00:00:00Z',
  end_time: '2026-01-01T03:00:00Z',
  is_rated: true,
  format: 'ICPC',
  user_count: 5,
  is_joined: false,
  description: 'Thi thử.',
  summary: 'Thi thử.',
  problems: [],
};

const user: UserDetail = {
  username: 'nnktrang',
  display_name: 'Nguyễn Thị Trang',
  about: null,
  avatar_url: avatar,
  points: 10,
  performance_points: 10,
  contribution_points: 0,
  rating: 1200,
  problem_count: 3,
  display_rank: 'Newbie',
  rank: 5,
  rating_rank: 5,
  organizations: [],
  last_access: '2026-01-02T00:00:00Z',
  date_joined: '2025-01-02T00:00:00Z',
};

// Every URL the site builds must be absolute on SITE_URL: during SSR a
// window.location-based origin is empty and yields "/user/x" relative URLs.
// Schema.org vocabulary terms and the avatar (a third-party URL from the API)
// are not site URLs.
function siteUrls(obj: unknown): string[] {
  const found: string[] = [];
  const walk = (value: unknown) => {
    if (typeof value === 'string') {
      if (/^(https?:\/\/|\/)/.test(value) && !value.startsWith('https://schema.org') && value !== avatar) {
        found.push(value);
      }
    } else if (Array.isArray(value)) {
      value.forEach(walk);
    } else if (value && typeof value === 'object') {
      Object.values(value).forEach(walk);
    }
  };
  walk(obj);
  return found;
}

describe('problemJsonLd', () => {
  it('describes an exercise with absolute author URLs and its types', () => {
    const data = problemJsonLd(problem);

    expect(data['@type']).toBe('LearningResource');
    expect(data.name).toBe('farm: Trang trại rau');
    expect(data.url).toBe(`${SITE_URL}/problem/farm`);
    expect(data.inLanguage).toBe('vi');
    expect(data.learningResourceType).toBe('Exercise');
    expect(data.isAccessibleForFree).toBe(true);
    expect(data.provider).toEqual({ '@type': 'Organization', name: 'CLAOJ', url: SITE_URL });
    expect(data.author).toEqual([{ '@type': 'Person', name: 'nnktrang', url: `${SITE_URL}/user/nnktrang` }]);
    expect(data.teaches).toContain('Toán học');
    expect(data.keywords).toContain('Toán học');
    expect(data).not.toHaveProperty('aggregateRating');
    expect(data).not.toHaveProperty('offers');
    expect(data).not.toHaveProperty('applicationCategory');
  });

  it('stays valid JSON with no types or authors', () => {
    const data = problemJsonLd({ ...problem, types: [], authors: [] });

    expect(data).not.toHaveProperty('author');
    expect(data).not.toHaveProperty('teaches');
    expect(data).not.toHaveProperty('keywords');
    expect(JSON.stringify(data)).not.toContain('undefined');
  });
});

describe('site URLs', () => {
  it.each([
    ['articleJsonLd', () => articleJsonLd(article)],
    ['contestJsonLd', () => contestJsonLd(contest)],
    ['personJsonLd', () => personJsonLd(user)],
  ])('%s emits only absolute SITE_URL links', (_name, build) => {
    const urls = siteUrls(build());

    expect(urls.length).toBeGreaterThan(0);
    for (const url of urls) {
      expect(url.startsWith(SITE_URL)).toBe(true);
    }
  });

  it('encodes usernames in profile links', () => {
    expect(personJsonLd({ ...user, username: 'a b&c' }).url).toBe(`${SITE_URL}/user/a%20b%26c`);
  });
});
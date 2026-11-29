import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';
import api from '@/lib/api';
import { cookies } from 'next/headers';
import { notFound } from 'next/navigation';

jest.mock('@/lib/api', () => ({ get: jest.fn() }));
jest.mock('next/headers', () => ({ cookies: jest.fn() }));
jest.mock('next/navigation', () => ({ notFound: jest.fn() }));

const mockedGet = api.get as jest.Mock;
const mockedCookies = cookies as unknown as jest.Mock;
const mockedNotFound = notFound as unknown as jest.Mock;

function cookieJar(names: string[]) {
  return { has: (name: string) => names.includes(name) };
}

beforeEach(() => {
  jest.clearAllMocks();
  mockedCookies.mockResolvedValue(cookieJar([]));
});

describe('fetchPublic', () => {
  it('returns missing on 404', async () => {
    mockedGet.mockRejectedValue({ response: { status: 404 } });

    await expect(fetchPublic('/problem/x')).resolves.toEqual({ data: null, missing: true });
  });

  it('is not missing on 500 or network error', async () => {
    mockedGet.mockRejectedValue({ response: { status: 500 } });
    await expect(fetchPublic('/problem/x')).resolves.toEqual({ data: null, missing: false });

    mockedGet.mockRejectedValue(new Error('ECONNREFUSED'));
    await expect(fetchPublic('/problem/x')).resolves.toEqual({ data: null, missing: false });
  });

  it('returns data', async () => {
    mockedGet.mockResolvedValue({ data: { code: 'x' } });

    await expect(fetchPublic('/problem/x')).resolves.toEqual({ data: { code: 'x' }, missing: false });
  });
});

describe('notFoundForGuest', () => {
  it('calls notFound for guests', async () => {
    await notFoundForGuest(true);

    expect(mockedNotFound).toHaveBeenCalledTimes(1);
  });

  it('spares signed-in users', async () => {
    mockedCookies.mockResolvedValue(cookieJar(['refresh_token']));
    await notFoundForGuest(true);

    await notFoundForGuest(false);

    expect(mockedNotFound).not.toHaveBeenCalled();
  });
});
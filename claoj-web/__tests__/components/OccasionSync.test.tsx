import { render } from '@testing-library/react';
import { OccasionSync } from '@/components/providers/OccasionSync';

const refresh = jest.fn();
const router = { refresh };
jest.mock('next/navigation', () => ({ useRouter: () => router }));
let auth: { user: unknown; loading: boolean };
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => auth }));

const user = (on?: boolean) => ({ id: 1, profile: on === undefined ? undefined : { vietnamese_occasions: on } });
const page = (shown: boolean) => {
    auth = { user: null, loading: true };
    const view = render(<OccasionSync shown={shown} />);
    return (next: typeof auth, nowShown = shown) => {
        auth = next;
        view.rerender(<OccasionSync shown={nowShown} />);
    };
};

beforeEach(() => {
    refresh.mockClear();
});

it('leaves a page alone that was made for the right choice', () => {
    page(false)({ user: user(false), loading: false });
    page(true)({ user: user(true), loading: false });
    page(false)({ user: null, loading: false });
    expect(refresh).not.toHaveBeenCalled();
});

it('follows a login once the profile is known, and a logout', () => {
    const now = page(false);
    now({ user: user(), loading: false });
    expect(refresh).not.toHaveBeenCalled();
    now({ user: user(true), loading: false });
    expect(refresh).toHaveBeenCalledTimes(1);
    now({ user: user(true), loading: false }, true);
    expect(refresh).toHaveBeenCalledTimes(1);
    now({ user: null, loading: false }, true);
    expect(refresh).toHaveBeenCalledTimes(2);
});

it('asks once when the browser refuses the cookie', () => {
    const now = page(false);
    now({ user: user(true), loading: false });
    now({ user: user(true), loading: false });
    expect(refresh).toHaveBeenCalledTimes(1);
});

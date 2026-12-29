import { loginProblem } from '@/lib/loginError';
import vi from '@/i18n/vi.json';

const refused = (data: object) => loginProblem({ response: { data } });

it('has a message for every way the API refuses a sign-in', () => {
    expect(refused({ error: 'invalid username or password' })).toEqual({ key: 'invalidCredentials' });
    expect(refused({ error: 'email not verified' })).toEqual({ key: 'emailNotVerified' });
    expect(refused({ error: 'account_locked', retry_after: 61 })).toEqual({ key: 'locked', values: { minutes: 2 } });
    expect(refused({ error: 'account_banned', ban_reason: 'spam' })).toEqual({ key: 'banned', values: { reason: 'spam' } });
    for (const error of ['invalid username or password', 'invalid TOTP code', 'email not verified', 'account_locked', 'account_banned', 'TOTP required for admin accounts']) {
        expect(vi.Auth).toHaveProperty((refused({ error }) as { key: string }).key);
    }
});

it('keeps other words of the server, and is silent without an answer', () => {
    expect(refused({ error: 'something new' })).toEqual({ text: 'something new' });
    expect(loginProblem(new Error('network'))).toBeNull();
});

interface LoginRefusal {
    error?: string;
    ban_reason?: string;
    /** Seconds. */
    retry_after?: number;
}

type Reason = { key: string; values?: Record<string, string | number> } | { text: string };

/**
 * Why a sign-in was refused: a message key of Auth, or the server's own words
 * for something not listed here. null = no answer from the server.
 */
export function loginProblem(caught: unknown): Reason | null {
    const data = (caught as { response?: { data?: LoginRefusal } } | null)?.response?.data;
    if (!data?.error) return null;
    switch (data.error) {
        case 'invalid username or password':
            return { key: 'invalidCredentials' };
        case 'invalid TOTP code':
            return { key: 'invalidTotpCode' };
        case 'email not verified':
            return { key: 'emailNotVerified' };
        case 'account_locked':
            return { key: 'locked', values: { minutes: Math.max(1, Math.ceil((data.retry_after ?? 0) / 60)) } };
        case 'account_banned':
            return { key: 'banned', values: { reason: data.ban_reason ?? '' } };
        case 'TOTP required for admin accounts':
            return { key: 'staffNeedsTotp' };
        default:
            return { text: data.error };
    }
}

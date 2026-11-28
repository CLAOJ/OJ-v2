import { joinContest } from '@/lib/contestJoin';

const codeRequired = { response: { status: 403, data: { error: 'access code required' } } };

describe('joinContest', () => {
    it('asks for the access code and retries with it', async () => {
        const post = jest.fn().mockRejectedValueOnce(codeRequired).mockResolvedValueOnce({ data: {} });
        await joinContest('c1', 'code?', post, () => 's3cret');
        expect(post).toHaveBeenNthCalledWith(1, '/contest/c1/join', {});
        expect(post).toHaveBeenNthCalledWith(2, '/contest/c1/join', { access_code: 's3cret' });
    });

    it('rethrows when the prompt is cancelled or the error is something else', async () => {
        const post = jest.fn().mockRejectedValue(codeRequired);
        await expect(joinContest('c1', 'code?', post, () => null)).rejects.toBe(codeRequired);
        const other = { response: { status: 403, data: { error: 'banned' } } };
        const post2 = jest.fn().mockRejectedValue(other);
        const ask = jest.fn();
        await expect(joinContest('c1', 'code?', post2, ask)).rejects.toBe(other);
        expect(ask).not.toHaveBeenCalled();
    });
});

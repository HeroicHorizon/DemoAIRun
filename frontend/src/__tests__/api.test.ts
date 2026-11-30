import { afterEach, expect, it, vi } from 'vitest';
import { listUsers, createUser } from '../api/users';

afterEach(() => vi.unstubAllGlobals());

const json = (status: number, body: unknown) =>
  Promise.resolve({ ok: status < 400, status, json: () => Promise.resolve(body) } as Response);

it('maps network failure to the unreachable message', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('failed')));
  await expect(listUsers()).rejects.toThrow('Unable to reach the server. Please try again later.');
});

it('maps 503 to the unreachable message', async () => {
  vi.stubGlobal('fetch', vi.fn().mockReturnValue(json(503, { success: false, error: { message: 'x' } })));
  await expect(listUsers()).rejects.toThrow('Unable to reach the server. Please try again later.');
});

it('maps 409 to the duplicate email message', async () => {
  vi.stubGlobal('fetch', vi.fn().mockReturnValue(json(409, { success: false, error: { message: 'dup' } })));
  await expect(createUser({} as never)).rejects.toThrow('A user with this email already exists.');
});

it('sends search, status and page as query params', async () => {
  const f = vi.fn().mockReturnValue(json(200, { success: true, data: { items: [], page: 2, pageSize: 10, total: 0 } }));
  vi.stubGlobal('fetch', f);
  await listUsers({ search: 'a b', status: 'ACTIVE', page: 2 });
  expect(f.mock.calls[0][0]).toContain('search=a+b&status=ACTIVE&page=2');
});

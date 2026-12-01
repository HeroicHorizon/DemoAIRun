import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import UserList from '../pages/UserList';
import * as api from '../api/users';
import { makeUser, renderAt } from './helpers';

vi.mock('../api/users');

const page = (items: api.User[], total = items.length, p = 1) => ({ items, page: p, pageSize: 10, total });

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(api.listUsers).mockResolvedValue(page([makeUser()]));
});

it('renders user rows', async () => {
  renderAt(<UserList />);
  expect(await screen.findAllByTestId('user-row')).toHaveLength(1);
  expect(screen.getByText('john@example.com')).toBeInTheDocument();
  expect(screen.queryByText('No users found.')).not.toBeInTheDocument();
});

it('shows zero rows and the empty message when nothing matches', async () => {
  vi.mocked(api.listUsers).mockResolvedValue(page([]));
  renderAt(<UserList />);
  expect(await screen.findByText('No users found.')).toBeInTheDocument();
  expect(screen.queryAllByTestId('user-row')).toHaveLength(0);
});

it('passes search and status filter to the API', async () => {
  renderAt(<UserList />);
  await screen.findAllByTestId('user-row');
  const u = userEvent.setup();
  await u.type(screen.getByLabelText('Search'), 'jo');
  await waitFor(() => expect(api.listUsers).toHaveBeenLastCalledWith(expect.objectContaining({ search: 'jo' })));
  await u.selectOptions(screen.getByLabelText('Status filter'), 'INACTIVE');
  await waitFor(() =>
    expect(api.listUsers).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'INACTIVE', page: 1 })));
});

it('requests page 2 when Next is clicked', async () => {
  vi.mocked(api.listUsers).mockResolvedValue(page([makeUser()], 25));
  renderAt(<UserList />);
  await screen.findAllByTestId('user-row');
  await userEvent.click(screen.getByText('Next'));
  await waitFor(() => expect(api.listUsers).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 })));
});

it('deletes after confirmation', async () => {
  vi.mocked(api.deleteUser).mockResolvedValue({ deleted: true });
  renderAt(<UserList />);
  const row = await screen.findByTestId('user-row');
  await userEvent.click(within(row).getByText('Delete'));
  await userEvent.click(within(screen.getByRole('dialog')).getByText('Confirm'));
  await waitFor(() => expect(api.deleteUser).toHaveBeenCalledWith(makeUser().id));
});

it('sends no delete request when cancelled', async () => {
  renderAt(<UserList />);
  const row = await screen.findByTestId('user-row');
  await userEvent.click(within(row).getByText('Delete'));
  await userEvent.click(within(screen.getByRole('dialog')).getByText('Cancel'));
  expect(api.deleteUser).not.toHaveBeenCalled();
  expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});

it('toggles status via the status API', async () => {
  vi.mocked(api.setUserStatus).mockResolvedValue(makeUser({ status: 'INACTIVE' }));
  renderAt(<UserList />);
  const row = await screen.findByTestId('user-row');
  await userEvent.click(within(row).getByText('Deactivate'));
  await waitFor(() => expect(api.setUserStatus).toHaveBeenCalledWith(makeUser().id, 'INACTIVE'));
});

it('shows the unreachable notification when the API fails', async () => {
  vi.mocked(api.listUsers).mockRejectedValue(new Error('Unable to reach the server. Please try again later.'));
  renderAt(<UserList />);
  expect(await screen.findByRole('alert')).toHaveTextContent('Unable to reach the server. Please try again later.');
});

describe('Export CSV', () => {
  beforeEach(() => {
    URL.createObjectURL = vi.fn(() => 'blob:x');
    URL.revokeObjectURL = vi.fn();
  });

  it('calls exportUsersCsv with the current filters', async () => {
    vi.mocked(api.exportUsersCsv).mockResolvedValue(new Blob(['x']));
    renderAt(<UserList />);
    await screen.findAllByTestId('user-row');
    const u = userEvent.setup();
    await u.selectOptions(screen.getByLabelText('Status filter'), 'ACTIVE');
    await u.type(screen.getByLabelText('Search'), 'jo');
    await u.click(screen.getByText('Export CSV'));
    await waitFor(() => expect(api.exportUsersCsv).toHaveBeenCalledWith({ search: 'jo', status: 'ACTIVE' }));
    await waitFor(() => expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:x'));
  });

  it('shows an error notification when export fails', async () => {
    vi.mocked(api.exportUsersCsv).mockRejectedValue(new Error('export boom'));
    renderAt(<UserList />);
    await screen.findAllByTestId('user-row');
    await userEvent.click(screen.getByText('Export CSV'));
    expect(await screen.findByText('export boom')).toBeInTheDocument();
  });
});

import { beforeEach, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import UserForm from '../pages/UserForm';
import * as api from '../api/users';
import { ApiError, DUPLICATE_EMAIL_MESSAGE } from '../api/client';
import { makeUser, renderAt } from './helpers';

vi.mock('../api/users');

beforeEach(() => vi.resetAllMocks());

async function fill(email = 'a@b.com') {
  const u = userEvent.setup();
  await u.type(screen.getByLabelText('First Name'), 'John');
  await u.type(screen.getByLabelText('Last Name'), 'Doe');
  await u.type(screen.getByLabelText('Email'), email);
  await u.type(screen.getByLabelText('Department'), 'Eng');
  await u.type(screen.getByLabelText('Designation'), 'SE');
  return u;
}

it('shows required errors and sends no request', async () => {
  renderAt(<UserForm />);
  await userEvent.click(screen.getByText('Save'));
  expect(await screen.findByText('First Name is required')).toBeInTheDocument();
  expect(screen.getByText('Designation is required')).toBeInTheDocument();
  expect(api.createUser).not.toHaveBeenCalled();
});

it('shows an invalid email error', async () => {
  renderAt(<UserForm />);
  const u = await fill('not-an-email');
  await u.click(screen.getByText('Save'));
  expect(await screen.findByText('Email is invalid')).toBeInTheDocument();
  expect(api.createUser).not.toHaveBeenCalled();
});

it('submits valid data', async () => {
  vi.mocked(api.createUser).mockResolvedValue(makeUser());
  renderAt(<UserForm />);
  const u = await fill();
  await u.click(screen.getByText('Save'));
  await waitFor(() => expect(api.createUser).toHaveBeenCalledTimes(1));
  expect(vi.mocked(api.createUser).mock.calls[0][0]).toMatchObject({ email: 'a@b.com', firstName: 'John' });
});

it('shows the duplicate email message on 409', async () => {
  vi.mocked(api.createUser).mockRejectedValue(new ApiError(DUPLICATE_EMAIL_MESSAGE, 409));
  renderAt(<UserForm />);
  const u = await fill();
  await u.click(screen.getByText('Save'));
  expect(await screen.findByText('A user with this email already exists.')).toBeInTheDocument();
});

it('loads and updates an existing user in edit mode', async () => {
  vi.mocked(api.getUser).mockResolvedValue(makeUser());
  vi.mocked(api.updateUser).mockResolvedValue(makeUser({ firstName: 'Jane' }));
  renderAt(<UserForm />, '/users/abc/edit', '/users/:id/edit');
  const first = await screen.findByDisplayValue('John');
  const u = userEvent.setup();
  await u.clear(first);
  await u.type(first, 'Jane');
  await u.click(screen.getByText('Save'));
  await waitFor(() => expect(api.updateUser).toHaveBeenCalled());
  expect(vi.mocked(api.updateUser).mock.calls[0][0]).toBe('abc');
  expect(vi.mocked(api.updateUser).mock.calls[0][1].firstName).toBe('Jane');
});

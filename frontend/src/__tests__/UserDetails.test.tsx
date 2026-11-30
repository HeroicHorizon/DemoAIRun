import { expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import UserDetails from '../pages/UserDetails';
import * as api from '../api/users';
import { makeUser, renderAt } from './helpers';

vi.mock('../api/users');

it('renders the user details', async () => {
  vi.mocked(api.getUser).mockResolvedValue(makeUser());
  renderAt(<UserDetails />, '/users/abc', '/users/:id');
  expect(await screen.findByText('john@example.com')).toBeInTheDocument();
  expect(screen.getByText('Engineering')).toBeInTheDocument();
  expect(screen.getByText('ACTIVE')).toBeInTheDocument();
});

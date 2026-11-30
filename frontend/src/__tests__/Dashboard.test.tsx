import { expect, it, vi } from 'vitest';
import { screen } from '@testing-library/react';
import Dashboard from '../pages/Dashboard';
import * as api from '../api/users';
import { renderAt } from './helpers';

vi.mock('../api/users');

it('renders total, active and inactive counts', async () => {
  vi.mocked(api.getStats).mockResolvedValue({ total: 7, active: 5, inactive: 2 });
  renderAt(<Dashboard />);
  expect(await screen.findByText('7')).toBeInTheDocument();
  expect(screen.getByTestId('active')).toHaveTextContent('5');
  expect(screen.getByTestId('inactive')).toHaveTextContent('2');
});

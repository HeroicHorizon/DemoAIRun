import { ReactElement } from 'react';
import { render } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { NotificationProvider } from '../components/Notifications';
import type { User } from '../api/users';

export function renderAt(ui: ReactElement, path = '/', route = '/') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <NotificationProvider>
        <Routes>
          <Route path={route} element={ui} />
          <Route path="*" element={<div>other page</div>} />
        </Routes>
      </NotificationProvider>
    </MemoryRouter>,
  );
}

export const makeUser = (over: Partial<User> = {}): User => ({
  id: '64b7f0c2a1b2c3d4e5f60718',
  firstName: 'John',
  lastName: 'Doe',
  email: 'john@example.com',
  phone: '+911234567890',
  department: 'Engineering',
  designation: 'Engineer',
  status: 'ACTIVE',
  createdAt: '2026-10-30T10:00:00Z',
  updatedAt: '2026-10-30T10:00:00Z',
  ...over,
});

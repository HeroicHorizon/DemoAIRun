import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { deleteUser, exportUsersCsv, listUsers, ListResult, setUserStatus, Status, User } from '../api/users';
import ConfirmDialog from '../components/ConfirmDialog';
import { useNotify } from '../components/Notifications';

const PAGE_SIZE = 10;
const fmt = (s: string) => new Date(s).toLocaleString();

export default function UserList() {
  const notify = useNotify();
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState<Status | ''>('');
  const [page, setPage] = useState(1);
  const [result, setResult] = useState<ListResult | null>(null);
  const [toDelete, setToDelete] = useState<User | null>(null);

  const load = useCallback(() => {
    listUsers({ search, status, page, pageSize: PAGE_SIZE })
      .then(setResult)
      .catch((e) => notify('error', e.message));
  }, [search, status, page, notify]);

  useEffect(load, [load]);

  const totalPages = result ? Math.max(1, Math.ceil(result.total / result.pageSize)) : 1;

  async function toggle(u: User) {
    const next: Status = u.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE';
    try {
      await setUserStatus(u.id, next);
      notify('success', `User ${next === 'ACTIVE' ? 'activated' : 'deactivated'}.`);
      load();
    } catch (e: any) {
      notify('error', e.message);
    }
  }

  async function exportCsv() {
    try {
      const blob = await exportUsersCsv({ search, status });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'users.csv';
      a.click();
      URL.revokeObjectURL(url);
    } catch (e: any) {
      notify('error', e.message);
    }
  }

  async function confirmDelete() {
    if (!toDelete) return;
    const u = toDelete;
    setToDelete(null);
    try {
      await deleteUser(u.id);
      notify('success', 'User deleted.');
      load();
    } catch (e: any) {
      notify('error', e.message);
    }
  }

  return (
    <section>
      <div className="toolbar">
        <h1>User Management</h1>
        <Link className="button" to="/users/new">Add User</Link>
      </div>
      <div className="toolbar">
        <input
          aria-label="Search"
          placeholder="Search by name or email"
          value={search}
          onChange={(e) => { setSearch(e.target.value); setPage(1); }}
        />
        <select
          aria-label="Status filter"
          value={status}
          onChange={(e) => { setStatus(e.target.value as Status | ''); setPage(1); }}
        >
          <option value="">All</option>
          <option value="ACTIVE">ACTIVE</option>
          <option value="INACTIVE">INACTIVE</option>
        </select>
        <button onClick={exportCsv}>Export CSV</button>
      </div>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>User ID</th><th>First Name</th><th>Last Name</th><th>Email Address</th>
              <th>Phone Number</th><th>Department</th><th>Designation</th><th>Status</th>
              <th>Created Date</th><th>Updated Date</th><th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {result?.items.map((u) => (
              <tr key={u.id} data-testid="user-row">
                <td>{u.id}</td><td>{u.firstName}</td><td>{u.lastName}</td><td>{u.email}</td>
                <td>{u.phone}</td><td>{u.department}</td><td>{u.designation}</td><td>{u.status}</td>
                <td>{fmt(u.createdAt)}</td><td>{fmt(u.updatedAt)}</td>
                <td className="actions">
                  <Link to={`/users/${u.id}`}>View</Link>
                  <Link to={`/users/${u.id}/edit`}>Edit</Link>
                  <button onClick={() => toggle(u)}>{u.status === 'ACTIVE' ? 'Deactivate' : 'Activate'}</button>
                  <button className="danger" onClick={() => setToDelete(u)}>Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {result && result.items.length === 0 && <p className="empty">No users found.</p>}
      </div>
      <div className="pager">
        <button disabled={page <= 1} onClick={() => setPage(page - 1)}>Previous</button>
        <span>Page {page} of {totalPages}</span>
        <button disabled={page >= totalPages} onClick={() => setPage(page + 1)}>Next</button>
      </div>
      {toDelete && (
        <ConfirmDialog
          message={`Delete ${toDelete.firstName} ${toDelete.lastName}? This cannot be undone.`}
          onConfirm={confirmDelete}
          onCancel={() => setToDelete(null)}
        />
      )}
    </section>
  );
}

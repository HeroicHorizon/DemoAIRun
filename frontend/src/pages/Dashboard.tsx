import { useEffect, useState } from 'react';
import { getStats, Stats } from '../api/users';
import { useNotify } from '../components/Notifications';

export default function Dashboard() {
  const [stats, setStats] = useState<Stats | null>(null);
  const notify = useNotify();

  useEffect(() => {
    getStats().then(setStats).catch((e) => notify('error', e.message));
  }, [notify]);

  return (
    <section>
      <h1>Dashboard</h1>
      <div className="cards">
        <div className="card"><span>Total users</span><strong data-testid="total">{stats?.total ?? '-'}</strong></div>
        <div className="card"><span>Active users</span><strong data-testid="active">{stats?.active ?? '-'}</strong></div>
        <div className="card"><span>Inactive users</span><strong data-testid="inactive">{stats?.inactive ?? '-'}</strong></div>
      </div>
    </section>
  );
}

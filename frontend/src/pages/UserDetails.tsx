import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { getUser, User } from '../api/users';
import { useNotify } from '../components/Notifications';

export default function UserDetails() {
  const { id = '' } = useParams();
  const notify = useNotify();
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    getUser(id).then(setUser).catch((e) => notify('error', e.message));
  }, [id, notify]);

  if (!user) return <p>Loading...</p>;
  const rows: [string, string][] = [
    ['User ID', user.id], ['First Name', user.firstName], ['Last Name', user.lastName],
    ['Email Address', user.email], ['Phone Number', user.phone], ['Department', user.department],
    ['Designation', user.designation], ['Status', user.status],
    ['Created Date', new Date(user.createdAt).toLocaleString()],
    ['Updated Date', new Date(user.updatedAt).toLocaleString()],
  ];
  return (
    <section>
      <h1>User Details</h1>
      <dl>
        {rows.map(([k, v]) => (
          <div key={k} className="detail"><dt>{k}</dt><dd>{v}</dd></div>
        ))}
      </dl>
      <Link className="button" to={`/users/${user.id}/edit`}>Edit</Link>
      <Link to="/users">Back</Link>
    </section>
  );
}

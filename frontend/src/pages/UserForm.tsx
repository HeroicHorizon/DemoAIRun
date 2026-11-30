import { FormEvent, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { ApiError } from '../api/client';
import { createUser, getUser, updateUser, UserInput } from '../api/users';
import { useNotify } from '../components/Notifications';

const empty: UserInput = { firstName: '', lastName: '', email: '', phone: '', department: '', designation: '' };
const labels: Record<keyof UserInput, string> = {
  firstName: 'First Name', lastName: 'Last Name', email: 'Email', phone: 'Phone',
  department: 'Department', designation: 'Designation',
};
const required: (keyof UserInput)[] = ['firstName', 'lastName', 'email', 'department', 'designation'];
const emailRe = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function validate(v: UserInput): Partial<Record<keyof UserInput, string>> {
  const errs: Partial<Record<keyof UserInput, string>> = {};
  for (const k of required) if (!v[k].trim()) errs[k] = `${labels[k]} is required`;
  if (!errs.email && !emailRe.test(v.email.trim())) errs.email = 'Email is invalid';
  return errs;
}

export default function UserForm() {
  const { id } = useParams();
  const navigate = useNavigate();
  const notify = useNotify();
  const [values, setValues] = useState<UserInput>(empty);
  const [errors, setErrors] = useState<Partial<Record<keyof UserInput, string>>>({});
  const [formError, setFormError] = useState('');

  useEffect(() => {
    if (!id) return;
    getUser(id)
      .then(({ firstName, lastName, email, phone, department, designation }) =>
        setValues({ firstName, lastName, email, phone, department, designation }))
      .catch((e) => notify('error', e.message));
  }, [id, notify]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    setFormError('');
    const errs = validate(values);
    setErrors(errs);
    if (Object.keys(errs).length) return;
    try {
      if (id) await updateUser(id, values);
      else await createUser(values);
      notify('success', id ? 'User updated.' : 'User created.');
      navigate('/users');
    } catch (err) {
      const apiErr = err as ApiError;
      if (apiErr.status === 400 && Object.keys(apiErr.fields).length) setErrors(apiErr.fields);
      else if (apiErr.status === 409) setFormError(apiErr.message);
      else notify('error', apiErr.message);
    }
  }

  return (
    <section>
      <h1>{id ? 'Edit User' : 'Add User'}</h1>
      <form onSubmit={submit} noValidate>
        {(Object.keys(labels) as (keyof UserInput)[]).map((k) => (
          <div className="field" key={k}>
            <label htmlFor={k}>{labels[k]}</label>
            <input id={k} value={values[k]} onChange={(e) => setValues({ ...values, [k]: e.target.value })} />
            {errors[k] && <span className="error" role="alert">{errors[k]}</span>}
          </div>
        ))}
        {formError && <p className="error" role="alert">{formError}</p>}
        <button type="submit">Save</button>
        <button type="button" onClick={() => navigate('/users')}>Cancel</button>
      </form>
    </section>
  );
}

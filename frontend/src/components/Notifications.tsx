import { createContext, ReactNode, useCallback, useContext, useState } from 'react';

type Kind = 'success' | 'error';
interface Note {
  id: number;
  kind: Kind;
  message: string;
}
interface Ctx {
  notify: (kind: Kind, message: string) => void;
}

const NotificationContext = createContext<Ctx>({ notify: () => {} });
export const useNotify = () => useContext(NotificationContext).notify;

let nextId = 1;

export function NotificationProvider({ children }: { children: ReactNode }) {
  const [notes, setNotes] = useState<Note[]>([]);
  const notify = useCallback((kind: Kind, message: string) => {
    const id = nextId++;
    setNotes((n) => [...n, { id, kind, message }]);
    setTimeout(() => setNotes((n) => n.filter((x) => x.id !== id)), 5000);
  }, []);
  return (
    <NotificationContext.Provider value={{ notify }}>
      {children}
      <div className="toasts" aria-live="polite">
        {notes.map((n) => (
          <div key={n.id} role={n.kind === 'error' ? 'alert' : 'status'} className={`toast ${n.kind}`}>
            {n.message}
          </div>
        ))}
      </div>
    </NotificationContext.Provider>
  );
}

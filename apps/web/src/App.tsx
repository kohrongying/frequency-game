import { useCallback, useEffect, useState } from 'react';
import { signIn } from './firebase';
import { Main } from './screens/Main';
import { Room } from './Room';

const codeInUrl = () => window.location.pathname.slice(1).toUpperCase();

export default function App() {
  const [uid, setUid] = useState<string | null>(null);
  const [error, setError] = useState('');
  const [code, setCode] = useState(codeInUrl);
  // A room in the link is tried first, so that a refresh goes back to the same seat.
  const [inside, setInside] = useState(code !== '');

  useEffect(() => {
    signIn().then(
      (user) => setUid(user.uid),
      () => setError('Could not sign in. Check your connection, then reload.'),
    );
  }, []);

  const go = useCallback((next: string) => {
    window.history.replaceState(null, '', `/${next}`);
    setCode(next);
    setInside(next !== '');
  }, []);
  const onOut = useCallback(() => setInside(false), []);

  if (!inside || error) return <Main code={code} error={error} onEnter={go} />;
  if (!uid) return <main className="screen dark" aria-busy="true" />;
  return <Room code={code} uid={uid} onOut={onOut} onLeave={() => go('')} />;
}

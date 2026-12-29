import { useState } from 'react';
import { createRoom, joinRoom } from '../api';
import { Arrow, Marker, Scale } from '../scale';

interface Props {
  code: string;
  error: string;
  onEnter: (code: string) => void;
}

export function Main({ code: linked, error: signInError, onEnter }: Props) {
  const [name, setName] = useState('');
  const [code, setCode] = useState(linked);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const enter = async (getCode: () => Promise<string>) => {
    setBusy(true);
    setError('');
    try {
      onEnter(await getCode());
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  };
  const join = async () => {
    if (code.length !== 4) throw new Error('Room codes have 4 letters.');
    await joinRoom(code, name);
    return code;
  };

  return (
    <main className="screen dark main">
      <Scale>
        <Marker at={68} />
        <g transform="translate(-9 8)">
          <Arrow at={68} />
        </g>
      </Scale>
      <h1>Frequency</h1>
      <p className="soft intro">
        Give an answer that lands on the right spot. See if the group is tuned in to you.
      </p>
      <form
        className="bottom"
        onSubmit={(e) => {
          e.preventDefault();
          enter(join);
        }}
      >
        <div className="field">
          <label htmlFor="name">Your name</label>
          <input
            id="name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            autoComplete="nickname"
            maxLength={20}
          />
        </div>
        <div className="field">
          <label htmlFor="code">Room code</label>
          <input
            id="code"
            className="code"
            value={code}
            onChange={(e) => setCode(e.target.value.toUpperCase().replace(/[^A-Z]/g, ''))}
            placeholder="4 letters"
            maxLength={4}
            autoCapitalize="characters"
            autoComplete="off"
          />
        </div>
        {(error || signInError) && <p role="alert">{error || signInError}</p>}
        <button className="primary" disabled={busy}>
          Join room
        </button>
        <button
          type="button"
          className="outline"
          disabled={busy}
          onClick={() => enter(() => createRoom(name))}
        >
          Host a new game
        </button>
      </form>
    </main>
  );
}

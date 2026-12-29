import { useState } from 'react';
import { PlayerList } from '../PlayerList';
import type { ScreenProps } from '../Room';
import { inOrder, plural } from '../words';

const TIMERS = [
  { key: 'writeSeconds', name: 'Writing', options: [60, 90, 120] },
  { key: 'guessSeconds', name: 'Guessing', options: [20, 30, 45] },
] as const;

export function Lobby(props: ScreenProps & { code: string }) {
  const { uid, room, isHost, hostName, commands, run, leave, code } = props;
  const [shared, setShared] = useState(false);
  const ids = inOrder(room.players);

  const share = async () => {
    const url = window.location.href;
    if (navigator.share) {
      await navigator.share({ title: 'Frequency', url }).catch(() => {}); // closed without sharing
    } else if (navigator.clipboard) {
      await navigator.clipboard.writeText(url);
      setShared(true);
    } else {
      window.prompt('Copy this link', url);
    }
  };
  const note = (id: string) =>
    [id === uid && 'You', id === room.hostUid && 'host'].filter(Boolean).join(', ');

  return (
    <main className="screen light lobby">
      <div className="top">
        <div>
          <div className="kicker">Room code</div>
          <h1>{code}</h1>
        </div>
        <button className="outline small" onClick={share}>
          {shared ? 'Link copied' : 'Share link'}
        </button>
      </div>
      <div className="row heading">
        <h2>{plural(ids.length, 'player')} in</h2>
        <button className="text" onClick={leave}>
          Leave room
        </button>
      </div>
      <PlayerList players={room.players} ids={ids} note={note} />
      <h2>Timers</h2>
      {TIMERS.map(({ key, name, options }) => (
        <div className="row timer" key={key}>
          <span id={key}>{name}</span>
          <div role="group" aria-labelledby={key}>
            {options.map((seconds) => (
              <button
                key={seconds}
                aria-pressed={room.settings[key] === seconds}
                disabled={!isHost}
                onClick={() => run(commands.settings({ ...room.settings, [key]: seconds }))}
              >
                {seconds}s
              </button>
            ))}
          </div>
        </div>
      ))}
      <div className="bottom">
        {isHost ? (
          <button className="primary" onClick={() => run(commands.start())}>
            Start with {plural(ids.length, 'player')}
          </button>
        ) : (
          <p className="waiting">Waiting for {hostName} to start</p>
        )}
      </div>
    </main>
  );
}

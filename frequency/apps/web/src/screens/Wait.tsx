import { PlayerList } from '../PlayerList';
import type { ScreenProps } from '../Room';
import type { Card } from '../types';
import { inOrder, numberWord } from '../words';

export function Wait(props: ScreenProps & { card: Card | null; onEdit: () => void }) {
  const { uid, room, now, isHost, commands, run, card, onEdit } = props;
  const ids = inOrder(room.players);
  const left = Math.max(0, room.deadline - now);
  const writing = ids.filter((id) => !room.players[id].sent && !room.players[id].left).length;
  const playing = uid in room.players;
  const note = (id: string) => {
    const player = room.players[id];
    return player.sent ? 'Sent' : player.left ? 'Left' : 'Writing';
  };

  return (
    <main className="screen dark wait">
      <div className="row progress">
        <div className="bar" aria-hidden>
          <div style={{ width: `${Math.min(100, left / (room.settings.writeSeconds * 10))}%` }} />
        </div>
        <span>{Math.ceil(left / 1000)}s left</span>
      </div>
      <h1>
        {playing ? 'Answer sent.' : "You're in the next game."} {numberWord(writing)} still writing.
      </h1>
      <PlayerList
        players={room.players}
        ids={ids}
        note={note}
        suffix={(id) => (id === uid ? ' (you)' : '')}
      />
      {playing && (
        <div className="wrote">
          <div className="kicker">You wrote</div>
          <div className="answer">{card?.answer}</div>
        </div>
      )}
      <div className="bottom">
        {isHost && (
          <button className="primary" onClick={() => run(commands.endEarly())}>
            Start guessing without them
          </button>
        )}
        {playing && (
          <button className="outline" onClick={onEdit}>
            Edit my answer
          </button>
        )}
      </div>
    </main>
  );
}

import { useEffect, useState } from 'react';
import type { ScreenProps } from '../Room';
import { Arrow, Marker, Scale, Seconds } from '../scale';
import { TurnTop } from '../TurnTop';
import type { Card, Needle } from '../types';
import { useMarker } from '../useMarker';

interface Props extends ScreenProps {
  code: string;
  card: Card | null;
  needle: Needle | null;
}

/** Guessing, for guessers, for the author, and for anyone waiting for the next game. */
export function Guess({ uid, room, now, commands, run, leave, code, card, needle }: Props) {
  const turn = room.turn!;
  const isAuthor = uid === turn.authorUid;
  const marker = useMarker(code, uid, room, needle);
  const [focused, setFocused] = useState(false);
  const left = Math.max(0, Math.ceil((room.deadline - now) / 1000));
  const canGuess = !isAuthor && uid in room.players && left > 0;

  // A lock holds only while the marker is exactly where it was locked.
  const lock = room.lock;
  const locking = !!lock && lock.grab === marker.grab && lock.value === marker.value;
  const count = locking ? Math.max(0, Math.ceil((lock.endsAt - now) / 1000)) : 0;
  const lockedIn = locking && count === 0;
  const { phaseId } = room;
  useEffect(() => {
    if (!lockedIn || !(uid in room.players)) return;
    commands.advance().catch(() => {});
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once each time a countdown ends
  }, [lockedIn, phaseId]);

  const over = lockedIn || left === 0;
  const status = lockedIn
    ? 'Locked in for the group.'
    : left === 0
      ? 'Time is up.'
      : locking
        ? `Locking in ${count}.`
        : '';

  return (
    <main className="screen dark guess">
      <TurnTop room={room} uid={uid} leave={leave} />
      <h1 className="answer">{turn.answer}</h1>
      <Scale
        label={
          canGuess
            ? undefined
            : `The group's marker is at ${marker.value}, from ${turn.low} at 0 to ${turn.high} at 100.${isAuthor && card ? ` Your arrow is at ${card.target}.` : ''}`
        }
        className="low"
        low={turn.low}
        high={turn.high}
        centre={<Seconds left={left} />}
        handlers={canGuess && !over ? marker.handlers : undefined}
        input={
          canGuess && (
            <input
              type="range"
              min={0}
              max={100}
              value={marker.value}
              disabled={over}
              onChange={(e) => marker.nudge(Number(e.target.value))}
              onFocus={() => setFocused(true)}
              onBlur={() => setFocused(false)}
              aria-label={`The group's guess, from ${turn.low} at 0 to ${turn.high} at 100`}
            />
          )
        }
      >
        <g className={focused ? 'focused' : undefined}>
          <Marker at={marker.value} held={marker.holding} grip />
        </g>
        {isAuthor && card && <Arrow at={card.target} />}
      </Scale>
      {isAuthor || !(uid in room.players) ? (
        <div className="aside">
          <h2>{isAuthor ? 'Poker face.' : "You're in the next game."}</h2>
          <p className="soft" role="status">
            {status ||
              (isAuthor
                ? "You can watch the group move, but they can't see your arrow."
                : 'Watch this one until then.')}
          </p>
        </div>
      ) : (
        <div className="controls">
          <p className="soft" role="status">
            {locking && !over
              ? `${status} Move it to cancel.`
              : status || 'One scale for everyone. Drag it any time.'}
          </p>
          {locking && !over ? (
            <button className="outline strong" onClick={marker.hold}>
              Wait, keep talking
            </button>
          ) : (
            <button
              className="primary"
              disabled={over}
              onClick={() => run(marker.settled().then(commands.lock))}
            >
              We agree on this spot
            </button>
          )}
        </div>
      )}
    </main>
  );
}

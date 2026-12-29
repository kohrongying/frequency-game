import type { ScreenProps } from '../Room';
import { Arc, Arrow, Marker, Scale } from '../scale';
import { TurnTop } from '../TurnTop';
import { gapLine } from '../words';

export function Reveal({ uid, room, isHost, commands, run, leave }: ScreenProps) {
  const turn = room.turn!;
  const { target, guess, points, nextAuthorUid } = room.result!;
  const possessive = (id: string) => (id === uid ? 'Your' : `${room.players[id].name}'s`);
  const next = !nextAuthorUid
    ? 'See the group total'
    : `Next: ${nextAuthorUid === uid ? 'your' : possessive(nextAuthorUid)} answer`;

  return (
    <main className="screen coral reveal">
      <TurnTop room={room} uid={uid} leave={leave} />
      <div className="answer">{turn.answer}</div>
      <Scale
        className="low"
        label={`The arrow was at ${target} and the group's guess was ${guess}, from ${turn.low} at 0 to ${turn.high} at 100.`}
        low={turn.low}
        high={turn.high}
        centre={
          <h1>
            <span className="points">{points}</span>
            <span>{points === 1 ? 'point' : 'points'}</span>
          </h1>
        }
      >
        {target !== guess && (
          <Arc className="gap" from={Math.min(target, guess)} to={Math.max(target, guess)} />
        )}
        <Marker at={guess} small />
        <Arrow at={target} />
      </Scale>
      <p className="gap-line">{gapLine(Math.abs(target - guess))}</p>
      <div className="legend">
        <span>
          <svg aria-hidden width="22" height="26" viewBox="0 0 22 26">
            <path d="M11 3 L20 15 L2 15 Z" strokeWidth="3" strokeLinejoin="round" />
            <line x1="11" y1="14" x2="11" y2="23" strokeWidth="6" strokeLinecap="round" />
          </svg>
          {possessive(turn.authorUid)} arrow
        </span>
        <span>
          <svg aria-hidden width="26" height="26" viewBox="0 0 26 26">
            <circle cx="13" cy="13" r="10" strokeWidth="4" />
          </svg>
          Our guess
        </span>
      </div>
      <div className="row total">
        <span>Group total</span>
        <strong>
          {room.groupScore} of {room.scoredTurns * 10}
        </strong>
      </div>
      {isHost ? (
        <button className="primary" onClick={() => run(commands.endEarly())}>
          {next}
        </button>
      ) : (
        <p className="waiting">{nextAuthorUid ? next : 'Next: the group total'}</p>
      )}
    </main>
  );
}

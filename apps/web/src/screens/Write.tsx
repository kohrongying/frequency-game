import { useEffect, useState } from 'react';
import type { ScreenProps } from '../Room';
import { Arrow, Scale, Seconds } from '../scale';
import type { Card } from '../types';
import { arrowHint } from '../words';

export function Write(props: ScreenProps & { card: Card; onSent: () => void }) {
  const { uid, room, now, commands, run, card, onSent } = props;
  const [draft, setDraft] = useState(card.answer ?? '');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const left = Math.max(0, Math.ceil((room.deadline - now) / 1000));
  const timeUp = left === 0;

  const send = () => {
    setBusy(true);
    setError('');
    commands
      .answer(draft)
      .then(onSent, (e: Error) => setError(e.message))
      .finally(() => setBusy(false));
  };

  // An unsent draft still counts if it arrives just after time runs out.
  useEffect(() => {
    if (timeUp && draft.trim() !== '') commands.answer(draft).then(onSent, () => {});
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, with the draft as it stood
  }, [timeUp]);

  return (
    <main className="screen dark write">
      <h1>What belongs at the arrow?</h1>
      <Scale
        label={`Scale from ${card.low} at 0 to ${card.high} at 100. Your arrow is at ${card.target}.`}
        low={card.low}
        high={card.high}
        centre={<Seconds left={left} />}
      >
        <Arrow at={card.target} />
      </Scale>
      <div className="row hint">
        <p className="soft">
          {arrowHint(card.low, card.high, card.target)} Nobody else sees your arrow.
        </p>
        {!room.players[uid].sent && (
          <button
            className="text"
            disabled={busy || timeUp}
            onClick={() => {
              setBusy(true);
              run(commands.refresh()).finally(() => setBusy(false));
            }}
          >
            New category
          </button>
        )}
      </div>
      <form
        className="bottom"
        onSubmit={(e) => {
          e.preventDefault();
          send();
        }}
      >
        <label htmlFor="answer">Your answer</label>
        <textarea
          id="answer"
          rows={3}
          value={draft}
          readOnly={timeUp}
          aria-describedby="rules"
          onChange={(e) => {
            setDraft(e.target.value);
            setError('');
          }}
        />
        <p id="rules" className={error ? 'error' : 'soft'} role={error ? 'alert' : undefined}>
          {error || "Any length. No numbers, and don't use either end word."}
        </p>
        <button className="primary" disabled={busy || timeUp || draft.trim() === ''}>
          Send answer
        </button>
      </form>
    </main>
  );
}

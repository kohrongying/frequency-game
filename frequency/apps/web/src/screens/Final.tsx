import type { ScreenProps } from '../Room';
import { Arc, Scale } from '../scale';
import { numberWord } from '../words';

export function Final({ room, isHost, hostName, commands, run, leave }: ScreenProps) {
  const { groupScore, scoredTurns } = room;
  const best = scoredTurns * 10;
  return (
    <main className="screen light final">
      <h1>Group total</h1>
      <p className="soft">
        {numberWord(scoredTurns)} {scoredTurns === 1 ? 'answer' : 'answers'}, one score for
        everyone.
      </p>
      <Scale
        className="low"
        low={0}
        high={best}
        centre={
          <>
            <span className="score">{groupScore}</span>
            <span className="unit">out of {best}</span>
          </>
        }
      >
        {groupScore > 0 && <Arc className="earned" from={0} to={(groupScore / best) * 100} />}
      </Scale>
      <div className="bottom">
        {isHost ? (
          <button className="primary" onClick={() => run(commands.again())}>
            Play again, same room
          </button>
        ) : (
          <p className="waiting">{hostName} can start another game</p>
        )}
        <button className="outline" onClick={leave}>
          Leave room
        </button>
      </div>
    </main>
  );
}

import type { PublicRoom } from './types';
import { turnLine } from './words';

export function TurnTop(props: { room: PublicRoom; uid: string; leave: () => void }) {
  return (
    <div className="row turn-top">
      <span>{turnLine(props.room, props.uid)}</span>
      <button className="text" onClick={props.leave}>
        Leave
      </button>
    </div>
  );
}

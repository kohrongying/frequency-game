import type { ReactNode } from 'react';
import type { Player } from './types';

// The first five are from the design. The rest cover rooms of up to twelve.
const COLORS =
  '#FF8A66 #FFD05C #8FC7FF #F4A8D8 #8ADBB0 #C9B2FF #FFB36B #7FE0E0 #E8E07A #FF9FA8 #B5D96C #D9C3A5'.split(
    ' ',
  );

interface Props {
  players: Record<string, Player>;
  ids: string[];
  note: (id: string) => ReactNode;
  suffix?: (id: string) => string;
}

export function PlayerList({ players, ids, note, suffix }: Props) {
  return (
    <ul className="players">
      {ids.map((id) => (
        <li key={id}>
          <span className="initial" style={{ background: COLORS[players[id].color] }} aria-hidden>
            {[...players[id].name][0].toUpperCase()}
          </span>
          <span className="name">
            {players[id].name}
            {suffix?.(id)}
          </span>
          <span className="note">{note(id)}</span>
        </li>
      ))}
    </ul>
  );
}

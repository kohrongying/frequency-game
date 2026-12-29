import type { Player, PublicRoom } from './types';

const NUMBERS = 'Zero One Two Three Four Five Six Seven Eight Nine Ten Eleven Twelve'.split(' ');

export const numberWord = (n: number) => NUMBERS[n] ?? String(n);

export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

/** Player IDs from the earliest to join to the latest. */
export const inOrder = (players: Record<string, Player>) =>
  Object.keys(players).sort(
    (a, b) => players[a].joinedAt - players[b].joinedAt || (a < b ? -1 : 1),
  );

export const turnLine = (room: PublicRoom, uid: string) => {
  const { index, total, authorUid } = room.turn!;
  const author = authorUid === uid ? 'You' : room.players[authorUid].name;
  return `Turn ${index + 1} of ${total}. ${author} wrote`;
};

/** Says in words where an arrow sits, for its author. */
export function arrowHint(low: string, high: string, target: number) {
  const [l, h] = [low.toLowerCase(), high.toLowerCase()];
  if (target < 5) return `As ${l} as it gets.`;
  if (target < 25) return `Mostly ${l}, but not all the way.`;
  if (target < 45) return `More ${l} than ${h}.`;
  if (target <= 55) return 'Right in the middle.';
  if (target <= 75) return `More ${h} than ${l}.`;
  if (target <= 95) return `Mostly ${h}, but not all the way.`;
  return `As ${h} as it gets.`;
}

export function gapLine(gap: number) {
  if (gap === 0) return 'Right on the spot';
  return `${gap < 10 ? 'Only ' : ''}${plural(gap, 'step')} apart`;
}

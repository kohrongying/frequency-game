import { useCallback, useEffect, useState } from 'react';
import { joinRoom, roomCommands, type Commands } from './api';
import { Final } from './screens/Final';
import { Guess } from './screens/Guess';
import { Lobby } from './screens/Lobby';
import { Reveal } from './screens/Reveal';
import { Wait } from './screens/Wait';
import { Write } from './screens/Write';
import type { PublicRoom } from './types';
import { useRoom, useServerNow } from './useRoom';

/** What every screen inside a room is given. */
export interface ScreenProps {
  uid: string;
  room: PublicRoom;
  now: number;
  isHost: boolean;
  hostName: string;
  commands: Commands;
  /** Runs a command and shows its error, if any, at the top of the screen. */
  run: (command: Promise<unknown>) => Promise<void>;
  leave: () => void;
}

interface Props {
  code: string;
  uid: string;
  onOut: () => void;
  onLeave: () => void;
}

export function Room({ code, uid, onOut, onLeave }: Props) {
  const data = useRoom(code, uid, onOut);
  const now = useServerNow();
  const [error, setError] = useState('');
  const [editing, setEditing] = useState(0); // the phase in which "Edit my answer" was tapped

  useEffect(() => {
    if (!error) return;
    const timer = setTimeout(() => setError(''), 4000);
    return () => clearTimeout(timer);
  }, [error]);
  const run = useCallback(
    (command: Promise<unknown>) => command.then(() => {}).catch((e: Error) => setError(e.message)),
    [],
  );

  const room = data?.room;
  useAdvance(code, room, uid);
  useHandover(code, room, data?.hostOfflineSince ?? null);

  if (!data || !room) return <main className="screen dark" aria-busy="true" />;

  const { card, needle } = data;
  const commands = roomCommands(code, room.phaseId);
  const props: ScreenProps = {
    uid,
    room,
    now,
    isHost: uid === room.hostUid,
    hostName: room.players[room.hostUid]?.name ?? 'the host',
    commands,
    run,
    leave: () => {
      const midGame = room.phase !== 'lobby' && room.phase !== 'finished' && uid in room.players;
      if (
        midGame &&
        !window.confirm('Leave this game? If you sent an answer, it is still played.')
      ) {
        return;
      }
      run(commands.leave().then(onLeave));
    },
  };

  const screen = () => {
    switch (room.phase) {
      case 'lobby':
        return <Lobby {...props} code={code} />;
      case 'writing': {
        const me = room.players[uid];
        if (me && card && (!me.sent || editing === room.phaseId)) {
          return <Write key={room.phaseId} {...props} card={card} onSent={() => setEditing(0)} />;
        }
        return <Wait {...props} card={card} onEdit={() => setEditing(room.phaseId)} />;
      }
      case 'guessing':
        return <Guess key={room.phaseId} {...props} code={code} card={card} needle={needle} />;
      case 'reveal':
        return <Reveal {...props} />;
      case 'finished':
        return <Final {...props} />;
    }
  };

  return (
    <>
      {error && (
        <p className="toast" role="alert">
          {error}
        </p>
      )}
      {screen()}
    </>
  );
}

/** Moves the game on once time is up. Every phone does this and the first one wins. */
function useAdvance(code: string, room: PublicRoom | undefined, uid: string) {
  const now = useServerNow();
  const playing = room !== undefined && uid in room.players && room.deadline > 0;
  // Writing and guessing get two seconds for last drafts and drags to arrive.
  const due = playing && now >= room.deadline + (room.phase === 'reveal' ? 0 : 2000);
  const phaseId = room?.phaseId ?? 0;
  useEffect(() => {
    if (!due) return;
    const advance = () =>
      roomCommands(code, phaseId)
        .advance()
        .catch(() => {});
    advance();
    const retry = setInterval(advance, 2000);
    return () => clearInterval(retry);
  }, [code, phaseId, due]);
}

/**
 * Any successful command passes hosting on once the host has been offline for 30
 * seconds. No timer runs in the lobby or on the final screen, so ask there.
 */
function useHandover(code: string, room: PublicRoom | undefined, offlineSince: number | null) {
  const now = useServerNow();
  const untimed = room?.phase === 'lobby' || room?.phase === 'finished';
  const due = untimed && offlineSince !== null && now >= offlineSince + 31_000;
  useEffect(() => {
    if (due) joinRoom(code, '').catch(() => {});
  }, [code, due]);
}

import { onDisconnect, onValue, ref, serverTimestamp, set } from 'firebase/database';
import { useEffect, useState } from 'react';
import { db } from './firebase';
import type { Card, Needle, PublicRoom } from './types';

export interface RoomData {
  room: PublicRoom;
  card: Card | null;
  needle: Needle | null;
  hostOfflineSince: number | null;
}

/** Follows a room live. Calls onOut if this player is not in it, or it has gone. */
export function useRoom(code: string, uid: string, onOut: () => void): RoomData | null {
  const [room, setRoom] = useState<PublicRoom | null>(null);
  const [card, setCard] = useState<Card | null>(null);
  const [needle, setNeedle] = useState<Needle | null>(null);
  const [presence, setPresence] = useState<Record<string, true | number>>({});

  useEffect(() => {
    const stops = [
      onValue(
        ref(db, `rooms/${code}/public`),
        (snap) => (snap.exists() ? setRoom(snap.val()) : onOut()),
        onOut,
      ),
      onValue(ref(db, `rooms/${code}/cards/${uid}`), (snap) => setCard(snap.val())),
      onValue(
        ref(db, `live/${code}/needle`),
        (snap) => setNeedle(snap.val()),
        () => {},
      ),
      onValue(
        ref(db, `presence/${code}`),
        (snap) => setPresence(snap.val() ?? {}),
        () => {},
      ),
    ];
    return () => stops.forEach((stop) => stop());
  }, [code, uid, onOut]);

  const isMember = room !== null;
  useEffect(() => (isMember ? trackPresence(code, uid) : undefined), [code, uid, isMember]);

  if (!room) return null;
  const host = presence[room.hostUid];
  return { room, card, needle, hostOfflineSince: typeof host === 'number' ? host : null };
}

function trackPresence(code: string, uid: string) {
  const mine = ref(db, `presence/${code}/${uid}`);
  const ignore = () => {}; // refused once the player has left
  let connected = false;
  const show = () => {
    onDisconnect(mine).set(serverTimestamp()).catch(ignore);
    set(mine, true).catch(ignore);
  };
  const stops = [
    onValue(ref(db, '.info/connected'), (snap) => {
      connected = snap.val() === true;
      if (connected) show();
    }),
    // An old connection can time out after this one opened and mark the player offline.
    onValue(
      mine,
      (snap) => {
        if (connected && typeof snap.val() === 'number') show();
      },
      ignore,
    ),
  ];
  return () => {
    stops.forEach((stop) => stop());
    onDisconnect(mine).cancel().catch(ignore);
  };
}

/** The server's time in milliseconds, updated several times a second. */
export function useServerNow() {
  const [offset, setOffset] = useState(0);
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => onValue(ref(db, '.info/serverTimeOffset'), (snap) => setOffset(snap.val())), []);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 200);
    return () => clearInterval(timer);
  }, []);
  return now + offset;
}

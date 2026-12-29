import { ref, set } from 'firebase/database';
import { useEffect, useRef, useState, type PointerEvent } from 'react';
import { db } from './firebase';
import { positionOf } from './geometry';
import type { Needle, PublicRoom } from './types';

const SEND_EVERY = 100; // milliseconds

/** The shared marker, moved by this phone or any other. */
export function useMarker(code: string, uid: string, room: PublicRoom, stored: Needle | null) {
  const { phaseId } = room;
  // A marker from an earlier phase has not been touched in this one.
  const live = stored?.phaseId === phaseId ? stored : { value: 50, by: '', grab: 0, phaseId };
  const [drag, setDrag] = useState<{ value: number; grab: number; phaseId: number } | null>(null);
  const queued = useRef<Needle | null>(null);
  const timer = useRef<number | undefined>(undefined);
  const lastWrite = useRef<Promise<void>>(Promise.resolve());

  // Another touch has taken over once grab passes ours, so our drag is finished.
  const holding = drag !== null && drag.phaseId === phaseId && live.grab <= drag.grab;
  const value = holding ? drag.value : live.value;

  const flush = () => {
    const next = queued.current;
    queued.current = null;
    if (next) {
      lastWrite.current = set(ref(db, `live/${code}/needle`), next).catch(() => setDrag(null));
    }
  };
  useEffect(() => () => clearTimeout(timer.current), []);

  // Sends at once, then at most once per interval, always ending on the latest.
  const write = (next: { value: number; grab: number }) => {
    queued.current = { value: next.value, grab: next.grab, by: uid, phaseId };
    if (timer.current !== undefined) return;
    const pump = () => {
      timer.current = undefined;
      if (!queued.current) return;
      flush();
      timer.current = window.setTimeout(pump, SEND_EVERY);
    };
    pump();
  };

  const touch = (next: number) => {
    const taken = { value: next, grab: live.grab + 1, phaseId };
    setDrag(taken);
    write(taken);
  };

  const release = () => {
    flush();
    setDrag(null);
  };

  return {
    value,
    grab: live.grab,
    holding,
    /** Raises grab without moving, which cancels a lock. */
    hold: () => {
      write({ value: live.value, grab: live.grab + 1 });
      flush();
    },
    /** Moves by a set amount, for keyboards. */
    nudge: (next: number) => {
      write({ value: next, grab: live.grab + 1 });
    },
    settled: () => {
      flush();
      return lastWrite.current;
    },
    handlers: {
      onPointerDown: (e: PointerEvent) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        touch(positionOf(e.clientX, e.clientY, e.currentTarget.getBoundingClientRect()));
      },
      onPointerMove: (e: PointerEvent) => {
        if (!holding) return;
        const next = positionOf(e.clientX, e.clientY, e.currentTarget.getBoundingClientRect());
        // A jump this big means the finger crossed the gap at the bottom.
        if (next === drag.value || Math.abs(next - drag.value) >= 50) return;
        const moved = { ...drag, value: next };
        setDrag(moved);
        write(moved);
      },
      onPointerUp: release,
      onPointerCancel: release,
    },
  };
}

export type SharedMarker = ReturnType<typeof useMarker>;

import type { PointerEventHandler, ReactNode } from 'react';
import { pointAt, turnAt } from './geometry';

function arc(from: number, to: number) {
  const [a, b] = [pointAt(from), pointAt(to)];
  const large = (to - from) * 2.4 > 180 ? 1 : 0;
  return `M${a.x} ${a.y} A143 143 0 ${large} 1 ${b.x} ${b.y}`;
}

interface ScaleProps {
  label?: string;
  low?: ReactNode;
  high?: ReactNode;
  className?: string;
  children?: ReactNode; // drawn in the 342 x 250 box, over the track
  centre?: ReactNode;
  handlers?: {
    onPointerDown: PointerEventHandler;
    onPointerMove: PointerEventHandler;
    onPointerUp: PointerEventHandler;
    onPointerCancel: PointerEventHandler;
  };
  input?: ReactNode;
}

/** The horseshoe track, with whatever sits on it and its two end words. */
export function Scale(props: ScaleProps) {
  const { label, low, high, className = '', children, centre, handlers, input } = props;
  return (
    <div className={`scale ${className}`}>
      <div className={handlers ? 'dial draggable' : 'dial'} {...handlers}>
        <svg
          viewBox="0 0 342 250"
          role={label ? 'img' : undefined}
          aria-label={label}
          aria-hidden={!label}
        >
          <Arc className="track" from={0} to={100} />
          {children}
        </svg>
        <div className="centre">{centre}</div>
        {input}
      </div>
      {low !== undefined && (
        <div className="ends">
          <span>{low}</span>
          <span>{high}</span>
        </div>
      )}
    </div>
  );
}

export function Arc({ from, to, className }: { from: number; to: number; className: string }) {
  return <path className={`arc ${className}`} d={arc(from, to)} />;
}

export function Arrow({ at }: { at: number }) {
  return (
    <g className="arrow" transform={`rotate(${turnAt(at)} 171 160)`}>
      <line x1="171" y1="74" x2="171" y2="54" />
      <path d="M171 35 L185 57 L157 57 Z" />
    </g>
  );
}

/** The group's marker. It glides along the track unless this phone is moving it. */
export function Marker(props: { at: number; held?: boolean; small?: boolean; grip?: boolean }) {
  const turn = turnAt(props.at);
  return (
    <g
      className={props.held ? 'marker held' : 'marker'}
      style={{ transform: `rotate(${turn}deg)` }}
    >
      <g transform="translate(171 17)">
        <circle r={props.small ? 21 : 31} />
        {props.grip && (
          <path
            className="grip"
            style={{ transform: `rotate(${-turn}deg)` }}
            d="M-6 -9 L-15 0 L-6 9 M6 -9 L15 0 L6 9"
          />
        )}
      </g>
    </g>
  );
}

export function Seconds({ left }: { left: number }) {
  return (
    <>
      <span className="seconds">{left}</span>
      <span className="unit">{left === 1 ? 'second' : 'seconds'}</span>
    </>
  );
}

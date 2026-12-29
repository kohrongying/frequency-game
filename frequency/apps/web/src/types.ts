// These mirror apps/api/internal/game/room.go.

export type Phase = 'lobby' | 'writing' | 'guessing' | 'reveal' | 'finished';

export interface Player {
  name: string;
  color: number;
  sent: boolean;
  joinedAt: number;
  left?: boolean;
}

export interface Settings {
  writeSeconds: number;
  guessSeconds: number;
}

export interface Turn {
  index: number;
  total: number;
  authorUid: string;
  low: string;
  high: string;
  answer: string;
}

export interface PublicRoom {
  phase: Phase;
  phaseId: number;
  deadline: number;
  hostUid: string;
  groupScore: number;
  scoredTurns: number;
  settings: Settings;
  players: Record<string, Player>;
  waiting?: Record<string, Player>;
  turn?: Turn;
  lock?: { endsAt: number; grab: number; value: number };
  result?: { target: number; guess: number; points: number; nextAuthorUid?: string };
}

export interface Card {
  low: string;
  high: string;
  target: number;
  answer?: string;
}

export interface Needle {
  value: number;
  by: string;
  grab: number;
  phaseId: number;
}

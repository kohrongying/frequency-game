import { signIn } from './firebase';

const BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

/** Sends a command. Its effect arrives through the database, not the response. */
async function send(method: string, path: string, body: object = {}) {
  const user = await signIn();
  const res = await fetch(BASE_URL + path, {
    method,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${await user.getIdToken()}`,
    },
    body: JSON.stringify(body),
  }).catch(() => {
    throw new Error('Cannot reach the game. Check your connection.');
  });
  const text = await res.text();
  const data = text ? JSON.parse(text) : {};
  if (!res.ok) throw new Error(sentence(data.error ?? 'something went wrong, try again'));
  return data;
}

const sentence = (s: string) => s[0].toUpperCase() + s.slice(1) + '.';

export async function createRoom(name: string): Promise<string> {
  return (await send('POST', '/rooms', { name })).code;
}

export const joinRoom = (code: string, name: string) =>
  send('POST', `/rooms/${encodeURIComponent(code)}/join`, { name });

/** The commands for one room, in the phase the phone is showing. */
export function roomCommands(code: string, phaseId: number) {
  const post = (command: string, body: object = {}) =>
    send('POST', `/rooms/${code}/${command}`, { phaseId, ...body });
  return {
    leave: () => post('leave'),
    settings: (settings: object) =>
      send('PATCH', `/rooms/${code}/settings`, { phaseId, ...settings }),
    start: () => post('start'),
    refresh: () => post('refresh'),
    answer: (answer: string) => send('PUT', `/rooms/${code}/answer`, { phaseId, answer }),
    lock: () => post('lock'),
    advance: () => post('advance'),
    endEarly: () => post('advance', { early: true }),
    again: () => post('again'),
  };
}

export type Commands = ReturnType<typeof roomCommands>;

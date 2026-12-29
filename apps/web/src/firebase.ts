import { initializeApp } from 'firebase/app';
import {
  browserSessionPersistence,
  connectAuthEmulator,
  getAuth,
  initializeAuth,
  signInAnonymously,
  type User,
} from 'firebase/auth';
import { getDatabase } from 'firebase/database';

const app = initializeApp({
  apiKey: import.meta.env.VITE_FIREBASE_API_KEY,
  authDomain: import.meta.env.VITE_FIREBASE_AUTH_DOMAIN,
  projectId: import.meta.env.VITE_FIREBASE_PROJECT_ID,
  databaseURL: import.meta.env.VITE_FIREBASE_DATABASE_URL,
  appId: import.meta.env.VITE_FIREBASE_APP_ID,
});

// In local development each tab is its own player, so one browser can test a game.
export const auth = import.meta.env.DEV
  ? initializeAuth(app, { persistence: browserSessionPersistence })
  : getAuth(app);
export const db = getDatabase(app);

const emulator = import.meta.env.VITE_AUTH_EMULATOR_URL;
if (emulator) connectAuthEmulator(auth, emulator, { disableWarnings: true });

let signingIn: Promise<User> | undefined;

/**
 * Signs in once per browser, or once per tab in development. A refresh keeps the
 * same ID, and so the same seat. Every caller shares one attempt: two at once
 * would create two IDs, and the database could end up using the wrong one.
 */
export function signIn() {
  signingIn ??= auth
    .authStateReady()
    .then(async () => auth.currentUser ?? (await signInAnonymously(auth)).user)
    .catch((e) => {
      signingIn = undefined; // so that the next call tries again
      throw e;
    });
  return signingIn;
}

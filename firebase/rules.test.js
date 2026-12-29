import { readFileSync } from 'node:fs'
import { after, before, beforeEach, test } from 'node:test'
import { assertFails, assertSucceeds, initializeTestEnvironment } from '@firebase/rules-unit-testing'
import { get, ref, remove, serverTimestamp, set, update } from 'firebase/database'

const NEEDLE = 'live/KVTM/needle'
let env

// Jo is the author. Mei and Theo are guessing. Lina joined mid-game and waits.
const room = () => ({
  members: { jo: true, mei: true, theo: true, lina: true },
  secret: {
    cards: { jo: { low: 'Dry', high: 'Wet', target: 78, answer: 'Beach towel' } },
    turnOrder: ['jo', 'mei', 'theo'],
  },
  cards: {
    jo: { low: 'Dry', high: 'Wet', target: 78, answer: 'Beach towel' },
    mei: { low: 'Bland', high: 'Fiery', target: 64, answer: 'Monday curry' },
  },
  public: {
    phase: 'guessing',
    phaseId: 7,
    deadline: Date.now() + 60_000,
    players: { jo: { name: 'Jo' }, mei: { name: 'Mei' }, theo: { name: 'Theo' } },
    waiting: { lina: { name: 'Lina' } },
    turn: { authorUid: 'jo' },
  },
})

const as = (uid) => env.authenticatedContext(uid).database()
const at = (uid, path) => ref(as(uid), path)
const needle = (by, value, grab, phaseId = 7) => ({ by, value, grab, phaseId })
const move = (uid, value, grab, phaseId) => set(at(uid, NEEDLE), needle(uid, value, grab, phaseId))
const admin = (path, value) =>
  env.withSecurityRulesDisabled((c) => set(ref(c.database(), path), value))

before(async () => {
  env = await initializeTestEnvironment({
    projectId: 'demo-frequency',
    database: { rules: readFileSync(new URL('database.rules.json', import.meta.url), 'utf8') },
  })
})
beforeEach(async () => {
  await env.clearDatabase()
  await admin('rooms/KVTM', room())
})
after(() => env.cleanup())

test('a player reads the public room and only their own card', async () => {
  await assertSucceeds(get(at('mei', 'rooms/KVTM/public')))
  await assertSucceeds(get(at('mei', 'rooms/KVTM/cards/mei')))
  await assertSucceeds(get(at('mei', NEEDLE)))
})

test('nobody can read a secret, another card, or any path above them', async () => {
  const hidden = [
    '/', 'rooms', 'rooms/KVTM', 'rooms/KVTM/members', 'rooms/KVTM/cards', 'rooms/KVTM/cards/jo',
    'rooms/KVTM/cards/jo/target', 'rooms/KVTM/cards/jo/answer', 'rooms/KVTM/secret',
    'rooms/KVTM/secret/cards', 'rooms/KVTM/secret/cards/jo/target', 'rooms/KVTM/secret/turnOrder',
    'live', 'presence',
  ]
  for (const path of hidden) await assertFails(get(at('mei', path)))
  // Not even the author reads the secret copy.
  await assertFails(get(at('jo', 'rooms/KVTM/secret/cards/jo')))
})

test('strangers and signed-out visitors read nothing', async () => {
  const signedOut = env.unauthenticatedContext().database()
  for (const path of ['rooms/KVTM/public', 'rooms/KVTM/cards/jo', 'live/KVTM', 'presence/KVTM']) {
    await assertFails(get(at('stranger', path)))
    await assertFails(get(ref(signedOut, path)))
  }
})

test('phones cannot write anything in the room itself', async () => {
  for (const path of ['members/mei', 'public/groupScore', 'public/phase', 'cards/mei/target', 'secret/cards/jo/target']) {
    await assertFails(set(at('mei', `rooms/KVTM/${path}`), 1))
  }
})

test('guessers move the needle; the author, waiting players and strangers cannot', async () => {
  await assertFails(move('jo', 60, 1))
  await assertFails(move('lina', 60, 1))
  await assertFails(move('stranger', 60, 1))
  // Someone who left keeps a name in the player list but is no longer a member.
  await admin('rooms/KVTM/members/theo', null)
  await assertFails(move('theo', 60, 1))
  await assertSucceeds(move('mei', 60, 1))
  await assertFails(move('jo', 61, 2))
})

test('the newest touch takes control and the older drag is refused', async () => {
  await assertSucceeds(move('mei', 60, 1))
  await assertSucceeds(move('mei', 61, 1))
  await assertFails(move('theo', 40, 1))
  await assertSucceeds(move('theo', 40, 2))
  await assertFails(move('mei', 62, 1))
  await assertFails(move('mei', 62, 2))
  await assertFails(move('mei', 62, 4))
  await assertSucceeds(move('mei', 62, 3))
})

test('the needle moves only while guessing, before the deadline', async () => {
  for (const phase of ['lobby', 'writing', 'reveal', 'finished']) {
    await admin('rooms/KVTM/public/phase', phase)
    await assertFails(move('mei', 60, 1))
  }
  await admin('rooms/KVTM/public/phase', 'guessing')
  await assertSucceeds(move('mei', 60, 1))
  await admin('rooms/KVTM/public/deadline', Date.now() - 1)
  await assertFails(move('mei', 61, 1))
})

test('a new phase starts control afresh', async () => {
  await assertSucceeds(move('mei', 60, 1))
  await assertSucceeds(move('mei', 60, 2))
  await admin('rooms/KVTM/public/phaseId', 9)
  await assertFails(move('mei', 61, 2, 7))
  await assertFails(move('mei', 61, 3, 9))
  await assertSucceeds(move('theo', 30, 1, 9))
})

test('needle values must be whole numbers from 0 to 100, with no extra fields', async () => {
  for (const bad of [-1, 101, 50.5, '50', null, true]) await assertFails(move('mei', bad, 1))
  await assertFails(set(at('mei', NEEDLE), needle('theo', 50, 1)))
  await assertFails(set(at('mei', NEEDLE), { ...needle('mei', 50, 1), note: 'hi' }))
  await assertSucceeds(move('mei', 0, 1))
  await assertSucceeds(move('mei', 100, 1))
})

test('partial writes and deletes cannot get around the needle rules', async () => {
  await assertSucceeds(move('mei', 60, 1))
  await assertFails(set(at('theo', `${NEEDLE}/value`), 10))
  await assertFails(set(at('mei', `${NEEDLE}/value`), 500))
  await assertFails(set(at('mei', `${NEEDLE}/note`), 'hi'))
  await assertFails(update(at('theo', NEEDLE), { value: 10, grab: 2 }))
  await assertFails(remove(at('mei', NEEDLE)))
  await assertFails(remove(at('mei', `${NEEDLE}/by`)))
  await assertFails(remove(at('mei', 'live/KVTM')))
})

test('players set only their own presence, to true or the server time', async () => {
  await assertSucceeds(set(at('mei', 'presence/KVTM/mei'), true))
  await assertSucceeds(set(at('mei', 'presence/KVTM/mei'), serverTimestamp()))
  await assertSucceeds(get(at('jo', 'presence/KVTM')))
  await assertFails(set(at('mei', 'presence/KVTM/mei'), Date.now() + 100_000))
  await assertFails(set(at('mei', 'presence/KVTM/mei'), 'away'))
  await assertFails(set(at('mei', 'presence/KVTM/jo'), true))
  await assertFails(set(at('stranger', 'presence/KVTM/stranger'), true))
})

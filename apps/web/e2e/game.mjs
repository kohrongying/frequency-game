// Plays a whole game in five separate browsers against the Firebase emulators.
// Run it with: make test-game. Screenshots go to SHOTS, if that is set.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { chromium } from 'playwright-core';

const WEB = 'http://localhost:5199';
const API_PORT = '8099';
const DB = 'localhost:9000?ns=demo-frequency-default-rtdb';
const NAMES = ['Jo', 'Mei', 'Arjun', 'Theo', 'Lina'];
const ANSWERS = [
  'Beach towel at sunset',
  'Crisps in a quiet cinema',
  "Grandma's purse",
  'Lift music',
  'The last biscuit in the tin',
];

const children = [];
function run(command, args, cwd, env) {
  const child = spawn(command, args, { cwd, env: { ...process.env, ...env }, stdio: 'inherit' });
  children.push(child);
}
async function up(url) {
  for (let i = 0; i < 150; i++) {
    if (await fetch(url).catch(() => null)) return;
    await new Promise((r) => setTimeout(r, 200));
  }
  throw new Error(`${url} did not start`);
}

const root = new URL('..', import.meta.url).pathname;
run(`${root}../api/bin/frequency-api`, [], root, {
  PORT: API_PORT,
  FIREBASE_PROJECT_ID: 'demo-frequency',
  FIREBASE_DATABASE_URL: DB,
  ALLOWED_ORIGINS: WEB,
});
run(`${root}node_modules/.bin/vite`, ['--port', '5199', '--strictPort', '--bypass-lock'], root, {
  VITE_CACHE_DIR: 'node_modules/.vite-e2e',
  VITE_API_BASE_URL: `http://localhost:${API_PORT}`,
  VITE_AUTH_EMULATOR_URL: 'http://localhost:9099',
  VITE_FIREBASE_API_KEY: 'any',
  VITE_FIREBASE_AUTH_DOMAIN: 'localhost',
  VITE_FIREBASE_PROJECT_ID: 'demo-frequency',
  VITE_FIREBASE_DATABASE_URL: `http://${DB}`,
  VITE_FIREBASE_APP_ID: 'any',
});

const browser = await chromium.launch({ channel: 'chrome' });
const problems = [];
let pages = [];

async function shot(page, name) {
  if (!process.env.SHOTS) return;
  for (const [width, height] of [
    [390, 844],
    [360, 740],
    [430, 932],
    [390, 664], // an iPhone with its toolbars showing
  ]) {
    await page.setViewportSize({ width, height });
    const wide = await page.evaluate(() => document.documentElement.scrollWidth);
    if (wide > width) problems.push(`${name} is ${wide}px wide on a ${width}px screen`);
    await page.waitForTimeout(150);
    await page.screenshot({ path: `${process.env.SHOTS}/${name}-${width}x${height}.png` });
  }
  await page.setViewportSize({ width: 390, height: 844 });
}

/** Where a position on the scale is on the page. */
async function spot(page, position) {
  const box = await page.locator('.dial').boundingBox();
  const a = ((210 - 2.4 * position) * Math.PI) / 180;
  const k = box.width / 342;
  return [box.x + (171 + 143 * Math.cos(a)) * k, box.y + (160 - 143 * Math.sin(a)) * k];
}
async function drag(page, from, to) {
  await page.mouse.move(...(await spot(page, from)));
  await page.mouse.down();
  for (let i = 1; i <= 8; i++) {
    await page.mouse.move(...(await spot(page, from + ((to - from) * i) / 8)));
    await page.waitForTimeout(20);
  }
  await page.mouse.up();
}
const markerAt = async (page) =>
  Math.round(
    Number((await page.locator('.marker').getAttribute('style')).match(/rotate\((.+?)deg/)[1]) /
      2.4 +
      50,
  );
async function sees(page, position) {
  for (let i = 0; i < 30; i++) {
    if ((await markerAt(page)) === position) return;
    await page.waitForTimeout(100);
  }
  assert.equal(await markerAt(page), position, 'marker position');
}

async function play() {
  await Promise.all([up(WEB), up(`http://localhost:${API_PORT}/`)]);
  // The last two players are tabs in one browser, which development allows.
  const contexts = await Promise.all(
    NAMES.slice(1).map(() => browser.newContext({ viewport: { width: 390, height: 844 } })),
  );
  pages = await Promise.all(
    NAMES.map(async (name, i) => {
      const context = contexts[Math.min(i, contexts.length - 1)];
      const page = await context.newPage();
      page.setDefaultTimeout(8000);
      page.on('pageerror', (e) => problems.push(`${name}: ${e}`));
      return page;
    }),
  );
  const [jo, mei] = pages;
  const button = (page, name) => page.getByRole('button', { name });

  // Main and lobby
  await jo.goto(WEB);
  await jo.getByLabel('Your name').fill('Jo');
  await shot(jo, '1-Main');
  await button(jo, 'Join room').click();
  await jo.getByText('Room codes have 4 letters.').waitFor();
  await button(jo, 'Host a new game').click();
  const code = await jo.locator('.lobby h1').innerText();
  assert.match(code, /^[A-Z]{4}$/);
  for (const [i, page] of pages.entries()) {
    if (i === 0) continue;
    await page.goto(i % 2 ? `${WEB}/${code}` : WEB); // some use the link, some type the code
    await page.getByLabel('Your name').fill(NAMES[i]);
    if (i % 2 === 0) await page.getByLabel('Room code').fill(code.toLowerCase());
    await button(page, 'Join room').click();
    await page.getByText(`Waiting for Jo to start`).waitFor();
  }
  await jo.getByText('5 players in').waitFor();
  await button(jo, '45s').click();
  await mei.locator('button[aria-pressed=true]', { hasText: '45s' }).waitFor();
  await shot(jo, '2-Lobby');
  await button(jo, 'Start with 5 players').click();

  // Writing
  const ends = () => jo.locator('.ends').innerText();
  await jo.locator('.write').waitFor();
  const before = await ends();
  await button(jo, 'New category').click();
  await jo.waitForFunction((old) => document.querySelector('.ends').innerText !== old, before);
  await jo.getByLabel('Your answer').fill('About 7');
  await button(jo, 'Send answer').click();
  await jo.getByText('Answers cannot contain numbers.').waitFor();
  await jo.getByLabel('Your answer').fill(ANSWERS[0]);
  await shot(jo, '3-Write');
  for (const i of [0, 1, 3]) {
    await pages[i].getByLabel('Your answer').fill(ANSWERS[i]);
    await button(pages[i], 'Send answer').click();
    await pages[i].locator('.wait').waitFor();
  }
  await jo.getByText('Answer sent. Two still writing.').waitFor();
  await shot(jo, '4-WriteWait');
  await jo.reload();
  await jo.getByText('Answer sent. Two still writing.').waitFor();
  await button(jo, 'Edit my answer').click();
  assert.equal(await button(jo, 'New category').count(), 0);
  await button(jo, 'Send answer').click();
  for (const i of [2, 4]) {
    await pages[i].getByLabel('Your answer').fill(ANSWERS[i]);
    await button(pages[i], 'Send answer').click();
  }

  // Five turns
  let total = 0;
  for (const [turn, author] of pages.entries()) {
    await Promise.all(pages.map((p) => p.getByText(`Turn ${turn + 1} of 5.`).waitFor()));
    for (const p of pages)
      assert.equal(await p.locator('.guess .answer').innerText(), ANSWERS[turn]);
    const guessers = pages.filter((p) => p !== author);
    for (const p of guessers)
      assert.equal(await p.locator('.arrow').count(), 0, 'arrow shown early');
    assert.equal(await author.locator('.arrow').count(), 1);

    const [a, b] = guessers;
    await drag(a, 50, 70);
    await sees(author, await markerAt(a));
    if (turn === 0) {
      await drag(author, 70, 20); // does nothing
      await shot(author, '6-Author');
      await drag(b, 70, 40);
      await sees(a, await markerAt(b));
      await shot(a, '5-Guess');

      // Tapping "Wait" and moving the marker both cancel a lock, on every phone.
      await button(a, 'We agree on this spot').click();
      await b.getByText(/Locking in/).waitFor();
      await button(b, 'Wait, keep talking').click();
      await a.getByText('One scale for everyone').waitFor();
      await button(a, 'We agree on this spot').click();
      await b.getByText(/Locking in/).waitFor();
      await drag(b, 40, 60);
      await a.getByText('One scale for everyone').waitFor();
      await b.waitForTimeout(3300);
      assert.equal(await b.locator('.guess').count(), 1, 'a cancelled lock ended the turn');

      // A refresh in the middle of a turn comes back to the same screen.
      await Promise.all([author.reload(), b.reload()]);
      await author.getByText('Poker face.').waitFor();
      await sees(b, await markerAt(a));
    }
    const guess = await markerAt(a);
    await sees(b, guess);
    await button(b, 'We agree on this spot').click();
    await Promise.all(pages.map((p) => p.locator('.reveal').waitFor()));
    const label = await a.locator('.dial svg').getAttribute('aria-label');
    const [, target, shown] = label.match(/arrow was at (\d+) and the group's guess was (\d+)/);
    assert.equal(Number(shown), guess);
    const points = Math.max(0, 10 - Math.floor(Math.abs(target - guess) / 3));
    total += points;
    assert.equal(await a.locator('.points').innerText(), String(points));
    await a.getByText(`${total} of ${(turn + 1) * 10}`).waitFor();
    if (turn === 1) await shot(jo, '7-Reveal');
    await jo.locator('.reveal .primary').click();
  }

  // Final
  await Promise.all(pages.map((p) => p.getByText(`out of 50`).waitFor()));
  for (const p of pages) assert.equal(await p.locator('.score').innerText(), String(total));
  await shot(jo, '8-Final');
  await button(mei, 'Leave room').click();
  await button(mei, 'Host a new game').waitFor();
  await button(jo, 'Play again, same room').click();
  await jo.getByText('4 players in').waitFor();
  assert.deepEqual(problems, []);
  console.log(`Full game passed. Group total ${total} of 50.`);
}

try {
  await play();
} catch (e) {
  console.error(e, problems);
  for (const [i, page] of pages.entries()) {
    const text = await page.locator('body').innerText();
    console.error(`${NAMES[i]} at ${page.url()} sees: ${text.replaceAll('\n', ' | ')}`);
  }
  process.exitCode = 1;
} finally {
  await browser.close();
  children.forEach((c) => c.kill());
}

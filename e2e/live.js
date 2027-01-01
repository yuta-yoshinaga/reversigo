// Plays on a site that is already running, and fails if something does not work.
// Usage: node live.js <base-url> [<directory>]
// PLAYERS=4 is for a game with four colors, in which three CPUs answer each move.
// With a directory, it writes "ready" there after the first moves and waits for "deployed"
// before it goes on, so that the page stays open during a deploy.
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert');
const { chromium } = require('playwright');

const [url, flags] = process.argv.slice(2);
const PLAYERS = Number(process.env.PLAYERS || 2); // A round has one move of each.
const FIRST_LOAD = 120_000; // A sleeping site takes about a minute to start.
const DEPLOY = 12 * 60_000;

async function main(page) {
  const errors = [];
  page.on('pageerror', (error) => errors.push(error.message));
  const moves = () => page.locator('.moves li').count();
  const waitForMoves = (test) => page.waitForFunction(test, null, { timeout: 30_000 });
  // The page that is open may be older than this script, so count the moves instead of reading data-busy.
  const play = async () => {
    const before = await moves();
    await page.locator('.cell_back_blue, .cell_back_red').first().click();
    await page.waitForFunction((n) => document.querySelectorAll('.moves li').length >= n, before + PLAYERS, { timeout: 30_000 });
    await page.waitForTimeout(1000); // The last stones are still being drawn.
  };

  await page.goto(url, { timeout: FIRST_LOAD });
  await page.waitForSelector('.cell_back_blue, .cell_back_red', { timeout: FIRST_LOAD });
  await page.waitForTimeout(1000);
  await play();
  await play();
  assert.equal(await moves(), 2 * PLAYERS, 'two moves of every player');

  if (flags) {
    fs.writeFileSync(path.join(flags, 'ready'), '');
    const deadline = Date.now() + DEPLOY;
    while (!fs.existsSync(path.join(flags, 'deployed'))) {
      assert(Date.now() < deadline, 'the deploy did not finish in time');
      await new Promise((resolve) => setTimeout(resolve, 500));
    }
    await play();
    assert.equal(await moves(), 3 * PLAYERS, 'the open page goes on with its game after the deploy');
    console.log('the open page kept its game across the deploy');
  }

  const played = await moves();
  await page.context().clearCookies({ name: 'cookie-name' }); // The server forgets the session.
  await page.reload({ timeout: FIRST_LOAD });
  await waitForMoves(() => document.querySelectorAll('.moves li').length > 0);
  await page.waitForTimeout(1000);
  assert.equal(await moves(), played, 'the game goes on after a reload without a session');
  await page.locator('.undo').click();
  await page.waitForFunction((n) => document.querySelectorAll('.moves li').length === n, played - PLAYERS, { timeout: 30_000 });
  assert.deepEqual(errors, [], 'errors in the page');
  console.log('play, resume and undo work');
}

(async () => {
  const browser = await chromium.launch();
  try {
    await main(await browser.newPage({ viewport: { width: 390, height: 664 } }));
  } catch (error) {
    console.error(`${url}: ${error.message}`);
    process.exitCode = 1;
  } finally {
    await browser.close();
  }
})();

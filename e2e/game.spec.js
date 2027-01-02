const { test, expect, COMMANDS, RECORD } = require('./fixtures');

// Two players make the replies predictable: the CPU moves at random.
const TWO_PLAYERS = { Mode: 1, speed: 'fast' };
const OPENING = '3,3B 3,4W 4,3W 4,4B';
const AFTER_BLACK = '2,4B 3,3B 3,4B 4,3W 4,4B';
const AFTER_WHITE = '2,4B 2,5W 3,3B 3,4W 4,3W 4,4B';

test('plays a two-player game', async ({ game }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  expect(await game.stones()).toBe(OPENING);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await expect(game.turn()).toHaveText(/プレイヤー2の番です/);
  await game.play(2, 5);
  await game.expectScore(3, 3);
  expect(await game.stones()).toBe(AFTER_WHITE);
  await game.play(0, 0);
  await expect.poll(() => game.messages).toEqual(['エラー\nそのマスには置けません。']);
});

test('the CPU answers a move', async ({ game }) => {
  await game.open({ speed: 'fast' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(3, 3); // Every answer to the first move turns one stone.
});

test('ignores moves until the CPU has finished', async ({ game, page }) => {
  await game.open({ speed: 'slow' });
  await game.expectScore(2, 2);
  game.commands.length = 0;
  // The CPU waits for a second at this speed. Clicking inside the page is fast enough to fit in it.
  const clicks = await page.evaluate(
    () =>
      new Promise((resolve) => {
        const click = (y, x) => document.querySelector(`.square-wrapper[data-y="${y}"][data-x="${x}"]`).click();
        click(2, 4);
        let count = 0;
        const timer = setInterval(() => {
          click(3, 5);
          click(4, 2);
          count += 2;
          if (count >= 40) {
            clearInterval(timer);
            resolve(count);
          }
        }, 20);
      }),
  );
  expect(clicks).toBe(40);
  expect(game.commands).toEqual(['reversiPlay']);
  expect(game.messages).toEqual([]);
});

test.describe('continues the game', () => {
  test.beforeEach(async ({ game }) => {
    await game.open(TWO_PLAYERS);
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
  });

  test('after a reload', async ({ game, page }) => {
    await page.reload();
    await game.expectScore(4, 1);
    expect(await game.stones()).toBe(AFTER_BLACK);
    await game.play(2, 5);
    await game.expectScore(3, 3);
  });

  test('after a server restart', async ({ game, server }) => {
    await server.restart();
    await game.play(2, 5);
    await game.expectScore(3, 3);
    expect(game.messages).toEqual([]);
  });

  test('after a server restart and a reload', async ({ game, server, page }) => {
    await server.restart();
    await page.reload();
    await game.expectScore(4, 1);
    expect(await game.stones()).toBe(AFTER_BLACK);
  });

  test('after a reply was lost', async ({ game, page }) => {
    await page.route(COMMANDS, async (route) => {
      await route.fetch(); // The server plays the move, but the page never hears of it.
      await route.abort();
    });
    await game.play(2, 5);
    await expect.poll(() => game.messages.length).toBe(1);
    expect(game.messages[0]).toContain('通信に失敗しました');
    await page.unroute(COMMANDS);
    await game.expectScore(4, 1);
    await game.play(2, 5);
    await game.expectScore(3, 3);
    expect(await game.stones()).toBe(AFTER_WHITE);
  });
});

test('starts again when the game cannot be restored', async ({ game, server, context }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await context.clearCookies({ name: 'reversi-game' });
  await server.restart();
  await game.play(2, 5);
  await expect.poll(() => game.messages.length).toBe(1);
  expect(game.messages[0]).toContain('対局が切れました');
  await game.expectScore(2, 2);
});

test('reset starts a new game, even when its request fails first', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await page.route(COMMANDS, (route) => route.abort());
  await game.reset();
  await expect.poll(() => game.messages.length).toBe(1);
  // The old game is still on the board, but it is given up already.
  await page.locator('.reset').click();
  await expect.poll(() => game.messages.length).toBe(2);
  await expect(page.locator('#resetModal')).toBeHidden();
  await page.unroute(COMMANDS);
  await page.reload();
  await game.expectScore(2, 2);
});

test('reset asks first, but only while a game is being played', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  const question = page.locator('#resetModal');
  game.commands.length = 0;
  await page.locator('.reset').click(); // Nothing to lose yet.
  await expect.poll(() => game.commands).toEqual(['setSetting']);
  await expect(question).toBeHidden();
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await page.locator('.reset').click();
  const keep = page.getByRole('button', { name: '対局を続ける' });
  await expect(keep).toBeFocused();
  await keep.click();
  await expect(question).toBeHidden();
  await expect(page.locator('.reset')).toBeFocused();
  await game.play(2, 5);
  await game.expectScore(3, 3);
  expect(game.commands).toEqual(['setSetting', 'reversiPlay', 'reversiPlay']);
  await page.reload(); // A continued game is worth the question too.
  await game.expectScore(3, 3);
  await game.reset();
  await game.expectScore(2, 2);
});

test('reset during the CPU turn draws only the new game', async ({ game, page }) => {
  await game.open({ speed: 'slow' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await expect(game.square(2, 4).locator('.stone_black')).toBeVisible(); // The CPU answers later.
  // A real click would wait for the button to stop moving, and the CPU could finish first.
  await page.locator('.reset').dispatchEvent('click');
  await page.locator('#resetModal .btn-primary').dispatchEvent('click');
  await expect(page.locator('#resetModal')).toBeHidden();
  await game.expectScore(2, 2);
  // Outlast the drawing that the reset cancelled: 1 s for the CPU and 0.1 s for each stone.
  await page.waitForTimeout(2000);
  await game.expectScore(2, 2);
  expect(await game.stones()).toBe(OPENING);
});

test('a finished game shows the result and is not continued', async ({ game, page }) => {
  test.slow(); // A whole game: 32 clicks.
  await game.open({ ...TWO_PLAYERS, MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
  await game.expectScore(2, 2);
  await game.finish();
  await page.reload();
  await game.expectScore(2, 2);
});

test.describe('a game in two tabs', () => {
  // other opens the same game in a second tab.
  async function other(game, page) {
    const second = new game.constructor(await page.context().newPage(), game.server);
    await second.page.goto(game.server.url);
    return second;
  }

  test('a refused move shows what the other tab has played', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.expectScore(2, 2);
    const second = await other(game, page);
    await second.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await second.play(2, 4); // Taken now.
    await second.expectScore(4, 1);
    await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
    expect(await second.stones()).toBe(await game.stones());
    expect(second.errors).toEqual([]);
  });

  test('an accepted move does too', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.expectScore(2, 2);
    const second = await other(game, page);
    await second.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await game.play(2, 5);
    await game.expectScore(3, 3);
    await second.play(3, 5); // Legal in both positions.
    await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
    await second.idle();
    await game.page.reload();
    await game.idle();
    expect(await second.stones()).toBe(await game.stones());
  });

  test('an undo of a move from the other tab is explained', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    const second = await other(game, page);
    await second.expectScore(4, 1);
    await game.undo();
    await game.expectScore(2, 2);
    await game.play(3, 5);
    await game.play(2, 5);
    await game.idle();
    await second.undo();
    await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
    await second.expectScore(4, 1);
  });

  test('an undo that only takes back the move of the other tab is explained', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    const second = await other(game, page);
    await second.expectScore(4, 1);
    await game.play(2, 5);
    await game.expectScore(3, 3);
    await second.undo();
    await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
    await second.expectScore(4, 1);
  });

  test('new hints after an undo in the other tab keep the game', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.play(2, 5);
    await game.expectScore(3, 3);
    const second = await other(game, page);
    await second.expectScore(3, 3);
    await game.undo();
    await game.expectScore(4, 1);
    await second.openSettings();
    await second.choose('mAssist', '0');
    await second.apply();
    await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
    await second.expectScore(4, 1);
  });

  test('a board size that the other tab could not use starts a new game', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    const second = await other(game, page);
    await second.expectScore(4, 1);
    await page.route('**/FrontController', (route) => route.abort());
    await game.openSettings();
    await game.choose('mMasuCntMenu', '2');
    await page.locator('#appMenuModal .apply').click();
    await page.locator('#appMenuModal .start:enabled').click();
    await expect(page.locator('.game_msg.connection')).toBeVisible();
    await second.play(2, 5);
    await expect.poll(() => second.commands.slice(-2)).toEqual(['redraw', 'setSetting']);
    await second.expectScore(2, 2);
    await expect(second.square(4, 4).locator('.stone_white, .stone_black')).toHaveCount(1);
    await expect(second.square(5, 5).locator('.stone_white, .stone_black')).toHaveCount(1);
  });

  // B has a game on 8x8, and then A starts one on 10x10.
  async function largerGame(game, page) {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    const second = await other(game, page);
    await second.expectScore(4, 1);
    await game.openSettings();
    await game.choose('mMasuCntMenu', '2');
    await page.locator('#appMenuModal .apply').click();
    await page.locator('#appMenuModal .start:enabled').click();
    await game.expectScore(2, 2);
    return second;
  }

  for (const [name, act] of Object.entries({
    'a move': (tab) => tab.play(3, 5),
    'an undo': (tab) => tab.undo(),
  })) {
    test(`${name} shows a game with another board size`, async ({ game, page }) => {
      const second = await largerGame(game, page);
      await act(second);
      await expect(second.page.locator('.square-wrapper')).toHaveCount(100);
      await expect(second.page.locator('.game_msg')).toHaveText(/ほかのタブ/);
      await second.expectScore(2, 2);
      expect(await second.stones()).toBe(await game.stones());
      expect(second.commands.at(-1)).toBe('redraw');
    });
  }

  test('changing the hints in an old tab keeps the new game', async ({ game, page }) => {
    const second = await largerGame(game, page);
    await game.play(3, 5);
    await game.expectScore(4, 1);
    await second.openSettings();
    await second.choose('mAssist', '0');
    await second.apply();
    await expect(second.page.locator('.square-wrapper')).toHaveCount(100);
    await expect.poll(() => second.commands.slice(-2)).toEqual(['redraw', 'resume']);
    await second.expectScore(4, 1);
    await expect(second.page.locator('.cell_back_blue, .cell_back_red')).toHaveCount(0);
    expect(await second.stones()).toBe(await game.stones());
  });

  test('a tab that starts its own game brings the other one along', async ({ game, page }) => {
    const second = await largerGame(game, page);
    await second.reset();
    await second.expectScore(2, 2);
    await game.play(3, 5);
    await expect(page.locator('.square-wrapper')).toHaveCount(64);
    await second.play(2, 4);
    await second.expectScore(4, 1);
  });

  test('a lost reply does not count the result of the other tab', async ({ game, page }) => {
    test.slow(); // A whole game.
    await game.open({ Type: 0, speed: 'fast', MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
    await game.expectScore(2, 2);
    const second = await other(game, page);
    await second.expectScore(2, 2);
    await second.page.route('**/FrontController', (route) => route.abort());
    await second.playAnywhere();
    await expect(second.page.locator('.game_msg.connection')).toBeVisible();
    await second.page.unroute('**/FrontController');
    await game.finish();
    const counted = await page.evaluate((key) => localStorage.getItem(key), RECORD);
    expect(counted).not.toBeNull();
    await second.square(0, 0).click();
    await expect(second.page.locator('.game_msg.result')).toBeVisible();
    expect(await page.evaluate((key) => localStorage.getItem(key), RECORD)).toBe(counted);
  });

  test('new hints after the other tab has finished start a new game', async ({ game, page }) => {
    test.slow(); // A whole game.
    await game.open({ Type: 0, speed: 'fast', MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
    await game.expectScore(2, 2);
    const second = await other(game, page);
    await second.expectScore(2, 2);
    await second.playAnywhere(); // Both tabs have moves, so that the new game is shorter.
    await second.idle();
    await game.finish();
    const counted = await page.evaluate((key) => localStorage.getItem(key), RECORD);
    expect(counted).not.toBeNull();
    await second.openSettings();
    await second.choose('mAssist', '0');
    await second.apply();
    await expect(second.page.locator('.game_msg')).toHaveText(/新しい対局になりました/);
    await second.expectScore(2, 2);
    expect(await page.evaluate((key) => localStorage.getItem(key), RECORD)).toBe(counted);
  });

  test('counts a game only in the tab where it ended', async ({ game, page }) => {
    test.slow(); // A whole game.
    await game.open({ Type: 0, speed: 'fast', MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
    await game.expectScore(2, 2);
    const second = await other(game, page);
    await second.expectScore(2, 2);
    await game.finish();
    const counted = await page.evaluate((key) => localStorage.getItem(key), RECORD);
    expect(counted).not.toBeNull();
    await second.page.locator('.cell_back_blue, .cell_back_red').first().click();
    await expect(second.page.locator('.game_msg.result')).toBeVisible();
    expect(await page.evaluate((key) => localStorage.getItem(key), RECORD)).toBe(counted);
  });
});

test('a result whose reply was lost still counts', async ({ game, page }) => {
  test.slow(); // A whole game.
  await game.open({ Type: 0, speed: 'fast', MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
  await game.expectScore(2, 2);
  // Only the reply with the result gets lost.
  let lost = 0;
  await page.route('**/FrontController', async (route) => {
    const response = await route.fetch();
    if (!lost && (await response.text()).includes('"GameResult"')) {
      lost++;
      await route.abort();
    } else {
      await route.fulfill({ response });
    }
  });
  for (let move = 0; move < 32 && !lost; move++) {
    await game.playAnywhere();
    await game.idle();
  }
  expect(lost).toBe(1);
  expect(await page.evaluate((key) => localStorage.getItem(key), RECORD)).toBeNull();
  await game.play(0, 0); // Connects again.
  await expect(page.locator('.game_msg.result')).toBeVisible();
  const record = JSON.parse(await page.evaluate((key) => localStorage.getItem(key), RECORD));
  expect(record[0].win + record[0].lose + record[0].draw).toBe(1);
});

const { test, expect, COMMANDS } = require('./fixtures');

const TWO_PLAYERS = { Mode: 1, speed: 'fast' };
const undo = (page) => page.locator('.undo');

test('undo takes back one move of two players', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await expect(undo(page)).toBeDisabled();
  await game.play(2, 4);
  await game.expectScore(4, 1);
  const stones = await game.stones();
  await game.play(2, 5);
  await game.expectScore(3, 3);
  await undo(page).click();
  await game.expectScore(4, 1);
  expect(await game.stones()).toBe(stones);
  await expect(game.turn()).toHaveText(/プレイヤー2の番です/);
  await expect(game.square(2, 4)).toHaveClass(/last_move/);
  await undo(page).click();
  await game.expectScore(2, 2);
  await expect(undo(page)).toBeDisabled();
  await game.play(2, 4); // The game goes on from here.
  await game.expectScore(4, 1);
});

test('undo takes back the player\'s move with the answer of the CPU', async ({ game, page, server }) => {
  await game.open({ speed: 'fast' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(3, 3);
  await server.restart();
  await page.reload();
  await game.expectScore(3, 3);
  await undo(page).click();
  await game.expectScore(2, 2);
  await expect(undo(page)).toBeDisabled();
});

test('undo never takes back the opening of the CPU', async ({ game, page }) => {
  await game.open({ speed: 'fast', Player: 2 });
  await game.expectScore(4, 1);
  await expect(undo(page)).toBeDisabled();
  const opening = await game.stones();
  await page.locator('.cell_back_blue, .cell_back_red').first().click();
  await expect(undo(page)).toBeEnabled();
  await undo(page).click();
  await game.expectScore(4, 1);
  expect(await game.stones()).toBe(opening);
});

test('undo after a lost reply first shows what the server played', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await page.route(COMMANDS, async (route) => {
    await route.fetch();
    await route.abort();
  });
  await game.play(2, 5);
  await expect.poll(() => game.messages.length).toBe(1);
  await page.unroute(COMMANDS);
  await undo(page).click();
  await game.expectScore(3, 3);
  await undo(page).click();
  await game.expectScore(4, 1);
});

test('undo in a lost game starts a new one', async ({ game, page, server, context }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await context.clearCookies({ name: 'reversi-game' });
  await server.restart();
  await undo(page).click();
  await expect.poll(() => game.messages.length).toBe(1);
  expect(game.messages[0]).toContain('対局が切れました');
  await game.expectScore(2, 2);
});

test('a game with an undo does not count', async ({ game, page }) => {
  await game.open({ Type: 0, MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0, speed: 'fast' });
  await game.expectScore(2, 2);
  await page.locator('.cell_back_blue, .cell_back_red').first().click();
  await expect(undo(page)).toBeEnabled();
  await undo(page).click();
  await expect(undo(page)).toBeDisabled();
  await expect
    .poll(
      async () => {
        await page.evaluate(() => document.querySelector('.cell_back_blue, .cell_back_red')?.click());
        return game.messages.some((message) => message.startsWith('ゲーム終了'));
      },
      { intervals: [50], timeout: 20000 },
    )
    .toBe(true);
  await expect(page.locator('.game_msg.result')).toContainText('戦績には数えません');
  await expect(undo(page)).toBeDisabled();
  expect(await page.evaluate(() => localStorage.getItem('record-go'))).toBeNull();
});

test('the record dialog lists the moves', async ({ game, page }) => {
  await game.open({ ...TWO_PLAYERS, PlayerColor1: '#ff0000' });
  await game.expectScore(2, 2);
  const dialog = page.locator('#recordModal');
  const moves = dialog.locator('.moves li');
  const open = async () => {
    await page.locator('.record').click();
    await expect(dialog).toBeFocused(); // Faded in.
  };
  const close = async () => {
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
  };
  await open();
  await expect(dialog.locator('.no_moves')).toBeVisible();
  await close();
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await game.play(2, 5);
  await game.expectScore(3, 3);
  await open();
  await expect(moves).toHaveText(['プレイヤー1 e3', 'プレイヤー2 f3']);
  await expect(moves.first().locator('.stone')).toHaveCSS('background-color', 'rgb(255, 0, 0)');
  await expect(dialog.locator('.no_moves')).toBeHidden();
  await close();
  await game.openSettings();
  await page.locator('#playerColor1').fill('#0000ff');
  await game.apply();
  await expect(moves.first().locator('.stone')).toHaveCSS('background-color', 'rgb(0, 0, 255)');
  await undo(page).click();
  await game.expectScore(4, 1);
  await expect(moves).toHaveText(['プレイヤー1 e3']);
  await page.reload();
  await expect(moves).toHaveText(['プレイヤー1 e3']);
  await game.reset();
  await game.expectScore(2, 2);
  await expect(moves).toHaveCount(0);
});

test('the record can be cleared, after a question', async ({ game, page }) => {
  await page.addInitScript(() => {
    if (!sessionStorage.getItem('seeded')) localStorage.setItem('record-go', '[{"win":3,"lose":1,"draw":0}]');
    sessionStorage.setItem('seeded', '1');
  });
  await game.open();
  await game.expectScore(2, 2);
  await page.locator('.record').click();
  const first = page.locator('#mRecord li').first();
  await expect(first).toHaveText('弱い: 3勝 1敗 0分');
  const clear = page.getByRole('button', { name: '戦績を消す' });
  await clear.click();
  const keep = page.getByRole('button', { name: 'やめる' });
  await expect(keep).toBeFocused();
  await keep.click();
  await expect(clear).toBeFocused();
  await expect(first).toHaveText('弱い: 3勝 1敗 0分');
  // Closing the dialog drops the question.
  await clear.click();
  await page.keyboard.press('Escape');
  await expect(page.locator('#recordModal')).toBeHidden();
  await page.locator('.record').click();
  await expect(clear).toBeVisible();
  await expect(keep).toBeHidden();
  await clear.click();
  await page.getByRole('button', { name: '消す', exact: true }).click();
  await expect(first).toHaveText('弱い: 0勝 0敗 0分');
  await page.reload();
  await expect(first).toHaveText('弱い: 0勝 0敗 0分');
});

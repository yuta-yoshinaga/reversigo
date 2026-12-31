const { test, expect } = require('./fixtures');
const { LegacyServer } = require('./legacy-server');

// How the page is set up for each of the other versions.
const VERSIONS = {
  reversiphp: {
    form: { url: '/scripts/Controller/index.php', para: 'fields', funcs: 'list', empty: [] },
    options: { url: 'scripts/Controller/index.php', para: 'fields' },
  },
  reversiruby: {
    form: { url: '/FrontController', para: 'json', funcs: 'object', empty: {}, reportsLost: true },
    options: {},
  },
  ReversiPython: {
    form: { url: '/FrontController', para: 'json', funcs: 'object', empty: { funcs: {} }, header: 'x-csrftoken' },
    options: { headers: { 'X-CSRFToken': 'token' } },
  },
};
const TWO_PLAYERS = { Mode: 1, speed: 'fast' };

async function useOptions(page, options) {
  await page.route((url) => url.pathname === '/', async (route) => {
    const response = await route.fetch();
    const body = (await response.text()).replace("Reversi.start('#reversi')", `Reversi.start('#reversi', ${JSON.stringify(options)})`);
    await route.fulfill({ response, body });
  });
}

for (const [name, { form, options }] of Object.entries(VERSIONS)) {
  test.describe(name, () => {
    let legacy;

    test.beforeEach(async ({ game, page, server }) => {
      legacy = new LegacyServer(server.url, form);
      await legacy.start();
      await useOptions(page, { dialect: 'legacy', ...options });
      game.server = legacy; // The page is opened from here.
    });

    test.afterEach(async () => {
      await legacy.stop();
      expect(legacy.rejected, 'requests these versions do not understand').toEqual([]);
    });

    test('plays, applies settings and resets', async ({ game, page }) => {
      await game.open(TWO_PLAYERS);
      await game.expectScore(2, 2);
      await expect(page.locator('.game_buttons .btn')).toHaveText(['リセット', '設定']);
      await game.play(2, 4);
      await game.expectScore(4, 1);
      await expect(game.turn()).toHaveText(/プレイヤー2の番です/);
      await game.play(0, 0);
      await expect.poll(() => game.messages).toEqual(['エラー\nそのマスには置けません。']);

      await game.openSettings();
      await game.choose('mMasuCntMenu', 0);
      await page.locator('#appMenuModal .apply').click();
      await page.locator('#appMenuModal .start').click();
      await expect(page.locator('.square-wrapper')).toHaveCount(36);
      await game.expectScore(2, 2);
      await game.play(1, 3);
      await game.expectScore(4, 1);
      await game.reset();
      await game.expectScore(2, 2);
      expect(legacy.commands).toEqual(['setSetting', 'reversiPlay', 'reversiPlay', 'setSetting', 'reversiPlay', 'setSetting']);
    });
  });
}

test.describe('a server without the newer commands', () => {
  let legacy;

  test.beforeEach(async ({ game, page, server }) => {
    legacy = new LegacyServer(server.url, { ...VERSIONS.reversiruby.form, reportsLost: false });
    await legacy.start();
    await useOptions(page, { dialect: 'legacy' });
    game.server = legacy;
  });

  test.afterEach(async () => {
    await legacy.stop();
    expect(legacy.rejected).toEqual([]);
  });

  test('answers with the moves of the CPU', async ({ game }) => {
    await game.open({ speed: 'fast' });
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(3, 3);
    await expect(game.turn()).toHaveText(/あなたはプレイヤー1です/);
  });

  test('keeps the result on the screen and counts no record', async ({ game, page }) => {
    test.slow(); // A whole game.
    await game.open({ ...TWO_PLAYERS, MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
    await game.expectScore(2, 2);
    const result = await game.finish();
    await expect(result.getByRole('button', { name: '閉じる' })).toBeVisible();
    await expect(result).not.toContainText('戦績');
    expect(await page.evaluate(() => localStorage.getItem('record-go'))).toBeNull();
    // The server has nothing to draw for a move after the end.
    const commands = legacy.commands.length;
    await game.play(0, 0);
    await expect.poll(() => legacy.commands.length).toBe(commands + 1);
    await expect(result).toBeVisible();
    // The game is over, so a reset does not ask.
    await page.locator('.reset').click();
    await game.expectScore(2, 2);
    await expect(page.locator('#resetModal')).toBeHidden();
  });

  test('offers only the levels these servers know', async ({ game, page }) => {
    await game.open();
    await game.openSettings();
    await expect(page.locator('#mType label')).toHaveText(['弱い', '普通', '強い']);
  });

  test('starts a new game after a reload', async ({ game, page }) => {
    await game.open(TWO_PLAYERS);
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await page.reload();
    await game.expectScore(2, 2);
    expect(legacy.commands).toEqual(['setSetting', 'reversiPlay', 'setSetting']);
  });

  test('starts a new game when a legal move is refused', async ({ game, page, server, context }) => {
    await game.open(TWO_PLAYERS);
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await game.play(0, 0); // Not legal, so this is no sign of a lost game.
    await expect.poll(() => game.messages).toEqual(['エラー\nそのマスには置けません。']);
    await game.expectScore(4, 1);
    await context.clearCookies({ name: 'reversi-game' });
    await server.restart();
    await game.playAnywhere();
    await expect.poll(() => game.messages.at(-1)).toContain('対局が切れました');
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
  });

  test('starts a new game without hints when the server reports the lost game', async ({ game, server, context }) => {
    legacy.form = VERSIONS.reversiruby.form;
    await game.open({ ...TWO_PLAYERS, Assist: 0 });
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await context.clearCookies({ name: 'reversi-game' });
    await server.restart();
    await game.play(2, 3);
    await expect.poll(() => game.messages.at(-1)).toContain('対局が切れました');
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
  });

  test('starts a new game after a lost reply', async ({ game, page }) => {
    await game.open(TWO_PLAYERS);
    await game.expectScore(2, 2);
    await page.route('**/FrontController', async (route) => {
      await route.fetch();
      await route.abort();
    });
    await game.play(2, 4);
    await expect.poll(() => game.messages.join()).toContain('通信エラー');
    await page.unroute('**/FrontController');
    await game.play(2, 4);
    await expect.poll(() => game.messages.join()).toContain('新しい対局を始めます');
    await expect(page.locator('.game_msg.connection')).toHaveCount(0);
    await game.expectScore(2, 2);
    await game.play(2, 4);
    await game.expectScore(4, 1);
    expect(legacy.commands).toEqual(['setSetting', 'reversiPlay', 'setSetting', 'reversiPlay']);
  });
});

const ALL_FEATURES = ['resume', 'redraw', 'undo', 'changeSettings', 'Moves', 'GameResult', 'Type3'];

test('without changeSettings, other hints need a new game', async ({ game, page }) => {
  await useOptions(page, { features: ALL_FEATURES.filter((feature) => feature !== 'changeSettings') });
  await game.open(TWO_PLAYERS);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await game.openSettings();
  await game.choose('mAssist', '0');
  await page.locator('#appMenuModal .apply').click();
  await expect(page.locator('#appMenuModal')).toHaveClass(/asking/);
  await page.locator('#appMenuModal .start').click();
  await game.expectScore(2, 2);
  expect(game.commands).toEqual(['resume', 'reversiPlay', 'setSetting']);
});

// Each feature can be missing on its own.
for (const { missing, buttons, moves, record } of [
  { missing: ['undo'], buttons: ['リセット', '設定', '記録'], moves: 1, record: 1 },
  { missing: ['Moves'], buttons: ['リセット', '設定', '記録'], moves: 0, record: 1 },
  { missing: ['GameResult'], buttons: ['リセット', '設定', '記録', '待った'], moves: 1, record: 0 },
  // As reversinodejs uses the page.
  { missing: ['resume', 'redraw', 'undo', 'Moves', 'Type3'], buttons: ['リセット', '設定', '記録'], moves: 0, record: 1 },
]) {
  test(`shows only what works without ${missing}`, async ({ game, page }) => {
    const features = ALL_FEATURES.filter((feature) => !missing.includes(feature));
    await useOptions(page, { features });
    await game.open(TWO_PLAYERS);
    await game.expectScore(2, 2);
    await expect(page.locator('.game_buttons .btn')).toHaveText(buttons);
    await page.locator('.record').click();
    await expect(page.locator('#recordModal')).toBeFocused();
    await expect(page.getByText('この対局の棋譜')).toHaveCount(moves);
    await expect(page.locator('#recordModal .moves')).toHaveCount(moves);
    await expect(page.getByText('CPUとの戦績')).toHaveCount(record);
    await expect(page.locator('#recordModal .clear')).toHaveCount(record);
    await expect(page.locator('#recordModal hr')).toHaveCount(moves && record);
  });
}

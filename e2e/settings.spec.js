const { test, expect, COMMANDS, SETTING } = require('./fixtures');

test('the player color settings name stones in their labels and inputs', async ({ game, page }) => {
  await game.open();
  await game.openSettings();
  for (const player of [1, 2]) {
    const name = `プレイヤー${player}の石の色`;
    await expect(page.getByText(name, { exact: true })).toBeVisible();
    await expect(page.getByRole('textbox', { name, exact: true })).toBeVisible();
  }
});

test('applied settings survive a reload', async ({ game, page }) => {
  await game.open();
  await game.expectScore(2, 2);
  await game.openSettings();
  await game.choose('mMode', '1');
  await game.choose('mMasuCntMenu', '0');
  await game.choose('mTheme', 'Darkly');
  await page.locator('#playerColor2').fill('#ff0000');
  await game.apply();
  const check = async () => {
    await expect(page.locator('.square-wrapper')).toHaveCount(36);
    await expect(game.turn()).toHaveText(/プレイヤー1の番です/);
    await expect(page.locator('head link[href*="/theme/"]')).toHaveAttribute('href', './css/theme/Darkly/bootstrap.min.css');
    await expect(page.locator('.stone_white').first()).toHaveCSS('background-color', 'rgb(255, 0, 0)');
  };
  await check();
  await page.reload();
  await check();
});

const CLOSE = {
  'the cancel button': (page) => page.getByRole('button', { name: 'キャンセル' }).click(),
  'the close button': (page) => page.getByRole('button', { name: '閉じる' }).click(),
  Escape: (page) => page.keyboard.press('Escape'),
  'a click outside': (page) => page.mouse.click(5, 300),
};

for (const [name, close] of Object.entries(CLOSE)) {
  test(`closing with ${name} keeps the settings`, async ({ game, page }) => {
    await game.open({ MasuCntMenu: 2, MasuCnt: 10 });
    await expect(page.locator('.square-wrapper')).toHaveCount(100);
    const saved = await page.evaluate((key) => localStorage.getItem(key), SETTING);
    // 720 px high, less 100 px, for 10 squares. The size changes in a short transition.
    await expect(game.square(0, 0)).toHaveCSS('width', '62px');
    await game.openSettings();
    await page.getByRole('button', { name: 'デフォルト設定' }).click();
    await expect(game.chosen('mMasuCntMenu')).toHaveValue('1');
    await close(page);
    await expect(page.locator('#appMenuModal')).toBeHidden();
    await expect(game.chosen('mMasuCntMenu')).toHaveValue('2');
    expect(await page.evaluate((key) => localStorage.getItem(key), SETTING)).toBe(saved);
    // A resize lays the board out again, from the live settings.
    const { height, width: viewWidth } = page.viewportSize();
    await page.setViewportSize({ width: viewWidth + 10, height });
    await page.waitForTimeout(1000); // The page reacts after 200 ms, and then the transition runs.
    await expect(game.square(0, 0)).toHaveCSS('width', '62px');
  });
}

test('changing only the theme and the colors keeps the game', async ({ game, page }) => {
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  const stones = await game.stones();
  const hints = await page.locator('.cell_back_blue, .cell_back_red').count();
  game.commands.length = 0;
  await game.openSettings();
  await game.choose('mTheme', 'Darkly');
  await page.locator('#playerColor2').fill('#ff0000');
  await page.locator('#backGrdColor').fill('#004000');
  await game.apply();
  await expect(page.locator('.stone_white').first()).toHaveCSS('background-color', 'rgb(255, 0, 0)');
  await expect(game.square(0, 0)).toHaveCSS('background-color', 'rgb(0, 64, 0)');
  await expect(page.locator('head link[href*="/theme/"]')).toHaveAttribute('href', './css/theme/Darkly/bootstrap.min.css');
  await game.expectScore(4, 1);
  expect(await game.stones()).toBe(stones);
  await expect(page.locator('.cell_back_blue, .cell_back_red')).toHaveCount(hints);
  expect(game.commands).toEqual([]);
  await game.play(2, 5);
  await game.expectScore(3, 3);
  await page.reload();
  await game.expectScore(3, 3);
  await expect(page.locator('.stone_white').first()).toHaveCSS('background-color', 'rgb(255, 0, 0)');
});

test.describe('changing how the game is played', () => {
  const saved = (page) => page.evaluate((key) => JSON.parse(localStorage.getItem(key)), SETTING);

  test.beforeEach(async ({ game }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.expectScore(2, 2);
  });

  test('starts a new game at once when no move was made', async ({ game, page }) => {
    await game.openSettings();
    await game.choose('mType', '0');
    await game.apply();
    await game.expectScore(2, 2);
    expect(game.commands).toEqual(['resume', 'setSetting']);
    expect((await saved(page)).Type).toBe(0);
  });

  test('a double click on a small phone does not answer the question', async ({ game, page }) => {
    await page.setViewportSize({ width: 320, height: 568 });
    await expect(game.square(0, 0)).toHaveCSS('width', '38.75px'); // The squares have stopped moving.
    await game.play(2, 4);
    await game.expectScore(4, 1);
    game.commands.length = 0;
    await game.openSettings();
    await game.choose('mType', '0');
    await page.locator('#appMenuModal .apply').dblclick();
    await expect(page.getByRole('button', { name: '新しく始める' })).toBeEnabled();
    await expect(page.locator('#appMenuModal')).toBeVisible();
    expect(game.commands).toEqual([]);
    await game.expectScore(4, 1);
  });

  test('asks first while it is not known whether a game goes on', async ({ game, page }) => {
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await page.route(COMMANDS, (route) => route.abort());
    await page.reload();
    await expect(page.locator('.game_msg.connection')).toBeVisible();
    await page.unroute(COMMANDS);
    game.commands.length = 0;
    await game.openSettings();
    await game.choose('mType', '0');
    await page.locator('#appMenuModal .apply').click();
    await page.getByRole('button', { name: '設定に戻る' }).click();
    await page.keyboard.press('Escape');
    await expect(page.locator('#appMenuModal')).toBeHidden();
    await page.locator('.reset').click();
    await page.getByRole('button', { name: '対局を続ける' }).click();
    expect(game.commands).toEqual([]);
    await game.play(0, 0); // Connects again.
    await game.expectScore(4, 1);
  });

  test('asks first during a game', async ({ game, page }) => {
    await game.play(2, 4);
    await game.expectScore(4, 1);
    const before = await saved(page);
    game.commands.length = 0;
    const dialog = page.locator('#appMenuModal');
    await game.openSettings();
    await game.choose('mType', '0');
    await game.choose('mTheme', 'Darkly');
    await dialog.locator('.apply').click();
    const back = page.getByRole('button', { name: '設定に戻る' });
    await expect(back).toBeFocused();
    expect(await saved(page)).toEqual(before);
    // Going back keeps the choices, and closing the dialog drops them.
    await back.click();
    await expect(game.chosen('mType')).toHaveValue('0');
    await dialog.locator('.apply').click();
    await expect(back).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    expect(await saved(page)).toEqual(before);
    expect(game.commands).toEqual([]);
    await page.reload();
    await game.expectScore(4, 1);
    // The next time, the dialog starts with the settings again.
    await game.openSettings();
    await expect(back).toBeHidden();
    await expect(game.chosen('mType')).toHaveValue('1');
    await game.choose('mType', '0');
    await dialog.locator('.apply').click();
    await page.getByRole('button', { name: '新しく始める' }).click();
    await expect(dialog).toBeHidden();
    await game.expectScore(2, 2);
    expect((await saved(page)).Type).toBe(0);
    await page.reload();
    await game.expectScore(2, 2);
  });
});

test.describe('changing hints, speed and end animation during a game', () => {
  const hints = (page) => page.locator('.cell_back_blue, .cell_back_red');

  test('keeps the game, also after a reload', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await expect(hints(page)).toHaveCount(3);
    const stones = await game.stones();
    game.commands.length = 0;
    await game.openSettings();
    await game.choose('mAssist', '0');
    await game.choose('mGameSpd', '2');
    await game.choose('mEndAnim', '0');
    await game.apply(); // No question.
    await expect(hints(page)).toHaveCount(0);
    await game.expectScore(4, 1);
    expect(game.commands).toEqual(['resume']);
    await page.reload();
    await game.expectScore(4, 1);
    expect(await game.stones()).toBe(stones);
    await expect(hints(page)).toHaveCount(0);
    await game.play(2, 5);
    await game.expectScore(3, 3);
    await expect(hints(page)).toHaveCount(0);
    // The server keeps them too: after a restart it has only its cookie.
    await game.server.restart();
    await game.play(2, 6);
    await game.idle();
    await expect(hints(page)).toHaveCount(0);
    expect(game.commands).toEqual(['resume', 'resume', 'reversiPlay', 'reversiPlay']);
  });

  test('waits until the CPU has answered', async ({ game, page }) => {
    await game.open({ speed: 'slow' });
    await game.expectScore(2, 2);
    await game.openSettings();
    await game.choose('mAssist', '0');
    // Apply as soon as the player's stone is drawn. The CPU waits for a second after it.
    const busy = await page.evaluate(async () => {
      const square = document.querySelector('.square-wrapper[data-y="2"][data-x="4"]');
      square.click();
      while (!square.querySelector('.stone_black')) await new Promise((resolve) => setTimeout(resolve, 5));
      const before = document.querySelector('.reversi_field').dataset.busy;
      document.querySelector('#appMenuModal .apply').click();
      return before;
    });
    expect(busy).toBe('true');
    expect(game.commands).toEqual(['resume', 'reversiPlay']);
    await expect.poll(() => game.commands).toEqual(['resume', 'reversiPlay', 'resume']);
    await game.expectScore(3, 3);
    await expect(hints(page)).toHaveCount(0);
  });

  test('is made up for when the connection fails', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.play(2, 4);
    await game.expectScore(4, 1);
    await page.route(COMMANDS, (route) => route.abort());
    await game.openSettings();
    await game.choose('mAssist', '0');
    await game.apply();
    await expect(page.locator('.game_msg.connection')).toBeVisible();
    await page.unroute(COMMANDS);
    game.commands.length = 0;
    await game.play(2, 5); // Connects again and applies the settings.
    await expect(hints(page)).toHaveCount(0);
    await game.expectScore(4, 1);
    expect(game.commands).toEqual(['resume']);
    await expect(page.locator('.game_msg.connection')).toHaveCount(0);
  });

  test('first draws a board whose reply was lost', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.expectScore(2, 2);
    // The server plays the move, but the page does not learn it.
    await page.route(COMMANDS, async (route) => {
      await route.fetch();
      await route.abort();
    });
    await game.play(2, 4);
    await expect(page.locator('.game_msg.connection')).toBeVisible();
    await page.unroute(COMMANDS);
    game.commands.length = 0;
    await game.openSettings();
    await game.choose('mAssist', '0');
    await game.apply();
    expect(game.commands).toEqual([]);
    await game.play(0, 0);
    await expect.poll(() => game.commands).toEqual(['redraw', 'resume']);
    await game.expectScore(4, 1);
    await expect(hints(page)).toHaveCount(0);
  });

  test('leaves the result alone', async ({ game, page }) => {
    test.slow(); // A whole game.
    await game.open({ Mode: 1, speed: 'fast', MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0 });
    await game.expectScore(2, 2);
    const result = await game.finish();
    game.commands.length = 0;
    await game.openSettings();
    await game.choose('mAssist', '0');
    await game.apply();
    await expect(result).toBeVisible();
    await result.locator('.again').click();
    await game.expectScore(2, 2);
    expect(game.commands).toEqual(['setSetting']);
    await expect(hints(page)).toHaveCount(0);
  });
});

test('an unreadable color keeps the previous one', async ({ game, page }) => {
  // An older version could store such a value.
  await game.open({ BackGroundColor: '', PlayerColor2: '#ff0000' });
  await game.expectScore(2, 2);
  await expect(game.square(0, 0)).toHaveCSS('background-color', 'rgb(0, 255, 0)');
  await game.openSettings();
  await page.locator('#backGrdColor').fill('');
  await page.locator('#playerColor2').fill('red');
  await game.apply();
  await expect(game.square(0, 0)).toHaveCSS('background-color', 'rgb(0, 255, 0)');
  await expect(page.locator('.stone_white').first()).toHaveCSS('background-color', 'rgb(255, 0, 0)');
});

test('new colors apply while the CPU is still answering', async ({ game, page }) => {
  await game.open({ speed: 'slow' });
  await game.expectScore(2, 2);
  await game.openSettings();
  await page.locator('#playerColor2').fill('#ff0000');
  // Both clicks fit into the second that the CPU waits.
  await page.evaluate(() => {
    document.querySelector('.square-wrapper[data-y="2"][data-x="4"]').click();
    document.querySelector('#appMenuModal .apply').click();
  });
  await game.expectScore(3, 3);
  for (const stone of await page.locator('.stone_white').all()) {
    await expect(stone).toHaveCSS('background-color', 'rgb(255, 0, 0)');
  }
  expect(game.commands).toEqual(['resume', 'reversiPlay']);
});

test.describe('saved settings that are damaged', () => {
  // openWith loads the page with this text as the saved settings.
  async function openWith(game, page, text) {
    await page.addInitScript(({ key, value }) => localStorage.setItem(key, value), { key: SETTING, value: text });
    await page.goto(game.server.url);
  }

  const DEFAULTS = { Mode: 0, Type: 1, Player: 1, Assist: 1, GameSpd: 1, EndAnim: 1, MasuCntMenu: 1, MasuCnt: 8, PlayCpuInterVal: 500,
    PlayDrawInterVal: 50, EndDrawInterVal: 46, EndInterVal: 500, Theme: 'Cerulean', PlayerColor1: '#000000', PlayerColor2: '#ffffff',
    BackGroundColor: '#00ff00', BorderColor: '#000000' };

  // sentSettings loads the page and returns the settings that it sends.
  async function sentSettings(game, page, text) {
    const request = page.waitForRequest('**/FrontController');
    await openWith(game, page, text);
    const sent = JSON.parse(new URLSearchParams((await request).postData()).get('para'));
    await game.expectScore(2, 2);
    expect(game.errors).toEqual([]);
    return sent;
  }

  for (const text of ['{broken', '', 'null', '[]', '"x"', '5', '{}']) {
    test(`starts with the defaults: ${text || 'empty'}`, async ({ game, page }) => {
      expect(await sentSettings(game, page, text)).toEqual(DEFAULTS);
      await expect(page.locator('.square-wrapper')).toHaveCount(64);
      await game.play(2, 4);
      await game.expectScore(3, 3);
    });
  }

  for (const damage of [
    { Theme: 'a"b' }, { Theme: 'Nope' }, { Theme: 5 }, { Theme: null },
    { Mode: 9, Type: -1, Player: 0, Assist: 2, GameSpd: 'x', EndAnim: null, MasuCntMenu: 1.5 },
    { Theme: { toString: 1 }, PlayerColor1: ['#000000'], BorderColor: { toString: 1 } },
    { MasuCnt: 1000 }, { MasuCnt: 7 }, { PlayCpuInterVal: 1e9, PlayDrawInterVal: 'x', EndDrawInterVal: -1, EndInterVal: null },
  ]) {
    test(`replaces only the damaged values: ${JSON.stringify(damage)}`, async ({ game, page }) => {
      const sent = await sentSettings(game, page, JSON.stringify({ ...DEFAULTS, PlayerColor2: '#ff0000', ...damage }));
      expect(sent).toEqual({ ...DEFAULTS, PlayerColor2: '#ff0000' });
      await expect(page.locator('.square-wrapper')).toHaveCount(64);
      await game.openSettings();
      await expect(game.chosen('mTheme')).toHaveValue('Cerulean');
      await expect(game.chosen('mMasuCntMenu')).toHaveValue('1');
    });
  }

  test('keeps every value that the dialog can store', async ({ game, page }) => {
    const chosen = { Mode: 1, Type: 3, Player: 2, Assist: 0, GameSpd: 2, EndAnim: 0, MasuCntMenu: 0, MasuCnt: 6, PlayCpuInterVal: 1000,
      PlayDrawInterVal: 100, EndDrawInterVal: 166, EndInterVal: 500, Theme: 'Yeti', PlayerColor1: '#111111', PlayerColor2: '#ff0000',
      BackGroundColor: '#222222', BorderColor: '#333333' };
    expect(await sentSettings(game, page, JSON.stringify(chosen))).toEqual(chosen);
    await expect(page.locator('.square-wrapper')).toHaveCount(36);
  });
});

test('a first visit plays black against the normal CPU', async ({ game, page }) => {
  const request = page.waitForRequest(COMMANDS);
  await page.goto(game.server.url);
  const sent = JSON.parse(new URLSearchParams((await request).postData()).get('para'));
  expect([sent.Mode, sent.Type, sent.Player]).toEqual([0, 1, 1]);
  await game.openSettings();
  await expect(page.getByRole('radiogroup', { name: '先手・後手' }).locator('label')).toHaveText(['先手', '後手']);
  await expect(game.chosen('mType')).toHaveValue('1');
  await expect(game.chosen('mPlayer')).toHaveValue('1');
});

for (const [GameSpd, limit] of [[0, 1000], [1, 3000], [2, 6000]]) {
  test(`the end animation of speed ${GameSpd} takes at most ${limit} ms on every board`, async ({ game, page }) => {
    await page.goto(game.server.url);
    for (const MasuCntMenu of [0, 1, 2, 3, 4, 5]) {
      const { EndDrawInterVal, MasuCnt } = await page.evaluate((s) => savedSetting(JSON.stringify(s)), { GameSpd, MasuCntMenu });
      expect(EndDrawInterVal).toBeGreaterThan(0);
      expect(EndDrawInterVal * MasuCnt * MasuCnt).toBeLessThanOrEqual(limit);
    }
  });
}

for (const [old, theme] of [['Paper', 'Materia'], ['Readable', 'Litera']]) {
  test(`the stored theme ${old} becomes ${theme}, its new name`, async ({ game, page }) => {
    await game.open({ Theme: old });
    await game.expectScore(2, 2);
    await expect(page.locator('head link[href*="/theme/"]')).toHaveAttribute('href', `./css/theme/${theme}/bootstrap.min.css`);
    await expect(game.chosen('mTheme')).toHaveValue(theme);
  });
}

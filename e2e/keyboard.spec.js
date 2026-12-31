const { test, expect } = require('./fixtures');

const TWO_PLAYERS = { Mode: 1, speed: 'fast' };

test('a game can be played with the keyboard', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await expect(page.locator('.square-wrapper[tabindex="0"]')).toHaveCount(1); // One stop for the Tab key.
  await game.square(0, 0).focus();
  await page.keyboard.press('ArrowUp'); // Stays at the edge.
  await page.keyboard.press('ArrowLeft');
  await expect(game.square(0, 0)).toBeFocused();
  for (const key of ['ArrowDown', 'ArrowDown', 'End', 'ArrowRight', 'ArrowLeft', 'ArrowLeft', 'ArrowLeft']) await page.keyboard.press(key);
  await expect(game.square(2, 4)).toBeFocused();
  await expect(page.locator('.square-wrapper[tabindex="0"]')).toHaveCount(1);
  await expect(game.square(2, 4)).toHaveAttribute('tabindex', '0');
  await page.keyboard.press('Enter');
  await game.expectScore(4, 1);
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press(' ');
  await game.expectScore(3, 3);
  await expect(game.square(2, 5)).toBeFocused(); // Drawing does not move the player away.
  await page.keyboard.press('Home');
  await expect(game.square(2, 0)).toBeFocused();
  expect(game.commands).toEqual(['resume', 'reversiPlay', 'reversiPlay']);
});

test('the focused square has an outline, but a clicked one has none', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.square(0, 0).click();
  await expect(game.square(0, 0)).toHaveCSS('outline-style', 'none');
  await page.keyboard.press('ArrowRight');
  await expect(game.square(0, 1)).toHaveCSS('outline-style', 'solid');
});

test('the keys on the board neither scroll nor repeat, and leave shortcuts alone', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await page.addStyleTag({ content: 'body { padding-bottom: 3000px; }' });
  await game.square(0, 0).focus();
  game.commands.length = 0;
  for (const key of ['Control+Enter', 'Alt+Enter', 'ArrowDown', 'ArrowDown', 'ArrowDown', 'ArrowDown', 'ArrowDown']) await page.keyboard.press(key);
  await expect(game.square(5, 0)).toBeFocused();
  expect(game.commands).toEqual([]);
  // The square is not a legal one, so every accepted key would send a command.
  await page.keyboard.down(' ');
  await expect.poll(() => game.messages.length).toBe(1);
  for (let i = 0; i < 5; i++) {
    await page.keyboard.down(' '); // A key that is held down repeats.
    await page.waitForTimeout(50);
  }
  await page.keyboard.up(' ');
  expect(game.commands).toEqual(['reversiPlay']);
  expect(await page.evaluate(() => scrollY)).toBe(0);
});

test('a lost game keeps the place on the board', async ({ game, page, server, context }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.square(2, 4).focus();
  await page.keyboard.press('Enter');
  await game.expectScore(4, 1);
  await context.clearCookies({ name: 'reversi-game' });
  await server.restart();
  await page.keyboard.press('Enter');
  await expect.poll(() => game.messages.length).toBe(1);
  await game.expectScore(2, 2);
  await expect(game.square(2, 4)).toBeFocused();
});

test('undoing the first move with the keyboard leads back to the board', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await game.square(2, 4).focus();
  await page.keyboard.press('Enter');
  await game.expectScore(4, 1);
  await page.locator('.undo').focus();
  await page.keyboard.press('Enter');
  await game.expectScore(2, 2);
  await expect(game.square(2, 4)).toBeFocused();
});

test('names the squares and the last move for screen readers', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
  await expect(page.getByRole('grid').getByRole('row')).toHaveCount(8);
  await expect(page.getByRole('gridcell')).toHaveCount(64);
  await expect(game.square(0, 0)).toHaveAttribute('aria-label', 'a1 空き');
  await expect(game.square(2, 4)).toHaveAttribute('aria-label', 'e3 置けます');
  await expect(game.square(3, 4)).toHaveAttribute('aria-label', 'e4 プレイヤー2の石');
  const lastMove = page.locator('.last_move_text');
  await expect(lastMove).toHaveText('');
  await game.play(2, 4);
  await expect(game.square(3, 4)).toHaveAttribute('aria-label', 'e4 プレイヤー1の石');
  await expect(lastMove).toHaveText('プレイヤー1が e3 に置きました');
  await game.play(2, 5);
  await expect(lastMove).toHaveText('プレイヤー2が f3 に置きました');
  // Taking a move back must not sound like a new move.
  await page.locator('.undo').click();
  await expect(lastMove).toHaveText('待ったをしました。直前の手は プレイヤー1の e3 です');
  await page.locator('.undo').click();
  await expect(lastMove).toHaveText('待ったをしました。');
});

test('the settings work with the keyboard', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.expectScore(2, 2);
  await page.locator('.setting').focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('#appMenuModal')).toBeFocused(); // Faded in.
  const sizes = page.getByRole('radiogroup', { name: '縦横マス数' });
  await expect(sizes.getByRole('radio', { name: '8', exact: true })).toBeChecked();
  await sizes.getByRole('radio', { name: '8', exact: true }).focus();
  await page.keyboard.press('ArrowLeft');
  await expect(sizes.getByRole('radio', { name: '6', exact: true })).toBeChecked();
  await expect(game.chosen('mMasuCntMenu')).toHaveValue('0');
  await page.locator('#appMenuModal .apply').focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('.square-wrapper')).toHaveCount(36);
  await expect(page.locator('#appMenuModal')).toBeHidden();
  await expect(page.locator('.setting')).toBeFocused();
});

test('every setting has a name, and the chosen value is marked', async ({ game, page }) => {
  await game.open({ Type: 0, MasuCntMenu: 0, MasuCnt: 6, Theme: 'Darkly' });
  await expect(page.locator('.square-wrapper')).toHaveCount(36);
  await game.openSettings();
  await page.mouse.move(0, 0); // A label under the pointer looks different.
  await page.addStyleTag({ content: '* { transition: none !important; }' });
  const check = async () => {
    // In each group, one label looks different from all others: that of the chosen value.
    const groups = await page.locator('#appMenuModal [role="radiogroup"]').evaluateAll((all) =>
      all.map((group) => {
        const radios = [...group.querySelectorAll('input')];
        const color = (input) => getComputedStyle(input.labels[0]).backgroundColor;
        const count = (input) => radios.filter((other) => color(other) === color(input)).length;
        return radios.map((input) => [input.checked, radios.length === 2 ? null : count(input) === 1]);
      }),
    );
    expect(groups).toHaveLength(8);
    for (const radios of groups) {
      expect(radios.filter(([checked]) => checked)).toHaveLength(1);
      for (const [checked, stands] of radios) if (stands !== null) expect(stands).toBe(checked);
    }
  };
  await check();
  await page.getByRole('button', { name: 'デフォルト設定' }).click();
  await check();
  await game.choose('mType', '1');
  await page.locator('#mType').click({ position: { x: 2, y: 2 } }); // takes the pointer and the focus away
  await check();
  await expect(page.locator('#appMenuModal .minicolor:not([aria-label])')).toHaveCount(0);
});

test('texts for screen readers take no space on the page', async ({ game, page }) => {
  await game.open(TWO_PLAYERS);
  await game.play(2, 4);
  await expect(page.locator('.last_move_text')).not.toBeEmpty();
  const box = await page.locator('.last_move_text').boundingBox();
  expect(Math.max(box.width, box.height)).toBeLessThanOrEqual(1);
});

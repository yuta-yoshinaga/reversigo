const { test, expect } = require('./fixtures');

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
  'the cancel button': (page) => page.locator('#appMenuModal .btn-default').click(),
  'the close button': (page) => page.locator('#appMenuModal .close').click(),
  Escape: (page) => page.keyboard.press('Escape'),
  'a click outside': (page) => page.mouse.click(5, 300),
};

for (const [name, close] of Object.entries(CLOSE)) {
  test(`closing with ${name} keeps the settings`, async ({ game, page }) => {
    await game.open({ MasuCntMenu: 2, MasuCnt: 10 });
    await expect(page.locator('.square-wrapper')).toHaveCount(100);
    const saved = await page.evaluate(() => localStorage.getItem('appSetting-go'));
    // 720 px high, less 100 px, for 10 squares. The size changes in a short transition.
    await expect(game.square(0, 0)).toHaveCSS('width', '62px');
    await game.openSettings();
    await page.locator('#appMenuModal .btn-warning').click();
    await expect(game.chosen('mMasuCntMenu')).toHaveValue('1');
    await close(page);
    await expect(page.locator('#appMenuModal')).toBeHidden();
    await expect(game.chosen('mMasuCntMenu')).toHaveValue('2');
    expect(await page.evaluate(() => localStorage.getItem('appSetting-go'))).toBe(saved);
    // A resize lays the board out again, from the live settings.
    const { height, width: viewWidth } = page.viewportSize();
    await page.setViewportSize({ width: viewWidth + 10, height });
    await page.waitForTimeout(1000); // The page reacts after 200 ms, and then the transition runs.
    await expect(game.square(0, 0)).toHaveCSS('width', '62px');
  });
}

const { test, expect } = require('./fixtures');

const SCREENS = {
  phone: { width: 390, height: 844, square: '47.5px' },
  'phone on its side': { width: 844, height: 390, square: '36.25px' },
  desktop: { width: 1280, height: 720, square: '77.5px' },
};

for (const [name, { square, ...viewport }] of Object.entries(SCREENS)) {
  test(`the board fits a ${name}`, async ({ game, page }) => {
    await page.setViewportSize(viewport);
    await game.open();
    await game.expectScore(2, 2);
    await expect(game.square(0, 0)).toHaveCSS('width', square);
    // Nothing is cut off, and eight squares share a row.
    const overflow = await page.evaluate(() => {
      const { scrollWidth, scrollHeight } = document.documentElement;
      return [scrollWidth - innerWidth, scrollHeight - innerHeight];
    });
    expect(overflow).toEqual([0, 0]);
    expect((await game.square(0, 7).boundingBox()).y).toBe((await game.square(0, 0).boundingBox()).y);
  });
}

test('the hints fit the squares of the largest board on a phone', async ({ game, page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await game.open({ MasuCntMenu: 5, MasuCnt: 16 });
  await game.expectScore(2, 2);
  await expect(game.square(0, 0)).toHaveCSS('width', '23.75px');
  const size = await page.locator('.cell_back_blue .content, .cell_back_red .content').first().evaluate((e) => parseFloat(getComputedStyle(e).fontSize));
  expect(size).toBeLessThan(23.75);
});

test('messages fit on a small phone and leave the squares below usable', async ({ game, page }) => {
  await page.setViewportSize({ width: 320, height: 568 });
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  await page.evaluate(() => viewMsgDlg('', 'プレイヤー1はパスです。', 5000));
  const box = await page.locator('.game_msg').boundingBox();
  expect(box.x).toBeGreaterThanOrEqual(0);
  expect(box.x + box.width).toBeLessThanOrEqual(320);
  // A real click on a square that the message covers reaches the board.
  game.commands.length = 0;
  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  await expect.poll(() => game.commands).toEqual(['reversiPlay']);
});

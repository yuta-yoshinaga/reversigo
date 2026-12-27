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

const { test, expect } = require('./fixtures');

const SCREENS = {
  phone: { width: 390, height: 844, square: '47.5px' },
  'phone on its side': { width: 844, height: 390, square: '36.25px' },
  'small phone on its side': { width: 568, height: 320, square: '27.5px' },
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

const inside = (box, { width, height }) => box.x >= 0 && box.y >= 0 && box.x + box.width <= width && box.y + box.height <= height;
const overlap = (a, b) => a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;

for (const [name, viewport] of Object.entries({
  'small phone': { width: 320, height: 568 },
  phone: { width: 390, height: 664 }, // The bars of the browser take the rest.
  'phone on its side': { width: 844, height: 390 },
  desktop: { width: 1280, height: 720 },
})) {
  test(`the result covers neither the board nor the buttons on a ${name}`, async ({ game, page }) => {
    await page.setViewportSize(viewport);
    await game.open();
    await game.expectScore(2, 2);
    await page.evaluate(() => {
      viewMsgDlg('', 'CPUはパスです。', 3000);
      viewMsgDlg('', 'あなたはパスです。', 3000);
      showResult('ゲーム終了', 'プレイヤー1 = 22 プレイヤー2 = 14\nあなたの勝ちです。', { Param2: '1', Param3: '2' });
    });
    const result = await page.locator('.game_msg.result').boundingBox();
    expect(inside(result, viewport)).toBe(true);
    const parts = page.locator('.square-wrapper, .game_buttons .btn, .cur_sts_msg');
    const boxes = await parts.evaluateAll((all) => all.map((e) => e.getBoundingClientRect().toJSON()));
    expect(boxes).toHaveLength(69);
    expect(boxes.filter((box) => overlap(result, box))).toEqual([]);
  });
}

test('the buttons are large enough for a finger and apart', async ({ game, page }) => {
  await page.setViewportSize({ width: 320, height: 568 });
  await game.open();
  await game.expectScore(2, 2);
  const boxes = await page.locator('.game_buttons .btn').evaluateAll((all) => all.map((e) => e.getBoundingClientRect().toJSON()));
  expect(boxes).toHaveLength(4);
  boxes.forEach((box, i) => {
    expect(inside(box, { width: 320, height: 568 })).toBe(true);
    expect(Math.min(box.width, box.height)).toBeGreaterThanOrEqual(44);
    if (i) expect(box.x - boxes[i - 1].right).toBeGreaterThanOrEqual(8);
  });
});

test('a message over the board fits and leaves the squares below usable', async ({ game, page }) => {
  // No space for a message below or beside the board.
  const viewport = { width: 360, height: 480 };
  await page.setViewportSize(viewport);
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  await page.evaluate(() => viewMsgDlg('', 'プレイヤー1はパスです。', 5000));
  const box = await page.locator('.game_msg').boundingBox();
  expect(inside(box, viewport)).toBe(true);
  // A real click on a square that the message covers reaches the board.
  game.commands.length = 0;
  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  await expect.poll(() => game.commands).toEqual(['reversiPlay']);
});

test('the settings keep their rows on a desktop, although some need two lines', async ({ game, page }) => {
  await page.setViewportSize({ width: 1280, height: 720 });
  await game.open();
  await game.openSettings();
  const tops = await page.locator('#appMenuModal .appMenuGrp').evaluateAll((all) => all.slice(0, 6).map((e) => Math.round(e.getBoundingClientRect().top)));
  expect(tops.slice(0, 3)).toEqual(Array(3).fill(tops[0]));
  expect(tops.slice(3)).toEqual(Array(3).fill(tops[3]));
  expect(tops[3]).toBeGreaterThan(tops[0]);
});

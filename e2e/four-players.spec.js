const { test, expect, COMMANDS } = require('./fixtures');

// This project's server knows two players, so these tests answer the commands themselves,
// in the older form that reversi4colorjava speaks.
const COLORS = ['rgb(0, 0, 0)', 'rgb(255, 255, 255)', 'rgb(0, 0, 255)', 'rgb(255, 0, 0)'];
const SCORE = 'プレイヤー1 = 4 プレイヤー2 = 4 プレイヤー3 = 4 プレイヤー4 = 4';
const START = [
  [1, 1, 1], [1, 2, 2], [1, 5, 4], [1, 6, 3], [2, 1, 2], [2, 2, 1], [2, 5, 3], [2, 6, 4],
  [5, 1, 1], [5, 2, 3], [5, 5, 2], [5, 6, 4], [6, 1, 3], [6, 2, 1], [6, 5, 4], [6, 6, 2],
];
const event = (func, ...params) => ({ func, ...Object.fromEntries(params.map((value, i) => [`param${i + 1}`, String(value)])) });
const draw = (stones) => stones.map(([y, x, sts]) => event('DrawSingle', y, x, sts, 0, 0));
const startEvents = (turn = 'プレイヤー1の番です ') => [...draw(START), event('Moves', '', ''), event('CurColMsg', turn), event('CurStsMsg', SCORE)];

// open starts the page for four players, without stored settings if settings is null. answer(command) returns the events of a reply.
async function open(game, page, answer, settings = {}) {
  const sent = [];
  await page.route((url) => url.pathname === '/', async (route) => {
    const response = await route.fetch();
    const options = { players: 4, dialect: 'legacy', features: ['resume', 'redraw', 'undo', 'changeSettings', 'Moves', 'GameResult', 'Type3'] };
    const body = (await response.text()).replace("Reversi.start('#reversi')", `Reversi.start('#reversi', ${JSON.stringify(options)})`);
    await route.fulfill({ response, body });
  });
  await page.route(COMMANDS, (route) => {
    const form = new URLSearchParams(route.request().postData());
    sent.push({ func: form.get('func'), para: JSON.parse(form.get('para')) });
    return route.fulfill({ json: { auth: '[SUCCESS]', callbacks: { funcs: answer(form.get('func')) } } });
  });
  if (settings) await game.open({ speed: 'fast', ...settings });
  else await page.goto(game.server.url); // game.open would store settings first
  await game.idle();
  return sent;
}

test('offers four players and sends their settings', async ({ game, page }) => {
  const sent = await open(game, page, () => startEvents());
  expect(sent[0].para).toMatchObject({
    mPlayer: 1, mMasuCnt: 8, mPlayerColor1: '#000000', mPlayerColor2: '#ffffff', mPlayerColor3: '#0000ff', mPlayerColor4: '#ff0000',
  });
  await game.openSettings();
  await expect(page.locator('#mMode label')).toHaveText(['一人', '四人']);
  await expect(page.locator('#mPlayer > div').first()).toHaveText('あなたの石');
  await expect(page.locator('#mPlayer [role="radiogroup"]')).toHaveAttribute('aria-label', 'あなたの石');
  await expect(page.locator('#mPlayer label')).toHaveText(['プレイヤー1', 'プレイヤー2', 'プレイヤー3', 'プレイヤー4']);
  await game.choose('mPlayer', 4);
  await page.locator('#mPlayerColor3 input').fill('#00ffff');
  await game.apply();
  await game.idle();
  expect(sent[1]).toMatchObject({ func: 'setSetting', para: { mPlayer: 4, mPlayerColor3: '#00ffff', mPlayerColor4: '#ff0000' } });

  // The settings survive a reload, and the dialog shows them.
  await page.reload();
  await game.idle();
  expect(sent[2].para).toMatchObject({ mPlayer: 4, mPlayerColor3: '#00ffff' });
  await game.openSettings();
  await expect(game.chosen('mPlayer')).toHaveValue('4');
  await expect(page.locator('#mPlayerColor3 input')).toHaveValue('#00ffff');
  await expect(page.locator('#mPlayerColor4 input')).toHaveValue('#ff0000');
});

test('two players keep the old dialog and settings', async ({ game, page }) => {
  let para;
  await page.route(COMMANDS, (route) => {
    para = JSON.parse(new URLSearchParams(route.request().postData()).get('para'));
    return route.continue();
  });
  await game.open({ Player: 3 }); // not offered, so it becomes the default
  await game.expectScore(2, 2);
  expect(para.Player).toBe(1);
  expect(Object.keys(para).filter((key) => key.startsWith('PlayerColor'))).toEqual(['PlayerColor1', 'PlayerColor2']);
  await game.openSettings();
  await expect(page.locator('#mMode label')).toHaveText(['一人', '二人']);
  await expect(page.locator('#mPlayer label')).toHaveText(['先手', '後手']);
  await expect(page.locator('[id^="mPlayerColor"]')).toHaveCount(2);
});

test('draws the stones of four players', async ({ game, page }) => {
  await open(game, page, () => startEvents('プレイヤー3の番です '), { Mode: 1 });
  const stone = (y, x) => game.square(y, x).locator('.content');
  for (const [i, [y, x]] of [[1, 1], [1, 2], [1, 6], [1, 5]].entries()) {
    await expect(stone(y, x)).toHaveCSS('background-color', COLORS[i]);
    await expect(game.square(y, x)).toHaveAttribute('aria-label', new RegExp(`プレイヤー${i + 1}の石$`));
  }
  const colors = (line) => line.locator('.stone').evaluateAll((all) => all.map((e) => getComputedStyle(e).backgroundColor));
  expect(await colors(game.status())).toEqual(COLORS);
  expect(await colors(game.turn())).toEqual([COLORS[2]]);
  await expect(game.status()).toHaveText(SCORE);
});

test('a stone that changes hands gets the new color, and an erased one none', async ({ game, page }) => {
  const replies = [startEvents(), [...draw([[2, 4, 1], [1, 1, 3], [1, 2, 4], [1, 5, 1], [1, 6, 0]]), event('Moves', '1e3 3f3 4a1', '1')]];
  await open(game, page, () => replies.shift(), { Mode: 1 });
  await game.play(2, 4);
  await game.idle();
  const stone = (y, x) => game.square(y, x).locator('.content');
  await expect(stone(1, 1)).toHaveCSS('background-color', COLORS[2]);
  await expect(stone(1, 2)).toHaveCSS('background-color', COLORS[3]);
  await expect(stone(1, 5)).toHaveCSS('background-color', COLORS[0]);
  await expect(stone(1, 6)).toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
  await expect(stone(1, 1)).toHaveClass('content stone_blue');
  await expect(stone(1, 6)).toHaveClass('content');
  const listed = page.locator('#recordModal .moves .stone');
  expect(await listed.evaluateAll((all) => all.map((e) => e.style.backgroundColor))).toEqual([COLORS[0], COLORS[2], COLORS[3]]);
});

test('asks before a reset only after the first move', async ({ game, page }) => {
  let replies = 0;
  await open(game, page, () => (replies++ === 2 ? draw([[2, 4, 1]]) : startEvents()), { Mode: 1 });
  await page.locator('.reset').click(); // the 16 stones of the start are no move
  await game.idle();
  await expect(page.locator('#resetModal')).toBeHidden();
  await game.play(2, 4);
  await game.idle();
  await page.locator('.reset').click();
  await expect(page.locator('#resetModal')).toBeVisible();
});

for (const [winner, text] of [[3, '1勝 0敗 0分'], [1, '0勝 1敗 0分'], [0, '0勝 0敗 1分']]) {
  test(`player 3 against the CPU: winner ${winner} counts as ${text}`, async ({ game, page }) => {
    const replies = [startEvents(), [event('GameResult', winner, 3, 1), event('ViewMsgDlg', 'ゲーム終了', `${SCORE}おわり`)]];
    await open(game, page, () => replies.shift(), { Player: 3 });
    await game.play(2, 4);
    await expect(page.locator('.game_msg.result')).toContainText(`戦績 普通: ${text}`);
  });
}

test('a first visit stores and sends the colors of all players', async ({ game, page }) => {
  const sent = await open(game, page, () => startEvents(), null);
  const colors = { PlayerColor1: '#000000', PlayerColor2: '#ffffff', PlayerColor3: '#0000ff', PlayerColor4: '#ff0000' };
  expect(await page.evaluate(() => JSON.parse(localStorage.getItem('appSetting-go')))).toMatchObject(colors);
  expect(sent[0].para).toMatchObject(Object.fromEntries(Object.entries(colors).map(([name, color]) => [`m${name}`, color])));
});

test('the defaults button brings back the colors of all players', async ({ game, page }) => {
  await open(game, page, () => startEvents(), { PlayerColor3: '#00ffff', PlayerColor4: '#ffff00' });
  await game.openSettings();
  await expect(page.locator('#mPlayerColor3 input')).toHaveValue('#00ffff');
  await page.getByRole('button', { name: 'デフォルト設定' }).click();
  await expect(page.locator('#mPlayerColor3 input')).toHaveValue('#0000ff');
  await expect(page.locator('#mPlayerColor4 input')).toHaveValue('#ff0000');
});

for (const [name, viewport] of Object.entries({
  'small phone': { width: 320, height: 568 },
  phone: { width: 375, height: 812 },
  'small phone on its side': { width: 568, height: 320 },
  'phone on its side': { width: 844, height: 390 },
  desktop: { width: 1280, height: 720 },
})) {
  test(`the scores of four players fit a ${name}`, async ({ game, page }) => {
    await page.setViewportSize(viewport);
    const score = 'プレイヤー1 = 100 プレイヤー2 = 100 プレイヤー3 = 100 プレイヤー4 = 100'; // the longest, on 20x20
    await open(game, page, () => [...startEvents(), event('CurStsMsg', score)]);
    await expect(game.status()).toHaveText(score);
    const overflow = await page.evaluate(() => {
      const { scrollWidth, scrollHeight } = document.documentElement;
      return [scrollWidth - innerWidth, scrollHeight - innerHeight];
    });
    expect(overflow).toEqual([0, 0]);
    const boxes = await page.locator('.cur_sts_msg .stone, .game_buttons .btn').evaluateAll((all) => all.map((e) => e.getBoundingClientRect().toJSON()));
    expect(boxes).toHaveLength(8);
    for (const box of boxes) {
      expect(box.right).toBeLessThanOrEqual(viewport.width);
      expect(box.bottom).toBeLessThanOrEqual(viewport.height);
    }
  });
}

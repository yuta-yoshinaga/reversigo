const { test, expect, COMMANDS, RECORD } = require('./fixtures');

const event = (name, ...params) => ({ Function: name, ...Object.fromEntries([1, 2, 3, 4, 5].map((i) => [`Param${i}`, String(params[i - 1] ?? '')])) });
// The player has a color (0 for two players) and the CPU a level (2 is the strong one).
const RESULT = (winner, player = 1, level = 2) => [event('GameResult', winner, player, level), event('ViewMsgDlg', 'ゲーム終了', '結果')];

// answer makes the server's next replies to moves consist of the given events.
async function answer(page, events) {
  await page.route(COMMANDS, (route) =>
    route.request().postData().includes('func=reversiPlay')
      ? route.fulfill({ json: { Auth: '[SUCCESS]', Callbacks: { Funcs: events } } })
      : route.fallback(),
  );
}

const messages = (page) => page.locator('.game_msg');
const record = (page) => page.locator('#mRecord li').allTextContents();

// playToTheEnd clicks the first legal square until done returns true. The page
// ignores clicks while it waits for a reply or draws one.
async function playToTheEnd(page, done) {
  await expect
    .poll(
      async () => {
        await page.evaluate(() => {
          // The next click after a lost reply would connect again.
          if (!document.querySelector('.game_msg.connection')) document.querySelector('.cell_back_blue, .cell_back_red')?.click();
        });
        return done();
      },
      { intervals: [50], timeout: 20000 },
    )
    .toBe(true);
}

test('marks the last move', async ({ game, page }) => {
  const marked = () => page.locator('.last_move').evaluateAll((all) => all.map((s) => `${s.dataset.y},${s.dataset.x}`));
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  expect(await marked()).toEqual([]);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  expect(await marked()).toEqual(['2,4']);
  await game.play(2, 5);
  await game.expectScore(3, 3);
  expect(await marked()).toEqual(['2,5']);
  await game.play(0, 0); // Not a legal move.
  await expect(messages(page)).toHaveCount(1);
  expect(await marked()).toEqual(['2,5']);
  await page.reload();
  await game.expectScore(3, 3);
  expect(await marked()).toEqual(['2,5']);
  await game.reset();
  await game.expectScore(2, 2);
  expect(await marked()).toEqual([]);
});

test('marks the answer of the CPU', async ({ game, page }) => {
  await game.open({ speed: 'fast' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(3, 3);
  await expect(page.locator('.last_move')).toHaveCount(1);
  await expect(page.locator('.last_move .stone_white')).toHaveCount(1);
});

test('messages of one reply do not replace each other', async ({ game, page }) => {
  await game.open();
  await game.expectScore(2, 2);
  await answer(page, [event('ViewMsgDlg', '', 'あなたはパスです。'), event('ViewMsgDlg', '', 'あなたはパスです。'), ...RESULT(1)]);
  await game.play(2, 4);
  await expect(messages(page)).toHaveCount(3);
  // The passes go away by themselves, and the result stays until it is closed.
  await expect(messages(page)).toHaveCount(1, { timeout: 6000 });
  await expect(messages(page)).toContainText('ゲーム終了');
  await messages(page).getByRole('button', { name: '閉じる' }).click();
  await expect(messages(page)).toHaveCount(0);
});

test('the result offers another game', async ({ game, page }) => {
  await game.open({ Type: 0 });
  await game.expectScore(2, 2);
  await answer(page, RESULT(1));
  await game.play(2, 4);
  await game.idle();
  await page.unroute(COMMANDS);
  game.commands.length = 0;
  const again = page.locator('.game_msg.result').getByRole('button', { name: 'もう一度' });
  await again.focus();
  await page.keyboard.press('Enter');
  await game.expectScore(2, 2);
  await expect(messages(page)).toHaveCount(0);
  await expect(page.locator('#resetModal')).toBeHidden();
  expect(game.commands).toEqual(['setSetting']);
  // The keyboard goes on at the last square, because the button is gone.
  await expect(game.square(2, 4)).toBeFocused();
});

test('a new game after the result starts without a question', async ({ game, page }) => {
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  await answer(page, RESULT(1));
  await game.play(2, 4);
  await expect(messages(page)).toHaveCount(1);
  await page.locator('.reset').click();
  await expect(messages(page)).toHaveCount(0);
  await expect(page.locator('#resetModal')).toBeHidden();
  await game.expectScore(2, 2);
});

test('the connection error goes away when the page is connected again', async ({ game, page }) => {
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  await page.route(COMMANDS, (route) => route.abort());
  await game.play(2, 4);
  await expect(messages(page)).toHaveCount(1);
  await expect(messages(page)).toContainText('通信エラー');
  await game.play(2, 4);
  await expect.poll(() => game.messages.length).toBe(2);
  await expect(messages(page)).toHaveCount(1);
  await page.unroute(COMMANDS);
  await game.play(2, 4);
  await expect(messages(page)).toHaveCount(0);
});

test.describe('record', () => {
  const EMPTY = ['弱い: 0勝 0敗 0分', '普通: 0勝 0敗 0分', 'やや強い: 0勝 0敗 0分', '強い: 0勝 0敗 0分'];

  test('counts wins, losses and draws of the chosen level', async ({ game, page }) => {
    await game.open({ Type: 1, Player: 2 });
    await expect(game.square(0, 0)).toBeVisible();
    expect(await record(page)).toEqual(EMPTY);
    // The player has white, which is color 2.
    for (const [winner, text] of [[2, '普通: 1勝 0敗 0分'], [1, '普通: 1勝 1敗 0分'], [0, '普通: 1勝 1敗 1分']]) {
      await answer(page, RESULT(winner, 2, 1));
      await game.play(0, 0);
      await expect(messages(page)).toContainText(text);
      expect(await record(page)).toEqual([EMPTY[0], text, EMPTY[2], EMPTY[3]]);
      // The same game does not count twice.
      const shown = game.messages.length;
      await game.play(0, 0);
      await expect.poll(() => game.messages.length).toBe(shown + 1);
      await expect(messages(page)).toHaveCount(1);
      expect(await record(page)).toEqual([EMPTY[0], text, EMPTY[2], EMPTY[3]]);
      await page.unroute(COMMANDS);
      await page.locator('.reset').click();
      await expect(messages(page)).toHaveCount(0);
      await game.expectScore(4, 1);
    }
    await page.reload();
    expect(await record(page)).toEqual([EMPTY[0], '普通: 1勝 1敗 1分', EMPTY[2], EMPTY[3]]);
  });

  test('keeps an older record of three levels and counts the level between normal and strong', async ({ game, page }) => {
    await page.addInitScript((key) => localStorage.setItem(key, '[{"win":1,"lose":0,"draw":0},{"win":2,"lose":0,"draw":0},{"win":3,"lose":0,"draw":0}]'), RECORD);
    await game.open({ MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0, speed: 'fast' });
    await game.expectScore(2, 2);
    await game.openSettings();
    await expect(page.locator('#mType label')).toHaveText(['弱い', '普通', 'やや強い', '強い']);
    await game.choose('mType', '3');
    await game.apply();
    await game.expectScore(2, 2);
    const result = await game.finish();
    await expect(result).toContainText(/やや強い: (1勝 0敗 0分|0勝 1敗 0分|0勝 0敗 1分)/);
    const shown = await record(page);
    expect([shown[0], shown[1], shown[3]]).toEqual(['弱い: 1勝 0敗 0分', '普通: 2勝 0敗 0分', '強い: 3勝 0敗 0分']);
  });

  test('does not count two-player games', async ({ game, page }) => {
    await game.open({ Mode: 1, speed: 'fast' });
    await game.expectScore(2, 2);
    await answer(page, RESULT(1, 0));
    await game.play(2, 4);
    await expect(messages(page)).toContainText('ゲーム終了');
    await expect(messages(page)).not.toContainText('戦績');
    expect(await record(page)).toEqual(EMPTY);
  });

  for (const saved of ['', '{', 'null', '7', '[{"win":"9","lose":-1,"draw":1.5},null]']) {
    test(`an unreadable record ${JSON.stringify(saved)} counts from zero`, async ({ game, page }) => {
      await page.addInitScript(({ key, value }) => {
        if (!sessionStorage.getItem('seeded')) localStorage.setItem(key, value);
        sessionStorage.setItem('seeded', '1');
      }, { key: RECORD, value: saved });
      await game.open({ Type: 0 });
      await game.expectScore(2, 2);
      expect(await record(page)).toEqual(EMPTY);
      await answer(page, RESULT(1, 1, 0));
      await game.play(2, 4);
      await expect(messages(page)).toContainText('弱い: 1勝 0敗 0分');
    });
  }

  test('uses the level and the color of the game, not those on the page', async ({ game, page }) => {
    // Another tab can start a game with other settings in the same session.
    await game.open({ Type: 0, Player: 1 });
    await game.expectScore(2, 2);
    await answer(page, RESULT(2, 2, 1));
    await game.play(2, 4);
    await expect(messages(page)).toContainText('普通: 1勝 0敗 0分');
    expect(await record(page)).toEqual([EMPTY[0], '普通: 1勝 0敗 0分', EMPTY[2], EMPTY[3]]);
  });

  test('counts a game that is reset during the end animation', async ({ game, page }) => {
    await game.open();
    await game.expectScore(2, 2);
    await answer(page, [event('CurStsMsg', '終了アニメ'), event('Wait', 60000), ...RESULT(2)]);
    await game.play(2, 4);
    await expect(game.status()).toHaveText('終了アニメ');
    await page.locator('.reset').click();
    await game.expectScore(2, 2);
    expect(await record(page)).toEqual([EMPTY[0], EMPTY[1], EMPTY[2], '強い: 0勝 1敗 0分']);
  });

  test('counts a game that is reset before its last reply arrives', async ({ game, page }) => {
    await game.open();
    await game.expectScore(2, 2);
    let release;
    const released = new Promise((resolve) => (release = resolve));
    await page.route(COMMANDS, async (route) => {
      if (!route.request().postData().includes('func=reversiPlay')) return route.fallback();
      await released;
      return route.fulfill({ json: { Auth: '[SUCCESS]', Callbacks: { Funcs: RESULT(2) } } });
    });
    await game.play(2, 4);
    await expect.poll(() => game.commands.at(-1)).toBe('reversiPlay');
    await page.locator('.reset').click();
    release();
    await expect.poll(() => game.commands.at(-1)).toBe('setSetting');
    await game.expectScore(2, 2);
    expect(await record(page)).toEqual([EMPTY[0], EMPTY[1], EMPTY[2], '強い: 0勝 1敗 0分']);
    await expect(messages(page)).toHaveCount(0);
  });

  for (const [name, level, full] of [['the storage is full', 2, true], ['the level is unknown', 7, false]]) {
    test(`shows the result when ${name}`, async ({ game, page }) => {
      await game.open();
      await game.expectScore(2, 2);
      if (full) {
        await page.evaluate(() => {
          Storage.prototype.setItem = () => {
            throw new DOMException('full', 'QuotaExceededError');
          };
        });
      }
      await answer(page, [event('CurStsMsg', '最後の盤'), ...RESULT(1, 1, level)]);
      await game.play(2, 4);
      await expect(game.status()).toHaveText('最後の盤');
      await expect(messages(page)).toContainText('ゲーム終了');
    });
  }

  test('a finished game counts, also when its last reply is lost', async ({ game, page }) => {
    await game.open({ Type: 0, MasuCntMenu: 0, MasuCnt: 6, EndAnim: 0, speed: 'fast' });
    await game.expectScore(2, 2);
    let lost = 0;
    await page.route(COMMANDS, async (route) => {
      const response = await route.fetch();
      if (lost === 0 && (await response.text()).includes('GameResult')) {
        lost++;
        await route.abort();
      } else {
        await route.fulfill({ response });
      }
    });
    await playToTheEnd(page, () => lost > 0 && game.messages.some((m) => m.startsWith('通信エラー')));
    expect(await record(page)).toEqual(EMPTY);
    await game.play(0, 0);
    await expect(messages(page).filter({ hasText: 'ゲーム終了' })).toHaveCount(1);
    expect(game.commands.at(-1)).toBe('redraw');
    expect((await record(page))[0]).toMatch(/^弱い: (1勝 0敗 0分|0勝 1敗 0分|0勝 0敗 1分)$/);
  });
});

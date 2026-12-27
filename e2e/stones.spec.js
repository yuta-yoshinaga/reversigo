const { test, expect } = require('./fixtures');

const BLACK = 'rgb(0, 0, 0)';
const WHITE = 'rgb(255, 255, 255)';
const colors = (line) => line.locator('.stone').evaluateAll((all) => all.map((e) => getComputedStyle(e).backgroundColor));

test('the lines below the board show the stone of each player', async ({ game }) => {
  await game.open({ Player: 2 });
  await game.expectScore(4, 1);
  await expect(game.turn()).toHaveText('あなたはプレイヤー2です ');
  expect(await colors(game.turn())).toEqual([WHITE]);
  expect(await colors(game.status())).toEqual([BLACK, WHITE]);
});

test('the stones below the board follow the turn and the chosen colors', async ({ game, page }) => {
  await game.open({ Mode: 1, speed: 'fast' });
  await game.expectScore(2, 2);
  expect(await colors(game.turn())).toEqual([BLACK]);
  await game.play(2, 4);
  await game.expectScore(4, 1);
  expect(await colors(game.turn())).toEqual([WHITE]);
  await game.openSettings();
  await page.locator('#mPlayerColor2 input').fill('#ff0000');
  await game.apply(); // Only a color changes, so the game goes on.
  await game.expectScore(4, 1);
  expect(await colors(game.turn())).toEqual(['rgb(255, 0, 0)']);
  expect(await colors(game.status())).toEqual([BLACK, 'rgb(255, 0, 0)']);
});

const { test, expect } = require('./fixtures');

// Another site can load the page from another path, with its own names.
test('runs inside a host page with other options', async ({ game, page, server }) => {
  const index = await (await fetch(server.url)).text();
  const host = index
    .replaceAll('"./', '"/')
    .replace('<div id="reversi"></div>', '<main><h1>Host</h1><div class="here"></div></main>')
    .replace("Reversi.start('#reversi');", "Reversi.start('.here', { url: '/FrontController', assets: '/', storage: 'host' });");
  await page.route('**/some/where/', (route) => route.fulfill({ contentType: 'text/html', body: host }));
  const themes = [];
  page.on('response', (response) => {
    if (response.url().includes('/css/theme/')) themes.push([new URL(response.url()).pathname, response.status()]);
  });
  await page.goto(`${server.url}some/where/`);
  await game.expectScore(2, 2);
  await expect(page.locator('h1')).toHaveText('Host');
  await expect(page.locator('main .here .reversi_field .square-wrapper')).toHaveCount(64);
  expect(themes[0]).toEqual(['/css/theme/Cerulean/bootstrap.min.css', 200]);
  expect(await page.evaluate(() => Object.keys(localStorage))).toEqual(['appSetting-host']);
});

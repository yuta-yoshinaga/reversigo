const { test, expect } = require('./fixtures');

const CROSSES = [
  ['.game_msg .btn-close', '.game_msg'],
  ['#appMenuModal .btn-close', '#appMenuModal .modal-header'],
];

// Safari's Adaptive Dark Mode inverts pages that do not declare support for
// dark mode, which turned the white stones black. No browser here has it, so
// this checks the declaration, and that the declaration itself changes nothing.
test('dark mode shows the colors of light mode', async ({ game, page }) => {
  await page.route((url) => url.hostname !== '127.0.0.1', (route) => route.abort()); // Web fonts of the themes.
  await page.emulateMedia({ colorScheme: 'dark' });
  await game.open();
  await game.expectScore(2, 2);
  await expect(page.locator('head meta[name="color-scheme"]')).toHaveAttribute('content', 'light dark');
  await page.addStyleTag({ content: '*, *::before, *::after { transition: none !important; }' });
  // The radio buttons themselves are invisible. Their labels show the choice.
  const colors = () =>
    page.evaluate(() =>
      [document.body, ...document.body.querySelectorAll('*:not(.btn-check)')].map((element) => {
        const { color, backgroundColor, borderTopColor } = getComputedStyle(element);
        return `${element.tagName}#${element.id}.${element.className}: ${color}, ${backgroundColor}, ${borderTopColor}`;
      }),
    );
  const themes = await page.locator('#mTheme input').evaluateAll((all) => all.map((input) => input.value));
  expect(themes.length).toBeGreaterThan(10);
  await page.evaluate(() => viewMsgDlg('', 'メッセージ', 0));
  for (const theme of themes) {
    await page.evaluate((name) => set_theme(name), theme);
    await page.waitForFunction((name) => [...document.styleSheets].some((sheet) => sheet.href?.includes(`/theme/${name}/`)), theme);
    // Without a background of its own, the page would get the dark one of the browser.
    await expect(page.locator('body')).not.toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
    // The crosses have the color of the text beside them. Those of some themes do not.
    for (const [button, text] of CROSSES) {
      const color = await page.locator(text).evaluate((e) => getComputedStyle(e).color);
      await expect(page.locator(button)).toHaveCSS('color', color);
      await expect(page.locator(button)).toHaveCSS('background-image', 'none');
      await expect(page.locator(button)).toHaveCSS('filter', 'none');
    }
    await page.emulateMedia({ colorScheme: 'light' });
    const light = await colors();
    await page.emulateMedia({ colorScheme: 'dark' });
    expect(await colors(), theme).toEqual(light);
  }
});

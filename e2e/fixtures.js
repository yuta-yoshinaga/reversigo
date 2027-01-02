const { test: base, expect } = require('@playwright/test');
const { spawn } = require('node:child_process');
const { once } = require('node:events');
const fs = require('node:fs');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');

const COMMANDS = '**/FrontController';
// Other versions can point this server at the folder that contains their own public/.
const PAGE_ROOT = process.env.PAGE_ROOT || path.join(__dirname, '..');
const STORAGE = process.env.PAGE_STORAGE || 'go';
const SETTING = `appSetting-${STORAGE}`;
const RECORD = `record-${STORAGE}`;

function startWith(html, element, options) {
  const call = /Reversi\.start\('#reversi'(?:\s*,\s*\{(?:[^{}]|\{[^{}]*\})*\})?\)/g;
  const matches = html.match(call) || [];
  if (matches.length !== 1) throw new Error(`Expected exactly one Reversi.start('#reversi') call, found ${matches.length}`);
  return html.replace(call, `Reversi.start(${JSON.stringify(element)}, ${JSON.stringify(options)})`);
}

// The settings that the dialog stores for each game speed.
const SPEEDS = {
  fast: { GameSpd: 0, PlayCpuInterVal: 0, PlayDrawInterVal: 0 },
  normal: { GameSpd: 1, PlayCpuInterVal: 500, PlayDrawInterVal: 50 },
  slow: { GameSpd: 2, PlayCpuInterVal: 1000, PlayDrawInterVal: 100 },
};


async function freePort() {
  const probe = net.createServer().listen(0, '127.0.0.1');
  await once(probe, 'listening');
  const { port } = probe.address();
  probe.close();
  await once(probe, 'close');
  return port;
}

class Server {
  async start() {
    this.port ??= await freePort();
    this.dir = fs.mkdtempSync(path.join(os.tmpdir(), 'reversigo-e2e-'));
    this.process = spawn(path.join(__dirname, '.bin', 'server'), [], {
      cwd: PAGE_ROOT,
      env: { ...process.env, PORT: String(this.port), TMPDIR: this.dir },
      stdio: 'ignore',
    });
    await expect.poll(() => fetch(this.url).then((r) => r.status, () => 0)).toBe(200);
    const html = await fetch(this.url).then((r) => r.text());
    const pageStorage = html.match(/\bstorage\s*:\s*['"]([^'"]+)['"]/);
    const actualStorage = pageStorage ? pageStorage[1] : 'go';
    // Catch a mismatched page before tests silently pass against another version's storage.
    if (actualStorage !== STORAGE) throw new Error(`PAGE_STORAGE is '${STORAGE}', but the page uses '${actualStorage}'`);
  }

  async stop() {
    if (this.process.exitCode === null && this.process.signalCode === null) {
      const exited = once(this.process, 'exit');
      this.process.kill();
      await exited;
    }
    fs.rmSync(this.dir, { recursive: true, force: true });
  }

  // A restart loses every stored game, as on Render.
  async restart() {
    await this.stop();
    await this.start();
  }

  get url() {
    return `http://127.0.0.1:${this.port}/`;
  }
}

class Game {
  constructor(page, server) {
    this.page = page;
    this.server = server;
    this.messages = []; // Everything the page told the player, also what is gone again.
    this.dialogs = [];
    this.commands = [];
    this.errors = [];
    page.on('dialog', (dialog) => {
      this.dialogs.push(dialog.message());
      return dialog.dismiss();
    });
    page.on('pageerror', (error) => this.errors.push(error.message));
    page.on('request', (request) => {
      if (request.url().endsWith('/FrontController')) {
        this.commands.push(new URLSearchParams(request.postData()).get('func'));
      }
    });
  }

  // open loads the page. The settings replace the defaults the first time only.
  // speed is 'fast', 'normal' or 'slow': the CPU waits for 0, 0.5 or 1 second.
  async open({ speed = 'normal', ...settings } = {}) {
    Object.assign(settings, SPEEDS[speed]);
    await this.page.exposeFunction('recordMessage', (text) => this.messages.push(text));
    await this.page.addInitScript(() => {
      document.addEventListener('DOMContentLoaded', () => {
        new MutationObserver((changes) => {
          for (const { addedNodes } of changes) {
            for (const node of addedNodes) {
              recordMessage([...node.querySelectorAll('strong, div')].map((e) => e.textContent).join('\n'));
            }
          }
        }).observe(document.querySelector('.game_msgs'), { childList: true });
      });
    });
    await this.page.addInitScript(({ values, setting }) => {
      if (localStorage.getItem(setting)) return;
      document.addEventListener('DOMContentLoaded', () => {
        localStorage.setItem(setting, JSON.stringify({ ...new ReversiSetting(), ...values }));
      });
    }, { values: settings, setting: SETTING });
    await this.page.goto(this.server.url);
  }

  square(y, x) {
    return this.page.locator(`.square-wrapper[data-y="${y}"][data-x="${x}"]`);
  }

  // idle waits until the page has drawn the last reply. Before that, it ignores the board and the undo button.
  async idle() {
    await expect(this.page.locator('.reversi_field')).toHaveAttribute('data-busy', 'false', { timeout: 15_000 });
  }

  async play(y, x) {
    await this.idle();
    await this.square(y, x).click();
  }

  // playAnywhere plays one of the moves that the hints show.
  async playAnywhere() {
    await this.idle();
    await this.page.locator('.cell_back_blue, .cell_back_red').first().click();
  }

  // finish plays a game to its end and returns the message with the result.
  async finish() {
    const result = this.page.locator('.game_msg.result');
    for (let move = 0; move < 32 && !(await result.count()); move++) {
      await this.playAnywhere();
      await this.idle();
    }
    await expect(result).toContainText('ゲーム終了');
    return result;
  }

  async undo() {
    await this.idle();
    await this.page.locator('.undo').click();
  }

  // stones returns the drawn stones as "y,x" with their color.
  stones() {
    return this.page.locator('.square-wrapper').evaluateAll((squares) =>
      squares
        .map((s) => [s, s.querySelector('.stone_black') ? 'B' : s.querySelector('.stone_white') ? 'W' : '.'])
        .filter(([, color]) => color !== '.')
        .map(([s, color]) => `${s.dataset.y},${s.dataset.x}${color}`)
        .join(' '),
    );
  }

  status() {
    return this.page.locator('.cur_sts_msg');
  }

  turn() {
    return this.page.locator('.cur_col_msg');
  }

  // expectScore looks at the finished drawing, so a new game with the same score is not mistaken for the old one.
  async expectScore(black, white) {
    await this.idle();
    await expect(this.status()).toHaveText(`プレイヤー1 = ${black} プレイヤー2 = ${white}`);
  }

  // reset gives up the game that is being played.
  async reset() {
    await this.page.locator('.reset').click();
    await this.page.getByRole('button', { name: '新しく始める' }).click();
    await expect(this.page.locator('#resetModal')).toBeHidden();
  }

  async openSettings() {
    await this.page.locator('.setting').click();
    await expect(this.page.locator('#appMenuModal')).toBeVisible();
    // Bootstrap ignores a close request until the dialog has faded in. Then it
    // moves the focus. The position is no proof: WebKit without a screen may not draw the last step.
    await expect(this.page.locator('#appMenuModal')).toBeFocused();
  }

  // choose clicks the label of a value, because the radio button itself is hidden.
  async choose(group, value) {
    const label = await this.page.locator(`#${group} input[value="${value}"]`).evaluateHandle((input) => input.labels[0]);
    await label.asElement().click();
  }

  chosen(group) {
    return this.page.locator(`#${group} input:checked`);
  }

  async apply() {
    await this.page.locator('#appMenuModal .apply').click();
    await expect(this.page.locator('#appMenuModal')).toBeHidden();
  }
}

const test = base.extend({
  server: async ({}, use) => {
    const server = new Server();
    try {
      await server.start();
      await use(server);
    } finally {
      await server.stop(); // Also after a failed start: the servers left over would use up the memory.
    }
  },
  game: async ({ page, server }, use) => {
    const game = new Game(page, server);
    await use(game);
    expect(game.errors, 'errors in the page').toEqual([]);
    expect(game.dialogs, 'dialogs that block the page').toEqual([]);
  },
});

module.exports = { test, expect, COMMANDS, PAGE_ROOT, STORAGE, SETTING, RECORD, startWith };

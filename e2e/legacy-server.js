const http = require('node:http');
const { once } = require('node:events');

// The commands and events that the PHP, Ruby and Python versions know. See
// "Other versions" in docs/page-server-contract.md.
const COMMANDS = ['setSetting', 'reset', 'reversiPlay'];
const EVENTS = ['ViewMsgDlg', 'DrawSingle', 'CurColMsg', 'CurStsMsg', 'Wait'];
const TEXTS = ['mTheme', 'mPlayerColor1', 'mPlayerColor2', 'mBackGroundColor', 'mBorderColor'];

// kept returns the headers without the length, which changes with the content.
function kept({ 'content-length': _, ...headers }) {
  return headers;
}

// LegacyServer stands in front of this project's server and speaks the older
// form of the contract. A request in any other form gets a 500.
class LegacyServer {
  // form: { url, para: 'json' or 'fields', funcs: 'list' or 'object', header: a name that must be sent,
  //   empty: the callbacks of a reply without events, reportsLost: whether a lost game gets a 409 }
  constructor(target, form) {
    this.target = new URL(target);
    this.form = form;
    this.commands = [];
    this.rejected = [];
  }

  async start() {
    this.server = http.createServer((request, response) => {
      this.handle(request, response).catch((error) => {
        this.rejected.push(error.message);
        response.writeHead(500).end(error.message);
      });
    });
    this.server.listen(0, '127.0.0.1');
    await once(this.server, 'listening');
    this.url = `http://127.0.0.1:${this.server.address().port}/`;
  }

  async stop() {
    this.server.closeAllConnections();
    this.server.close();
    await once(this.server, 'close');
  }

  async handle(request, response) {
    let body = '';
    for await (const chunk of request) body += chunk;
    const isCommand = request.url === this.form.url;
    if (isCommand) body = this.command(request, new URLSearchParams(body)).toString();
    else if (request.method !== 'GET') throw new Error(`${request.method} ${request.url}`);

    const headers = { ...request.headers, 'content-length': Buffer.byteLength(body) };
    const options = { host: this.target.hostname, port: this.target.port, method: request.method, headers };
    const forward = http.request({ ...options, path: isCommand ? '/FrontController' : request.url });
    forward.end(body);
    const [reply] = await once(forward, 'response');
    const chunks = [];
    for await (const chunk of reply) chunks.push(chunk);
    let content = Buffer.concat(chunks);
    if (isCommand) {
      if (reply.statusCode === 409 && this.form.reportsLost) {
        const lost = JSON.stringify({ auth: '', callbacks: this.form.empty });
        response.writeHead(409, kept(reply.headers)).end(lost);
        return;
      }
      // The other servers replace a lost game with one whose settings do not fit the
      // page. Its stones are elsewhere, so they refuse the moves.
      if (reply.statusCode === 409 && this.commands.at(-1) === 'reversiPlay') {
        const refusal = { Function: 'ViewMsgDlg', Param1: 'エラー', Param2: 'そのマスには置けません。' };
        const lost = this.reply({ Auth: '[SUCCESS]', Callbacks: { Funcs: [refusal] } });
        response.writeHead(200, kept(reply.headers)).end(JSON.stringify(lost));
        return;
      }
      if (reply.statusCode !== 200) throw new Error(`status ${reply.statusCode} for ${body}`);
      content = Buffer.from(JSON.stringify(this.reply(JSON.parse(content))));
    }
    response.writeHead(reply.statusCode, kept(reply.headers)).end(content);
  }

  command(request, form) {
    const command = form.get('func');
    this.commands.push(command);
    if (!COMMANDS.includes(command)) throw new Error(`unknown command ${command}`);
    if (this.form.header && !request.headers[this.form.header]) throw new Error(`no header ${this.form.header}`);
    if (command !== 'setSetting') return form;

    const para = this.form.para === 'json' ? JSON.parse(form.get('para')) : {};
    for (const [key, value] of form) {
      const field = key.match(/^para\[(\w+)\]$/);
      if (field) para[field[1]] = TEXTS.includes(field[1]) ? value : Number(value);
    }
    const setting = {};
    for (const name of ['mMode', 'mType', 'mPlayer', 'mAssist', 'mGameSpd', 'mEndAnim', 'mMasuCntMenu', 'mMasuCnt',
      'mPlayCpuInterVal', 'mPlayDrawInterVal', 'mEndDrawInterVal', 'mEndInterVal', ...TEXTS]) {
      if (para[name] === undefined) throw new Error(`setting ${name} is missing`);
      setting[name.slice(1)] = para[name];
    }
    return new URLSearchParams({ func: command, para: JSON.stringify(setting) });
  }

  reply({ Auth, Callbacks }) {
    const funcs = Callbacks.Funcs.filter((event) => EVENTS.includes(event.Function)).map((event) => {
      // These servers send numbers as numbers and leave out what an event does not use.
      const legacy = { func: event.Function };
      for (let i = 1; i <= 5; i++) {
        const value = event[`Param${i}`];
        if (!value && event.Function !== 'ViewMsgDlg') continue;
        if (value !== undefined) legacy[`param${i}`] = /^\d+$/.test(value) ? Number(value) : value;
      }
      return legacy;
    });
    if (!funcs.length) return { auth: Auth, callbacks: this.form.empty };
    return { auth: Auth, callbacks: { funcs: this.form.funcs === 'list' ? funcs : { ...funcs } } };
  }
}

module.exports = { LegacyServer };

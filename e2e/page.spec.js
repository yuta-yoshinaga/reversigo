const { test, expect, startWith } = require('./fixtures');

test('replaces a start call without options', () => {
  expect(startWith("Reversi.start('#reversi');", '.here', { storage: 'host' }))
    .toBe('Reversi.start(".here", {"storage":"host"});');
});

test('replaces a start call with options and discards its old options', () => {
  expect(startWith("Reversi.start('#reversi', { storage: 'rust', features: ['resume'] });", '#game', { storage: 'test' }))
    .toBe('Reversi.start("#game", {"storage":"test"});');
});

test('throws when there is no matching start call', () => {
  expect(() => startWith("Reversi.start('.other');", '#reversi', {})).toThrow(/found 0/);
});

test('throws when there is more than one matching start call', () => {
  expect(() => startWith("Reversi.start('#reversi'); Reversi.start('#reversi', { storage: 'rust' });", '#game', {}))
    .toThrow(/found 2/);
});

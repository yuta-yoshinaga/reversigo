const { execFileSync } = require('node:child_process');
const path = require('node:path');

// Build the server once, so that every test can start its own copy quickly.
module.exports = () => {
  execFileSync('go', ['build', '-o', path.join(__dirname, '.bin', 'server'), './cmd/server'], {
    cwd: path.join(__dirname, '..'),
    stdio: 'inherit',
  });
};

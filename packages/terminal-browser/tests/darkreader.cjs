// Verify the pinned extension with real pixels from terminal-browser's Electron.
const assert = require('node:assert/strict');
const http = require('node:http');
const { app, BrowserWindow, session } = require('electron');

const [extension, profile] = process.argv.slice(2);
assert.ok(extension && profile, 'usage: electron darkreader.cjs EXTENSION ISOLATED_PROFILE');
app.setPath('userData', profile);
app.commandLine.appendSwitch('disable-gpu');
const server = http.createServer((_request, response) => {
  response.writeHead(200, { 'Content-Type': 'text/html' });
  response.end('<!doctype html><style>html,body{margin:0;width:100%;height:100%;background:white;color:black}</style><p>Light fixture</p>');
});
let window;
const deadline = setTimeout(() => {
  console.error('Dark Reader rendering test timed out');
  app.exit(1);
}, 20000);

async function pixel() {
  const image = await window.webContents.capturePage({ x: 200, y: 100, width: 16, height: 16 });
  assert.ok(!image.isEmpty(), 'the renderer must produce an image');
  return [...image.toBitmap().subarray(0, 3)];
}

app.whenReady().then(async () => {
  try {
    await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
    window = new BrowserWindow({
      show: false,
      width: 320,
      height: 240,
      webPreferences: {
        offscreen: true,
        nodeIntegration: false,
        contextIsolation: true,
        backgroundThrottling: false,
      },
    });
    window.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
    const url = `http://127.0.0.1:${server.address().port}/fixture`;
    await window.loadURL(url);
    assert.ok((await pixel()).every(channel => channel > 240), 'unmodified fixture must render white');
    await session.defaultSession.extensions.loadExtension(extension);
    await window.loadURL(url);
    let dark = false;
    for (let attempt = 0; attempt < 100; attempt++) {
      dark = await window.webContents.executeJavaScript(`
        document.documentElement.getAttribute('data-darkreader-mode') === 'dynamic' &&
        !!document.querySelector('style.darkreader--sync') &&
        getComputedStyle(document.body).backgroundColor !== 'rgb(255, 255, 255)'
      `);
      if (dark) break;
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    assert.equal(dark, true, 'Dark Reader must apply its dynamic theme, not just a fallback style');
    const actual = await pixel();
    assert.ok(actual.every(channel => channel < 100), `fixture pixels must be dark, got ${actual}`);
    console.log(`PASS: white page becomes dark (${actual.join(',')}) with Dark Reader`);
    clearTimeout(deadline);
    window.destroy();
    server.close();
    app.exit(0);
  } catch (error) {
    console.error(error);
    clearTimeout(deadline);
    window?.destroy();
    server.close();
    app.exit(1);
  }
}).catch(error => {
  console.error(error);
  clearTimeout(deadline);
  app.exit(1);
});

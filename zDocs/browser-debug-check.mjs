// Run with Node 22+ while Air serves chop-web on port 8083.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const origin = 'http://127.0.0.1:8083';
const profile = await mkdtemp(join(tmpdir(), 'chopstick-chrome-'));
const chromeBinary = process.env.CHROME_BIN ??
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome';
// Chrome picks a free port and writes it to DevToolsActivePort.
const chrome = spawn(chromeBinary, [
  '--headless', '--disable-background-networking', '--no-first-run', '--no-proxy-server',
  '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank',
], { stdio: 'ignore' });
const errors = [];
let socket, send;
async function waitFor(fn, description) {
  for (let attempt = 0; attempt < 160; attempt++) {
    try {
      const value = await fn();
      if (value) return value;
    } catch (error) {
      if (!/ENOENT|fetch failed|context.*(destroyed|not find)|Cannot find context/i.test(String(error))) throw error;
    }
    await delay(50);
  }
  throw Error('Timed out waiting for ' + description + '\n' + JSON.stringify(errors));
}
async function run(expression) {
  const result = await send('Runtime.evaluate', { expression, returnByValue: true });
  assert.ok(!result.exceptionDetails, JSON.stringify(result.exceptionDetails));
  return result.result.value;
}
async function visit(path, pageClass) {
  await send('Page.navigate', { url: origin + path });
  await waitFor(() => run('document.readyState === "complete" && document.body?.classList.contains(' + JSON.stringify(pageClass) + ')'), path);
}

try {
  const port = (await waitFor(() => readFile(profile + '/DevToolsActivePort', 'utf8'), 'Chrome')).split('\n')[0];
  // Chrome lists debuggable tabs over HTTP, each with its own WebSocket.
  const [tab] = await (await fetch('http://127.0.0.1:' + port + '/json/list')).json();
  socket = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    socket.addEventListener('open', resolve, { once: true });
    socket.addEventListener('error', reject, { once: true });
  });
  // Match DevTools responses to command IDs. Events arrive on the same socket.
  let id = 0;
  const pending = new Map();
  socket.addEventListener('message', ({ data }) => {
    const response = JSON.parse(data);
    if (response.id) {
      const { resolve, reject } = pending.get(response.id);
      pending.delete(response.id);
      if (response.error) reject(Error(JSON.stringify(response.error)));
      else resolve(response.result);
    } else if (response.method === 'Runtime.exceptionThrown') {
      errors.push(response.params.exceptionDetails.exception?.description ?? response.params.exceptionDetails.text);
    }
  });
  send = (method, params = {}) => new Promise((resolve, reject) => {
    pending.set(++id, { resolve, reject });
    socket.send(JSON.stringify({ id, method, params }));
  });
  await send('Runtime.enable');
  await send('Page.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
  await visit('/?q=&form_type=&year=2026', 'dashboard-page');
  // Check that native fields share the same styling and that the search query
  // gets more room than the compact year field.
  const controls = await run(`[...document.querySelectorAll('#query, #form-type, #year')].map(field => {
    const style = getComputedStyle(field);
    return {
      width: field.offsetWidth,
      appearance: [
        style.fontFamily, style.fontSize, style.fontWeight,
        style.backgroundColor, style.borderColor, style.padding, field.offsetHeight
      ]
    };
  })`);
  assert.equal(controls.length, 3);
  assert.deepEqual(controls[0].appearance, controls[1].appearance);
  assert.deepEqual(controls[0].appearance, controls[2].appearance);
  assert.ok(controls[0].width > controls[2].width);
  assert.deepEqual(await run(`[...document.querySelectorAll('link[rel=stylesheet]')]
    .map(link => link.getAttribute('href'))`), ['/assets/css/chopstick.css']);
  assert.equal(await run('document.querySelector(".module-link[aria-current=page]").pathname'), '/');

  const ticker = await run('document.querySelector(\'#filings a[data-ticker]:not([data-ticker=""])\').dataset.ticker');
  await run(`window.initialWorkspace = document.querySelector('#workspace');
    window.initialResults = document.querySelector('#dashboard');
    document.querySelector('#query').value = ${JSON.stringify(ticker)};
    document.querySelector('#search').requestSubmit();`);
  await waitFor(() => run(`window.initialWorkspace === document.querySelector('#workspace') &&
    window.initialResults !== document.querySelector('#dashboard') &&
    new URLSearchParams(location.search).get('q') === ${JSON.stringify(ticker)} &&
    [...document.querySelectorAll('#search-breadcrumb-items a')].some(link => link.textContent.includes(${JSON.stringify(ticker)}))`), 'Filings results and search history');
  const href = await run('document.querySelector("#filings a[data-ticker]").href');
  await run('document.querySelector("#filings a[data-ticker]").click()');
  await waitFor(() => run('document.body?.classList.contains("detail-page") && location.href === ' + JSON.stringify(href)), 'native filing detail navigation');
  const headers = await run('[".app-header", ".module-header"].map(selector => getComputedStyle(document.querySelector(selector)).top)');
  assert.deepEqual(headers, ['0px', '34px']);
  await run('document.querySelector("a.back").click()');
  await waitFor(() => run('document.body?.classList.contains("dashboard-page") && document.querySelector("#recent-links a")?.href === ' + JSON.stringify(href)), 'return to search and recent filing link');
  assert.equal(await run('new URLSearchParams(location.search).get("q")'), ticker);
  console.log('Filings shares control styles, swaps search results, and restores search and recent history after detail navigation.');

  await visit('/news', 'news-page');
  for (const query of ['chopstick-review-no-results-1', 'chopstick-review-no-results-2']) {
    await run(`window.previousFeed = document.querySelector('#feed');
      document.querySelector('.news-filters input[name=q]').value = ${JSON.stringify(query)};
      document.querySelector('.news-filters').requestSubmit();`);
    await waitFor(() => run(`window.previousFeed !== document.querySelector('#feed') &&
      document.querySelectorAll('#feed').length === 1 &&
      document.querySelector('#feed').textContent.includes('No filings match') &&
      new URLSearchParams(location.search).get('q') === ${JSON.stringify(query)}`), 'one replaced News feed for ' + query);
  }
  console.log('Two consecutive News filters each replaced one feed section and updated the URL.');

  await run('document.querySelector(\'.module-link[href="/charts"]\').click()');
  await waitFor(() => run(`location.pathname === '/charts' && customElements.get('price-chart') !== undefined`), 'Charts assets');
  assert.deepEqual(await run(`[...document.querySelectorAll('link[rel=stylesheet]')]
    .map(link => link.getAttribute('href'))`), ['/assets/css/chopstick.css', '/assets/chart/chart.css']);
  assert.equal(await run('document.querySelectorAll(\'script[src="/assets/chart/chart.js"]\').length'), 1);

  await send('Page.navigate', { url: origin + '/charts?symbol=AAPL' });
  await waitFor(() => run(`document.querySelector('.price-chart-ranges a[hx-get*="range=5D"]') !== null`), 'chart range controls');
  await run(`window.previousPlot = document.querySelector('#chart-panel price-chart');
    document.querySelector('.price-chart-ranges a[hx-get*="range=5D"]').click();`);
  await waitFor(() => run(`window.previousPlot && window.previousPlot !== document.querySelector('#chart-panel price-chart') &&
    new URLSearchParams(location.search).get('range') === '5D'`), 'HTMX chart panel swap');
  assert.equal(await run('document.querySelectorAll(\'script[src="/assets/chart/chart.js"]\').length'), 1);
  assert.deepEqual(errors, []);
  console.log('Sidebar navigation loads the chart assets once, and an HTMX range change replaces the plot.');
} finally {
  socket?.close();
  if (chrome.exitCode === null && chrome.signalCode === null) {
    const exited = once(chrome, 'exit');
    chrome.kill();
    await exited;
  }
  await rm(profile, { recursive: true, force: true, maxRetries: 5 });
}

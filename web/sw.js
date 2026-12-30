// Service worker: keeps the game on the device so it runs offline.
// build.sh fills in FILES, every file with a hash of its content, and START, those the
// game cannot start without. A file is stored under its hash, so an update only loads
// what has changed.
//
// An update is ready as soon as START is there. The pictures are stored when the game
// asks for them and once it runs (stock). The update then waits until the player presses
// "Update", see index.html. The saved game lies in localStorage, nothing here touches it.
const CACHE = 'godgame-files';
const FILES = __FILES__;
const START = __START__;

const HOME = new URL('./', self.location).href;
const keyOf = (name) => `${HOME}${name}?${FILES[name]}`;
const stored = async (name) => (await caches.open(CACHE)).match(keyOf(name));

async function hashOf(response) {
  const digest = await crypto.subtle.digest('SHA-256', await response.arrayBuffer());
  return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, '0')).join('').slice(0, 16);
}

// load gets a file and stores it if it is the one of this build. While a release is
// published the server may have another one, or an old copy: the second try goes around
// every copy.
async function load(name) {
  let response;
  for (const [url, cache] of [[HOME + name, 'no-cache'], [keyOf(name), 'no-store']]) {
    response = await fetch(url, { cache });
    if (response.ok && await hashOf(response.clone()) === FILES[name]) {
      const copy = response.clone();
      await caches.open(CACHE).then((c) => c.put(keyOf(name), copy)).catch(() => {}); // the disk may be full
      return { response, right: true };
    }
  }
  return { response, right: false };
}

async function install() {
  await Promise.all(START.map(async (name) => {
    if (!await stored(name) && !(await load(name)).right) throw new Error(`${name} is not the one of this build`);
  }));
}

async function activate() {
  const cache = await caches.open(CACHE);
  const keep = new Set(Object.keys(FILES).map(keyOf));
  for (const request of await cache.keys()) {
    if (!keep.has(request.url)) await cache.delete(request);
  }
  await self.clients.claim();
}

// stock stores what is still missing. What fails has another chance next time.
async function stock() {
  for (const name of Object.keys(FILES)) {
    if (!await stored(name)) await load(name).catch(() => {});
  }
}

async function answer(request) {
  const url = new URL(request.url);
  const name = (url.origin + url.pathname).slice(HOME.length) || 'index.html';
  if (request.method !== 'GET' || !url.href.startsWith(HOME) || !Object.hasOwn(FILES, name)) return fetch(request);
  return await stored(name) || (await load(name)).response;
}

self.addEventListener('install', (event) => event.waitUntil(install()));
self.addEventListener('activate', (event) => event.waitUntil(activate()));
self.addEventListener('fetch', (event) => event.respondWith(answer(event.request)));
self.addEventListener('message', (event) => {
  if (event.data === 'stock') event.waitUntil(stock());
  if (event.data === 'take over') event.waitUntil(self.skipWaiting());
});

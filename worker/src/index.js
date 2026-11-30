// Cloudflare Worker that makes `curl ascii.guezennec.dev/<name>` stream an
// animation the way the Go server in main.go does, while browsers keep getting
// the GitHub Pages site untouched.
//
// It runs on a route in front of Pages. Frames come from the .stream files that
// cmd/export-frames publishes next to the JSON payloads, so the terminal and the
// browser play the same data and there is nothing else to deploy when frames
// change.

const NOT_FOUND =
  'Frames not found. Run `curl {host}/list` for the list of frames, or open ' +
  'https://github.com/BlasterWhite/ascii-live to submit new frames.\n';

// How long frame files are cached at the edge. Pages redeploys are picked up
// within this window.
const CACHE_TTL = 300;

export default {
  async fetch(request, env, ctx) {
    const userAgent = request.headers.get('User-Agent') || '';
    if (!userAgent.toLowerCase().includes('curl') || request.method !== 'GET') {
      // Browsers, crawlers and the page's own fetches go straight to Pages.
      return fetch(request);
    }

    const url = new URL(request.url);
    const origin = env.ORIGIN || `https://${url.host}`;
    const name = decodeURIComponent(url.pathname.replace(/^\/+|\/+$/g, ''));

    let index;
    try {
      index = await loadIndex(origin);
    } catch (err) {
      return text(`Could not load the frame index: ${err.message}\n`, 502);
    }

    if (name === '' || name === 'list') {
      return text(usage(url.host, index), 200);
    }

    const entry = index.find((e) => e.name === name);
    if (!entry) {
      return text(NOT_FOUND.replace('{host}', url.host), 404);
    }

    let frames;
    try {
      frames = await loadFrames(origin, entry.stream);
    } catch (err) {
      return text(`Could not load ${name}: ${err.message}\n`, 502);
    }

    const { readable, writable } = new TransformStream();
    // The loop keeps writing after the response has been returned, until the
    // client hangs up and a write rejects.
    ctx.waitUntil(play(writable, frames, entry.sleep));

    return new Response(readable, {
      headers: {
        'Content-Type': 'text/plain; charset=utf-8',
        'Cache-Control': 'no-store',
        'X-Content-Type-Options': 'nosniff',
      },
    });
  },
};

async function play(writable, frames, sleep) {
  const writer = writable.getWriter();
  try {
    for (let i = 0; ; i = (i + 1) % frames.length) {
      await writer.write(frames[i]);
      await wait(sleep);
    }
  } catch {
    // The client disconnected; the write rejects and we stop.
  } finally {
    writer.abort().catch(() => {});
  }
}

function wait(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

// Isolates are reused between requests, so keep what was already fetched.
let indexCache = null;
const framesCache = new Map();

async function loadIndex(origin) {
  if (indexCache && indexCache.expires > Date.now()) return indexCache.value;
  const value = await (await get(`${origin}/frames/index.json`)).json();
  indexCache = { value, expires: Date.now() + CACHE_TTL * 1000 };
  return value;
}

async function loadFrames(origin, file) {
  const cached = framesCache.get(file);
  if (cached && cached.expires > Date.now()) return cached.value;

  const bytes = new Uint8Array(await (await get(`${origin}/frames/${file}`)).arrayBuffer());
  // Frames are separated by a NUL byte. indexOf is native and subarray does
  // not copy, so this stays cheap even for multi-megabyte animations.
  const value = [];
  let start = 0;
  for (;;) {
    const end = bytes.indexOf(0, start);
    if (end === -1) {
      value.push(bytes.subarray(start));
      break;
    }
    value.push(bytes.subarray(start, end));
    start = end + 1;
  }

  framesCache.set(file, { value, expires: Date.now() + CACHE_TTL * 1000 });
  return value;
}

async function get(url) {
  const response = await fetch(url, { cf: { cacheTtl: CACHE_TTL, cacheEverything: true } });
  if (!response.ok) throw new Error(`${url} returned ${response.status}`);
  return response;
}

function usage(host, index) {
  const names = index.map((e) => e.name).join('\n');
  return `Stream an animation in your terminal:\n\n  curl ${host}/parrot\n\nAvailable frames:\n\n${names}\n`;
}

function text(body, status) {
  return new Response(body, {
    status,
    headers: { 'Content-Type': 'text/plain; charset=utf-8', 'Cache-Control': 'no-store' },
  });
}

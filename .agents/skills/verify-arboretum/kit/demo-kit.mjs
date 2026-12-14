// kit-version: 0.1.0
// Generic driving kit for project verification skills: human-like cursor, annotations, chapters,
// subtitles, journeys, recordings that never start on a blank page, and frame extraction.
// Canonical copy: ai-tooling, plugins/verification/skills/capture-evidence/assets/kit/demo-kit.mjs,
// with its history in CHANGELOG.md next to it.
// Do not edit a project copy: fix the canonical one and copy it again. Project-specific behavior
// belongs in the project's adapter, usually control.mjs next to the kit.
//
// Adapter contract: the adapter opens the browser, guards the verification instance, adds
// installDemoCursor to the context in demo mode, and passes `app` to runJourney (see playStep).
//
// Journey: { "name": "…", "feature": "features/….md", "steps": [ … ] }. A target is a CSS string or
// { role, name } | { label } | { text } | { selector }, with optional `within` (CSS) and `exact`.
//   goto: "/path"                          navigate
//   login: { … }                           sign in through the adapter
//   click | check | uncheck: target        act on an element
//   fill | select: { target, value }       type (replaces the current value) or choose
//   upload: { target, file }               send a file, path resolved by the adapter
//   press: "Enter" | wait: 500             key, pause in ms
//   waitFor: target                        wait for an element (`state`, `timeout` on the step)
//   expectText: "…"                        fail when the visible text is missing (`within` optional)
//   screenshot: "name"                     name.png (`full` optional)
//   snapshot: "name"                       name.aria.yml (`selector` optional)
//   annotate: { target, label, box, arrow, for, keep } | "clear"
//                                          thin frame, arrow and label; stays until the next
//                                          screenshot outside demo mode, `for` ms in demo mode unless `keep`
//   chapter: { title, description, for }   chapter card, video only
//   tag: "Before" | "After" | ""           persistent banner, video only ("Avant" and "Après" work too)
// Any step accepts `note`: in demo mode it becomes a subtitle.
//
// Recording: the first page (first `goto`, or app.loginUrl when the journey starts with `login`) is
// loaded before recording starts and that `goto` is not replayed, so a `chapter` placed first shows
// on the start page from frame 0. Demo mode glides a visible cursor along a curved path, types
// character by character, scrolls smoothly and pauses after each visible step; its randomness is
// seeded by the journey name. Paces: normal (300 ms pause, 420 ms travel), slow (1200, 900) or a
// number of milliseconds. extractFrame() reads a frame back without ffmpeg.
import { writeFileSync } from 'node:fs';
import { join } from 'node:path';

export function parseArgs(argv) {
  const positional = [];
  const options = {};
  for (let i = 0; i < argv.length; i++) {
    const token = argv[i];
    if (!token.startsWith('--')) {
      positional.push(token);
      continue;
    }
    const key = token.slice(2);
    const next = argv[i + 1];
    if (next === undefined || next.startsWith('--')) {
      options[key] = true;
    } else {
      options[key] = next;
      i++;
    }
  }
  return { positional, options };
}

export function requiredOption(options, key, hint) {
  if (typeof options[key] !== 'string') {
    throw new Error(`Missing --${key}. ${hint}`);
  }
  return options[key];
}

// Headless Chromium draws no pointer, so the demo video gets a DOM cursor that follows the synthetic mouse.
// Pass it to context.addInitScript().
export function installDemoCursor() {
  const KEY = 'verify-demo-cursor';
  document.addEventListener('DOMContentLoaded', () => {
    const [x, y] = JSON.parse(sessionStorage.getItem(KEY) ?? '[40,40]');
    const cursor = document.createElement('div');
    cursor.style.cssText = 'position:fixed;z-index:2147483647;pointer-events:none;width:28px;height:28px;margin:-3px 0 0 -3px;transition:transform 80ms;filter:drop-shadow(1px 2px 2px rgba(0,0,0,.45))';
    cursor.innerHTML = '<svg width="28" height="28" viewBox="0 0 24 24"><path d="M3 2l7.5 19 2.6-7.9L21 10.5z" fill="#111" stroke="#fff" stroke-width="1.6" stroke-linejoin="round"/></svg>';
    const ripple = document.createElement('div');
    ripple.style.cssText = 'position:fixed;z-index:2147483646;pointer-events:none;width:36px;height:36px;margin:-18px 0 0 -18px;border-radius:50%;border:3px solid #e0245e;opacity:0;transition:opacity 350ms,transform 350ms';
    const place = (px, py) => {
      cursor.style.left = `${px}px`;
      cursor.style.top = `${py}px`;
      ripple.style.left = `${px}px`;
      ripple.style.top = `${py}px`;
    };
    place(x, y);
    document.body.append(ripple, cursor);
    document.addEventListener('mousemove', (event) => {
      place(event.clientX, event.clientY);
      sessionStorage.setItem(KEY, JSON.stringify([event.clientX, event.clientY]));
    }, true);
    document.addEventListener('mousedown', () => {
      ripple.style.transition = 'none';
      ripple.style.opacity = '.9';
      ripple.style.transform = 'scale(.5)';
      cursor.style.transform = 'scale(.85)';
      requestAnimationFrame(() => requestAnimationFrame(() => {
        ripple.style.transition = 'opacity 350ms,transform 350ms';
        ripple.style.opacity = '0';
        ripple.style.transform = 'scale(1.4)';
      }));
    }, true);
    document.addEventListener('mouseup', () => { cursor.style.transform = ''; }, true);
  });
}

// Steps that already take their own time or change nothing on screen get no extra pause in demo mode.
const SILENT_STEPS = new Set(['screenshot', 'snapshot', 'expectText', 'waitFor', 'annotate', 'chapter', 'tag', 'wait']);

export const PACES = { normal: { pace: 300, travel: 420 }, slow: { pace: 1200, travel: 900 } };

export function demoSettings(seed, option) {
  const preset = typeof option === 'string' ? PACES[option] ?? { pace: Number(option), travel: 420 } : PACES.normal;
  if (!Number.isFinite(preset.pace)) throw new Error('--pace expects "normal", "slow" or a number of milliseconds.');
  return { ...preset, random: seededRandom(seed), position: { x: 40, y: 40 } };
}

export function locate(page, target) {
  const scope = typeof target === 'object' && target.within ? page.locator(target.within).first() : page;
  const exact = typeof target === 'object' ? target.exact ?? false : false;
  if (typeof target === 'string') return page.locator(target).first();
  if (target.role) return scope.getByRole(target.role, { name: target.name, exact }).first();
  if (target.label) return scope.getByLabel(target.label, { exact }).first();
  if (target.text) return scope.getByText(target.text, { exact }).first();
  if (target.selector) return scope.locator(target.selector).first();
  throw new Error(`Cannot locate ${JSON.stringify(target)}: use a CSS string or {role,name}, {label}, {text} or {selector}, with optional {within: <css>}.`);
}

// Seeded from the journey name, so two recordings of the same journey move identically.
function seededRandom(seed) {
  let state = [...seed].reduce((hash, char) => (Math.imul(hash, 31) + char.charCodeAt(0)) >>> 0, 7);
  return () => {
    state = (state + 0x6d2b79f5) >>> 0;
    let t = Math.imul(state ^ (state >>> 15), state | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// Cubic Bézier with a sideways bend and a slight overshoot, eased at both ends, then a short settle back on the target.
function humanPath(from, to, random, frames) {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  const length = Math.hypot(dx, dy) || 1;
  const bend = (random() - 0.5) * Math.min(length * 0.35, 160);
  const nudge = Math.min(length * 0.04, 14) * (0.5 + random());
  const end = { x: to.x + (dx / length) * nudge, y: to.y + (dy / length) * nudge };
  const control = (ratio, weight) => ({ x: from.x + dx * ratio - (dy / length) * bend * weight, y: from.y + dy * ratio + (dx / length) * bend * weight });
  const [c1, c2] = [control(0.3, 1), control(0.7, 0.5)];
  const at = (t, key) => (1 - t) ** 3 * from[key] + 3 * (1 - t) ** 2 * t * c1[key] + 3 * (1 - t) * t ** 2 * c2[key] + t ** 3 * end[key];
  const path = Array.from({ length: frames }, (_, i) => {
    const t = (i + 1) / frames;
    const eased = t * t * (3 - 2 * t);
    return { x: at(eased, 'x'), y: at(eased, 'y') };
  });
  return [...path, { x: (end.x + to.x) / 2, y: (end.y + to.y) / 2 }, to];
}

// Demo mode: scroll smoothly if needed, then glide the visible cursor to the target so a viewer can follow what is operated.
async function glide(page, locator, demo) {
  if (!demo) return;
  let box = await locator.boundingBox().catch(() => null);
  if (!box) return;
  if (box.y < 0 || box.y + box.height > page.viewportSize().height) {
    await locator.evaluate((element) => element.scrollIntoView({ behavior: 'smooth', block: 'center' }));
    await page.waitForTimeout(demo.travel * 0.8);
    box = await locator.boundingBox().catch(() => null);
    if (!box) return;
  }
  const target = { x: box.x + box.width * (0.35 + demo.random() * 0.3), y: box.y + Math.min(box.height / 2, 24) };
  const frames = 28;
  for (const point of humanPath(demo.position, target, demo.random, frames)) {
    await page.mouse.move(point.x, point.y);
    await page.waitForTimeout(demo.travel / frames);
  }
  demo.position = target;
  await page.waitForTimeout(120 + demo.random() * 200);
}

// Runs in the page, so the annotation shows in screenshots and in the video alike.
function drawAnnotation({ rect, box, arrow, label }) {
  const ACCENT = '79,70,229';
  const INK = '#1e293b';
  const pad = 3;
  const layer = document.createElement('div');
  layer.dataset.verifyAnnotation = '';
  layer.style.cssText = 'position:fixed;inset:0;z-index:2147483645;pointer-events:none';
  if (box) {
    const frame = document.createElement('div');
    frame.style.cssText = `position:absolute;box-sizing:border-box;left:${rect.x - pad}px;top:${rect.y - pad}px;width:${rect.width + 2 * pad}px;height:${rect.height + 2 * pad}px;border:1.5px solid rgba(${ACCENT},.6);border-radius:6px;background:rgba(${ACCENT},.05);box-shadow:0 0 0 3px rgba(${ACCENT},.12)`;
    layer.append(frame);
  }
  if (label) {
    const above = rect.y > 100;
    const gap = arrow ? 22 : 8;
    const arrowX = rect.x + Math.min(rect.width / 2, 40);
    const tag = document.createElement('div');
    tag.textContent = label;
    tag.style.cssText = `position:absolute;left:${Math.min(Math.max(8, arrowX - 20), innerWidth - 380)}px;max-width:360px;padding:4px 9px;border-radius:5px;background:${INK};opacity:.9;color:#fff;font:500 13px/1.3 system-ui,sans-serif`;
    tag.style[above ? 'bottom' : 'top'] = `${above ? innerHeight - (rect.y - pad - gap) : rect.y + rect.height + pad + gap}px`;
    layer.append(tag);
    if (arrow) {
      const head = document.createElement('div');
      head.style.cssText = `position:absolute;left:${arrowX - 10}px;width:20px;height:${gap}px;${above ? 'bottom' : 'top'}:${above ? innerHeight - (rect.y - pad) : rect.y + rect.height + pad}px`;
      head.innerHTML = `<svg width="20" height="${gap}" viewBox="0 0 20 30" style="${above ? '' : 'transform:rotate(180deg)'}"><path d="M10 0V22M2 15L10 28L18 15" fill="none" stroke="${INK}" stroke-opacity=".75" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`;
      layer.append(head);
    }
  }
  document.body.append(layer);
}

const clearAnnotations = (page) => page.evaluate(() => document.querySelectorAll('[data-verify-annotation]').forEach((node) => node.remove()));

async function typeLikeAHuman(page, text, demo) {
  for (const char of text) {
    await page.keyboard.type(char);
    await page.waitForTimeout(45 + demo.random() * 90 + (demo.random() < 0.08 ? 180 : 0));
  }
}

// The page a recording must already show at its first frame, and the goto step that becomes redundant.
function openingPage(steps, loginUrl) {
  const first = steps.findIndex((step) => !['chapter', 'tag', 'wait'].includes(Object.keys(step).find((key) => key !== 'note')));
  if (first < 0) return null;
  const [action] = Object.keys(steps[first]).filter((key) => key !== 'note');
  if (action === 'goto') return { url: steps[first].goto, skip: first };
  if (action === 'login' && loginUrl) return { url: loginUrl, skip: -1 };
  return null;
}

export const STEPS = ['goto', 'login', 'click', 'fill', 'select', 'check', 'uncheck', 'upload', 'press', 'wait', 'waitFor', 'expectText', 'screenshot', 'snapshot', 'annotate', 'chapter', 'tag'];

// `app` is the project adapter:
// - visit(url): navigate, signing in when needed, and return the HTTP status;
// - signIn(value): play a `login` step;
// - resolveFile(path): absolute path of an `upload` file;
// - loginUrl (optional): page shown first when a recording starts with a `login` step;
// - snapshotSelector (optional): default region of `snapshot` steps, `body` otherwise.
export async function playStep(page, step, { dir, demo = null, app }) {
  const [action] = Object.keys(step).filter((key) => key !== 'note');
  const value = step[action];
  switch (action) {
    case 'goto':
      return { status: await app.visit(value), url: page.url() };
    case 'login':
      await app.signIn(value);
      return { url: page.url() };
    case 'click': {
      const target = locate(page, value);
      await glide(page, target, demo);
      await target.click();
      await page.waitForLoadState('networkidle');
      return { url: page.url() };
    }
    case 'fill': {
      const target = locate(page, value.target);
      await glide(page, target, demo);
      if (demo) {
        await target.click();
        // Typing replaces the current value, like fill() does.
        await page.keyboard.press('ControlOrMeta+A');
        await typeLikeAHuman(page, String(value.value), demo);
      } else {
        await target.fill(String(value.value));
      }
      return {};
    }
    case 'select': {
      const target = locate(page, value.target);
      await glide(page, target, demo);
      await target.selectOption(value.value);
      return {};
    }
    case 'annotate': {
      if (value === 'clear') {
        await clearAnnotations(page);
        return {};
      }
      const target = locate(page, value.target);
      await glide(page, target, demo);
      await target.scrollIntoViewIfNeeded();
      const rect = await target.boundingBox();
      if (!rect) throw new Error('Cannot annotate a target without a box.');
      await clearAnnotations(page);
      await page.evaluate(drawAnnotation, { rect, box: value.box ?? true, arrow: value.arrow ?? Boolean(value.label), label: value.label });
      // Outside demo mode the annotation stays, so that the next screenshot step captures it.
      if (demo) {
        await page.waitForTimeout(value.for ?? 2000);
        if (!value.keep) await clearAnnotations(page);
      }
      return { annotated: value.label ?? null };
    }
    case 'chapter': {
      // Drawn as a plain overlay rather than with showChapter(), which fades in and leaves the first frames bare.
      const card = await page.screencast.showOverlay(`<div style="position:fixed;inset:0;display:flex;align-items:center;justify-content:center;background:rgba(255,255,255,.35);backdrop-filter:blur(8px);font-family:system-ui,sans-serif"><div style="min-width:340px;padding:28px 56px;border-radius:14px;background:rgba(30,41,59,.9);color:#fff;text-align:center;box-shadow:0 12px 40px rgba(15,23,42,.35)"><div style="font-size:30px;font-weight:700">${value.title}</div>${value.description ? `<div style="margin-top:8px;font-size:17px;color:#cbd5e1">${value.description}</div>` : ''}</div></div>`);
      await page.waitForTimeout(value.for ?? 2000);
      await card.dispose();
      return {};
    }
    case 'tag':
      await demo?.tag?.dispose();
      if (demo && value) demo.tag = await page.screencast.showOverlay(`<div style="position:fixed;top:12px;left:50%;transform:translateX(-50%);padding:4px 12px;border-radius:6px;font:700 14px system-ui,sans-serif;letter-spacing:.05em;color:#fff;background:${/avant|before/i.test(value) ? '#6b7280' : '#16a34a'}">${value}</div>`);
      return {};
    case 'check':
      await locate(page, value).check();
      return {};
    case 'uncheck':
      await locate(page, value).uncheck();
      return {};
    case 'upload': {
      const target = locate(page, value.target);
      await glide(page, target, demo);
      await target.setInputFiles(app.resolveFile(value.file));
      return {};
    }
    case 'press':
      await page.keyboard.press(value);
      return {};
    case 'wait':
      await page.waitForTimeout(Number(value));
      return {};
    case 'waitFor':
      await locate(page, value).waitFor({ state: step.state ?? 'visible', timeout: step.timeout ?? 15000 });
      return {};
    case 'expectText': {
      const text = await page.locator(step.within ?? 'body').innerText();
      if (!text.includes(value)) throw new Error(`Expected text not found: "${value}".`);
      return { found: value };
    }
    case 'screenshot': {
      const path = join(dir, `${value}.png`);
      await page.screenshot({ path, fullPage: step.full ?? false });
      return { artifact: path };
    }
    case 'snapshot': {
      const path = join(dir, `${value}.aria.yml`);
      writeFileSync(path, await page.locator(step.selector ?? app.snapshotSelector ?? 'body').first().ariaSnapshot());
      return { artifact: path };
    }
    default:
      throw new Error(`Unknown step "${action}". Steps: ${STEPS.join(', ')}.`);
  }
}

// Plays a journey in an open page. A recording never starts on a blank page: the first page is loaded
// before recording begins, and the step that would navigate to it is skipped.
export async function runJourney(page, journey, { dir, demo = null, recording = false, viewport, app }) {
  const results = [];
  let error = null;
  const video = recording ? join(dir, `${journey.name}.webm`) : null;
  const opening = recording ? openingPage(journey.steps, app.loginUrl) : null;
  try {
    if (opening) await app.visit(opening.url);
    if (recording) await page.screencast.start({ path: video, size: viewport });
    for (const [index, step] of journey.steps.entries()) {
      // The note of a step doubles as its subtitle in the video.
      const subtitle = demo && step.note ? await page.screencast.showOverlay(`<div style="position:fixed;left:50%;bottom:48px;transform:translateX(-50%);max-width:80%;padding:8px 18px;border-radius:8px;background:rgba(17,24,39,.85);color:#fff;font:500 18px/1.4 system-ui,sans-serif;text-align:center">${step.note}</div>`) : null;
      try {
        const preloaded = opening?.skip === index;
        results.push({ index, step, ...(preloaded ? { url: page.url() } : await playStep(page, step, { dir, demo, app })) });
        if (demo && !SILENT_STEPS.has(Object.keys(step).find((key) => key !== 'note'))) await page.waitForTimeout(demo.pace);
        await subtitle?.dispose();
      } catch (stepError) {
        const path = join(dir, `${journey.name}-failure.png`);
        await page.screenshot({ path }).catch(() => {});
        error = `Step ${index} ${JSON.stringify(step)} failed: ${stepError.message}`;
        results.push({ index, step, error: stepError.message, artifact: path });
        break;
      }
    }
  } finally {
    if (recording) {
      await page.screencast.stop().catch(() => {});
      results.push({ video });
    }
  }
  return { error, results };
}

// Extracts one frame of a recording with the browser itself, so checking a video needs no ffmpeg.
export async function extractFrame(browser, video, seconds, out, viewport) {
  const page = await browser.newPage({ viewport });
  await page.goto(`file://${video}`);
  await page.evaluate(async (time) => {
    const player = document.querySelector('video');
    player.controls = false;
    player.currentTime = time;
    await new Promise((done) => player.addEventListener('seeked', done, { once: true }));
  }, Number(seconds));
  await page.locator('video').screenshot({ path: out });
  return out;
}

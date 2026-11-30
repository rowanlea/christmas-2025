const CAPTION_MS = 1500;
const CANVAS_PX = 900;

const cardsEl = document.getElementById('cards');
const emptyEl = document.getElementById('empty');
const reduceMotion = matchMedia('(prefers-reduced-motion: reduce)').matches;

const ART = JSON.parse(document.getElementById('hth-art').textContent);
const DATA = JSON.parse(document.getElementById('hth-data').textContent);

const artCache = new Map();
function artFor(size) {
  if (!artCache.has(size)) artCache.set(size, loadArt(ART, size));
  return artCache.get(size);
}

function makeCanvas() {
  const c = document.createElement('canvas');
  c.width = c.height = CANVAS_PX;
  return c;
}

function pane(label, canvas) {
  const p = document.createElement('div');
  p.className = 'pane';
  p.append(canvas);
  if (label) {
    const l = document.createElement('span');
    l.className = 'label';
    l.textContent = label;
    p.append(l);
  }
  return p;
}

function differing(answer, expected) {
  const out = [];
  const n = Math.max(answer.length, expected.length);
  for (let i = 0; i < n; i++) if (answer[i] !== expected[i]) out.push(i);
  return out;
}

class Player {
  constructor(card, kind) {
    this.card = card;
    this.frames = new Map();
    this.next = 0;
    // Passes skipped before frames the program failed on; shown with the next tree.
    this.carried = 0;
    this.done = null;
    this.finished = false;
    this.timer = null;
    this.ringed = [];
    this.states = '.'.repeat((card.size * (card.size + 1)) / 2);
    this.interval = card.intervalMs > 0 ? card.intervalMs : 100;
    this.hasExpected = kind === 'test' && !!card.expected;

    this.el = document.createElement('article');
    this.el.className = 'card';
    const h = document.createElement('h2');
    h.textContent = card.title;
    this.badge = document.createElement('span');
    this.badge.className = 'badge';
    this.badge.hidden = true;
    h.append(this.badge);
    this.summaryEl = document.createElement('p');
    this.summaryEl.className = 'summary';
    this.summaryEl.textContent = card.summary || '';
    this.canvas = makeCanvas();
    this.ctx = this.canvas.getContext('2d');
    this.caption = document.createElement('div');
    this.caption.className = 'caption';
    this.caption.hidden = true;
    const actual = pane(this.hasExpected ? 'actual' : '', this.canvas);
    actual.append(this.caption);
    const pair = document.createElement('div');
    pair.className = 'pair';
    pair.append(actual);
    if (this.hasExpected) {
      this.expCanvas = makeCanvas();
      pair.append(pane('expected', this.expCanvas));
    }
    this.el.append(h, this.summaryEl, pair);
    this.ready = artFor(card.size).then((art) => {
      this.art = art;
      this.draw(0);
      if (this.hasExpected) {
        drawTree(this.expCanvas.getContext('2d'), art, { states: card.expected });
      }
    });
  }

  draw(time, ringed = []) {
    if (this.art) drawTree(this.ctx, this.art, { states: this.states, time, ringed });
  }

  addFrame(f) {
    if (f.index >= this.next && !this.frames.has(f.index)) this.frames.set(f.index, f);
    this.kick();
  }

  markDone(d) {
    this.done = d;
    this.kick();
  }

  kick() {
    if (this.timer === null && !this.finished) this.timer = setTimeout(() => this.step(), 0);
  }

  later(ms) {
    this.timer = setTimeout(() => this.step(), ms);
  }

  showCaption(n, then) {
    this.caption.textContent = `${n.toLocaleString('en-GB')} passes later`;
    this.caption.hidden = false;
    this.timer = setTimeout(() => {
      this.caption.hidden = true;
      then();
    }, CAPTION_MS);
  }

  async step() {
    await this.ready;
    this.timer = null;
    if (this.finished) return;
    if (!this.frames.has(this.next) && this.done) {
      const ahead = [...this.frames.keys()].filter((i) => i > this.next);
      if (ahead.length) this.next = Math.min(...ahead);
    }
    const f = this.frames.get(this.next);
    if (f) {
      this.frames.delete(f.index);
      this.next = f.index + 1;
      const skipped = this.carried + f.skippedBefore;
      if (f.failed) {
        this.carried = skipped;
        this.kick();
        return;
      }
      this.carried = 0;
      const play = () => {
        this.states = f.line;
        this.draw(0);
        this.later(this.interval);
      };
      if (skipped > 0) this.showCaption(skipped, play);
      else play();
      return;
    }
    if (this.done) {
      const skipped = this.carried + this.done.skippedAtEnd;
      if (skipped > 0) this.showCaption(skipped, () => this.finish());
      else this.finish();
    }
  }

  finish() {
    this.finished = true;
    const answer = this.card.answer;
    if (answer) this.states = answer;
    if (this.hasExpected) {
      if (answer) this.ringed = differing(answer, this.card.expected);
      const pass = !!answer && this.ringed.length === 0;
      this.badge.textContent = pass ? 'PASS' : 'FAIL';
      this.badge.className = 'badge ' + (pass ? 'pass' : 'fail');
      this.badge.hidden = false;
    }
    this.draw(0, this.ringed);
  }

  twinkle(time) {
    if (this.finished && !reduceMotion) this.draw(time, this.ringed);
  }
}

const players = new Map();
for (const c of DATA.cards) {
  const p = new Player(c, DATA.kind);
  players.set(c.id, p);
  cardsEl.append(p.el);
}
cardsEl.classList.toggle('single', DATA.cards.length === 1);
emptyEl.hidden = DATA.cards.length > 0;
for (const f of DATA.frames) players.get(f.card)?.addFrame(f);
for (const d of DATA.done) players.get(d.card)?.markDone(d);

function loop(time) {
  for (const p of players.values()) p.twinkle(time);
  requestAnimationFrame(loop);
}

requestAnimationFrame(loop);

/**
 * The differential golden for the turn-title queue and its file (turn-title.ts
 * TurnTitles; server-go/internal/herdr/turntitle.go): every case in
 * testdata/turntitles-cases.json drives a real TurnTitles in a temp folder,
 * the model answering each summarize call when the case says, under fake
 * timers. Each op records the summarize calls it started and the titles it
 * settled (sorted: Node settles them a microtask apart, Go at once).
 * `HERDR_GOLDEN_UPDATE=1` writes turntitles-golden.jsonl; otherwise the
 * output must equal it. The Go test (TestTurnTitlesGolden) compares its own
 * output to the same file, byte for byte.
 */
import fs from 'fs';
import os from 'os';
import path from 'path';
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { TurnTitles } from './turn-title';

const TESTDATA = path.join(__dirname, '..', '..', 'server-go', 'internal', 'herdr', 'testdata');
const GOLDEN = path.join(TESTDATA, 'turntitles-golden.jsonl');

type Json = any;

const flush = async () => {
    // The fake summarizer and queue settle through promises; a new event-loop
    // turn drains those microtasks without eight unrelated scheduling waits.
    await new Promise(r => setImmediate(r));
};

async function runCase(c: Json, dir: string): Promise<unknown> {
    const file = c.file === false ? null : path.join(dir, 'sub', 'turn-titles.json');
    if (file && typeof c.initial === 'string') {
        fs.mkdirSync(path.dirname(file), { recursive: true });
        fs.writeFileSync(file, c.initial);
    }
    const calls: { resolve: (v: string | null) => void; reject: (e: Error) => void }[] = [];
    let started: unknown[] = [];
    let settled: [string, unknown][] = [];
    const summarize = (text: string) =>
        new Promise<string | null>((resolve, reject) => {
            started.push([calls.length, text]);
            calls.push({ resolve, reject });
        });
    const make = () => new TurnTitles(summarize, c.timeoutMs ?? undefined, file, c.concurrency ?? undefined);
    let tt = make();
    const out: unknown[] = [];
    for (const op of (c.ops ?? []) as Json[]) {
        started = [];
        settled = [];
        let r: unknown = null;
        switch (op.op) {
            case 'title': {
                const timeout = op.timeout === 'inf' ? Infinity : (op.timeout ?? undefined);
                void tt.titleOf(op.session, { id: op.id, text: op.text }, timeout).then(t => settled.push([op.tag, t ?? null]));
                break;
            }
            case 'answer': {
                const call = calls[op.n];
                if (call) {
                    if (typeof op.error === 'string') call.reject(new Error(op.error));
                    else call.resolve(op.raw ?? null);
                }
                break;
            }
            case 'advance':
                vi.advanceTimersByTime(op.ms);
                break;
            case 'save':
                tt.save();
                break;
            case 'reload':
                tt = make();
                break;
            case 'file':
                r = file && fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : null;
                break;
            default:
                throw new Error(`unknown op ${JSON.stringify(op)}`);
        }
        await flush();
        settled.sort((a, b) => (a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0));
        out.push([op.op, started, settled, r]);
    }
    return out;
}

describe('turn titles golden', () => {
    const cases = JSON.parse(fs.readFileSync(path.join(TESTDATA, 'turntitles-cases.json'), 'utf8')).cases as Json[];
    const update = process.env.HERDR_GOLDEN_UPDATE === '1';
    const want = update ? [] : fs.readFileSync(GOLDEN, 'utf8').trimEnd().split('\n');
    const lines = new Map<number, string>();
    let root: string | undefined;
    beforeAll(() => {
        if (!update) expect(cases.length).toBe(want.length);
        root = fs.realpathSync(fs.mkdtempSync(path.join(fs.realpathSync(os.tmpdir()), 'turntitles-')));
    });
    afterAll(() => {
        try {
            if (update && lines.size === cases.length) {
                fs.writeFileSync(GOLDEN, cases.map((_, i) => lines.get(i)!).join('\n') + '\n');
            }
        } finally {
            if (root) fs.rmSync(root, { recursive: true, force: true });
        }
    });
    beforeEach(() => {
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });
        vi.spyOn(console, 'warn').mockImplementation(() => {});
    });
    afterEach(() => {
        vi.useRealTimers();
        vi.restoreAllMocks();
    });

    cases.forEach((c, i) => {
        it(c.name, async () => {
            const dir = path.join(root!, 'c' + i);
            fs.mkdirSync(dir);
            const line = JSON.stringify({ name: c.name, out: await runCase(c, dir) });
            lines.set(i, line);
            vi.clearAllTimers();
            if (!update) expect(line, c.name).toBe(want[i]);
        });
    });
});

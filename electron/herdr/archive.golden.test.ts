/**
 * The differential golden for the archived chats' list (archive.ts;
 * server-go/internal/herdr/archive.go): every case in
 * testdata/archive-cases.json run against a real HerdrArchive in a temp
 * folder, from the file the case starts with, Math.random answering as the
 * case says. `HERDR_GOLDEN_UPDATE=1` writes archive-golden.jsonl; otherwise
 * the output must equal it. The Go test (TestArchiveGolden) compares its
 * own output to the same file, byte for byte.
 */
import fs from 'fs';
import os from 'os';
import path from 'path';
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest';
import { HerdrArchive, resumableAgentOf } from './archive';

const TESTDATA = path.join(__dirname, '..', '..', 'server-go', 'internal', 'herdr', 'testdata');
const GOLDEN = path.join(TESTDATA, 'archive-golden.jsonl');

type Json = any;

function runCase(c: Json, dir: string): unknown {
    const file = path.join(dir, 'sub', 'archived-tabs.json');
    if (typeof c.file === 'string') {
        fs.mkdirSync(path.dirname(file), { recursive: true });
        fs.writeFileSync(file, c.file);
    }
    const random = [...((c.random ?? []) as number[])];
    const spy = vi.spyOn(Math, 'random').mockImplementation(() => random.shift() ?? 0.5);
    const read = () => (fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : null);
    let a = new HerdrArchive(file);
    const out: unknown[] = [];
    try {
        for (const op of (c.ops ?? []) as Json[]) {
            let r: unknown;
            switch (op.op) {
                case 'list':
                    r = a.list();
                    break;
                case 'count':
                    r = a.count();
                    break;
                case 'get':
                    r = a.get(op.id) ?? null;
                    break;
                case 'settings':
                    r = a.settings();
                    break;
                case 'setSettings':
                    r = a.setSettings(op.change);
                    break;
                case 'add':
                    r = a.add(op.chat);
                    break;
                case 'remove':
                    r = a.remove(op.id);
                    break;
                case 'forget':
                    r = a.forgetSessions((op.open as string[][]).map(([agent, session]) => ({ agent, session })));
                    break;
                case 'hide':
                    a.hide(op.agent, op.session);
                    r = null;
                    break;
                case 'hideMany':
                    for (let i = 0; i < op.n; i++) a.hide('pi', `k${i}`);
                    r = null;
                    break;
                case 'known':
                    r = [...a.knownSessions()].sort();
                    break;
                case 'knownCount':
                    r = a.knownSessions().size;
                    break;
                case 'reload':
                    a = new HerdrArchive(file);
                    r = null;
                    break;
                case 'file':
                    r = read();
                    break;
                case 'fileSummary': {
                    const f = JSON.parse(read() ?? '{}');
                    r = [f.hidden?.length ?? null, f.hidden?.[0] ?? null, f.hidden?.at(-1) ?? null];
                    break;
                }
                case 'resumable':
                    r = resumableAgentOf(op.pane) ?? null;
                    break;
                default:
                    throw new Error(`unknown op ${JSON.stringify(op)}`);
            }
            out.push([op.op, JSON.parse(JSON.stringify(r ?? null))]);
        }
    } finally {
        spy.mockRestore();
    }
    return out;
}

describe('archive golden', () => {
    const cases = JSON.parse(fs.readFileSync(path.join(TESTDATA, 'archive-cases.json'), 'utf8')).cases as Json[];
    const update = process.env.HERDR_GOLDEN_UPDATE === '1';
    const want = update ? [] : fs.readFileSync(GOLDEN, 'utf8').trimEnd().split('\n');
    const lines = new Map<number, string>();
    let root: string | undefined;
    beforeAll(() => {
        if (!update) expect(cases.length).toBe(want.length);
        root = fs.realpathSync(fs.mkdtempSync(path.join(fs.realpathSync(os.tmpdir()), 'archive-')));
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

    cases.forEach((c, i) => {
        // The cap case persists over 2,000 real snapshots. Give that disk-I/O
        // case its own bounded budget; the other cases keep the default 5 s.
        const timeout = (c.ops as Json[]).some(op => op.op === 'hideMany') ? 15_000 : undefined;
        it(
            c.name,
            () => {
                const dir = path.join(root!, 'c' + i);
                fs.mkdirSync(dir);
                const line = JSON.stringify({ name: c.name, out: runCase(c, dir) });
                lines.set(i, line);
                if (!update) expect(line, c.name).toBe(want[i]);
            },
            timeout
        );
    });
});

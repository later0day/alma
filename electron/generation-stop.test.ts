import { describe, expect, it, vi } from 'vitest';
import { generationId } from './generation-registry';
import { deferGenerationStop, matchesGenerationStop } from './generation-stop';

describe('generation-scoped stop', () => {
    it('does not abort or reset a newer turn after the old finalize resolves', async () => {
        let finish!: () => void;
        const gate = new Promise<void>(resolve => {
            finish = resolve;
        });
        const first = new AbortController();
        let live: AbortController | undefined = first;
        const stop = vi.fn(() => live?.abort());
        const stale = vi.fn();
        deferGenerationStop(gate, first, () => live, stop, stale);
        live = new AbortController();
        finish();
        await gate;
        expect(stop).not.toHaveBeenCalled();
        expect(live.signal.aborted).toBe(false);
        expect(stale).toHaveBeenCalledOnce();
    });

    it('stops the same live controller and tolerates an already completed turn', async () => {
        for (const target of [new AbortController(), undefined]) {
            const stop = vi.fn(() => target?.abort());
            const stale = vi.fn();
            deferGenerationStop(Promise.resolve(), target, () => target, stop, stale);
            await Promise.resolve();
            expect(stop).toHaveBeenCalledOnce();
            expect(stale).not.toHaveBeenCalled();
        }
    });

    it('drops a completed controller instead of resetting the thread after its gate', async () => {
        const stop = vi.fn();
        const stale = vi.fn();
        deferGenerationStop(Promise.resolve(), new AbortController(), () => undefined, stop, stale);
        await Promise.resolve();
        expect(stop).not.toHaveBeenCalled();
        expect(stale).toHaveBeenCalledOnce();
    });

    it('rejects stale or invalid cross-process generations before any stop side effects', () => {
        const first = new AbortController(),
            second = new AbortController();
        const gid = generationId(first);
        expect(matchesGenerationStop(gid, first)).toBe(true);
        expect(matchesGenerationStop(gid, second)).toBe(false);
        expect(matchesGenerationStop(gid, undefined)).toBe(false);
        for (const bad of [0, -1, '1', null, {}, 0.5, Number.NaN]) expect(matchesGenerationStop(bad, first)).toBe(false);
        expect(matchesGenerationStop(undefined, second)).toBe(true);
    });

    it('does not turn a failed gate into an unhandled rejection or a stop', async () => {
        const stop = vi.fn(),
            stale = vi.fn();
        deferGenerationStop(Promise.reject(new Error('bridge down')), 1, () => 1, stop, stale);
        await Promise.resolve();
        expect(stop).not.toHaveBeenCalled();
        expect(stale).toHaveBeenCalledOnce();
    });
});

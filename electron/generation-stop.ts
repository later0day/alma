import { generationId } from './generation-registry';

/** A forwarded stop may name only the controller Go saw at receipt. */
export function matchesGenerationStop(expected: unknown, current: unknown): boolean {
    if (expected === undefined) return true; // legacy / preparing / idle stop
    return typeof expected === 'number' && Number.isSafeInteger(expected) && expected > 0 && generationId(current) === expected;
}

/**
 * StopGate waits across an asynchronous finalize. The thread can already
 * hold its next turn by the time it answers: never replay the old stop on
 * that new controller (nor reset its generating state).
 */
export function deferGenerationStop<T>(gate: Promise<unknown>, target: T, current: () => T, stop: () => void, stale: () => void): void {
    void gate.then(() => {
        if (current() === target) stop();
        else stale();
    }, stale);
}

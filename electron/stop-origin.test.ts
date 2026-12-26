import { afterEach, describe, expect, it, vi } from 'vitest';
import { logStopOrigin, readStopOrigin } from './stop-origin';

afterEach(() => vi.restoreAllMocks());

describe('local stop provenance', () => {
    it('retains the same request across native, Go and Node', () => {
        const input = {
            requestId: 'native-12-34-1',
            source: 'composer-button',
            caller: 'composer.go:435',
            receivedAt: '2026-12-26T16:37:44.500Z',
            clientId: 'c4',
        };
        expect(readStopOrigin(input)).toMatchObject(input);
    });

    it('gives unlabelled legacy stops distinct diagnostic ids', () => {
        const first = readStopOrigin(undefined, 'unlabelled-client');
        const second = readStopOrigin(undefined, 'unlabelled-client');
        expect(first.requestId).not.toBe(second.requestId);
        expect(first.source).toBe('unlabelled-client');
    });

    it('omits content, credentials and forged multiline fields', () => {
        const spy = vi.spyOn(console, 'log').mockImplementation(() => {});
        const origin = readStopOrigin({
            source: 'escape-shortcut\nforged log',
            caller: 'secret\nlog',
            prompt: 'PRIVATE_PROMPT',
            authorization: 'PRIVATE_CREDENTIAL',
            receivedAt: 'PRIVATE_DATE',
        });
        logStopOrigin('received', { threadId: 't1', origin });
        const output = JSON.stringify(spy.mock.calls);
        for (const secret of ['PRIVATE_PROMPT', 'PRIVATE_CREDENTIAL', 'PRIVATE_DATE', 'forged log', 'secret']) expect(output).not.toContain(secret);
        expect(origin.source).toBe('node-stop');
    });
});

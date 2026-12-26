/** Local-only stop provenance. Never log the incoming frame, prompts or keys. */
export interface StopOrigin {
    requestId: string;
    source: string;
    client?: string;
    caller?: string;
    requestedAt?: string;
    receivedAt?: string;
    clientId?: string;
}

let stopSequence = 0;
const token = /^[a-zA-Z0-9_.:/-]{1,160}$/;
const valueToken = (value: unknown): string | undefined => (typeof value === 'string' && token.test(value) ? value : undefined);
const dateToken = (value: unknown): string | undefined =>
    typeof value === 'string' && /^\d{4}-\d\d-\d\dT[\d:.]+Z$/.test(value) && Number.isFinite(Date.parse(value)) ? value : undefined;

export function readStopOrigin(value: unknown, source = 'node-stop'): StopOrigin {
    const input = value && typeof value === 'object' ? (value as Record<string, unknown>) : {};
    return {
        requestId: valueToken(input.requestId) ?? `node-${process.pid.toString(16)}-${Date.now().toString(16)}-${(++stopSequence).toString(16)}`,
        source: valueToken(input.source) ?? source,
        client: valueToken(input.client),
        caller: valueToken(input.caller),
        requestedAt: dateToken(input.requestedAt),
        receivedAt: dateToken(input.receivedAt),
        clientId: valueToken(input.clientId),
    };
}

/** Stack locations identify internal callers without logging argument values. */
export function stopCallSite(): string[] {
    return (new Error().stack ?? '')
        .split('\n')
        .slice(2, 7)
        .map(line => line.trim());
}

export function logStopOrigin(stage: string, fields: { threadId?: string; turnId?: string; origin: StopOrigin; caller?: string[]; reason?: string }): void {
    console.log(`[stop-origin] ${JSON.stringify({ backend: 'node', stage, ...fields })}`);
}

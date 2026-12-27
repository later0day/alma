import { beforeEach, describe, expect, it, vi } from 'vitest';

const stub = vi.hoisted(() => ({ mapping: { platform: 'weixin' as string | undefined, chatId: 'wx-1', userId: 'user1' } }));

vi.mock('../channels/channel-mapping', () => ({
    channelMappingService: {
        getMappingByThreadId: () => stub.mapping,
        getAnyMappingByThreadId: () => stub.mapping,
    },
}));

import { bashTool } from './bash';
import { toolHooksContext } from './toolHooks';

// `alma send photo` goes to ALMA_CHAT_ID first: in a thread that is a
// channel's too, what the user asks for in the app stays in the app
// (Discord: fan).
describe.skipIf(process.platform === 'win32')('the channel chat a Bash call is told', () => {
    beforeEach(() => {
        stub.mapping.platform = 'weixin';
    });
    const chat = async (source?: string) => {
        const context = { threadId: 'thread1', messageId: 'm1', source };
        const out: unknown = await toolHooksContext.runWithContext(context, () =>
            bashTool.execute!(
                { command: 'echo "[$ALMA_CHAT_ID|$ALMA_THREAD_ID]"', description: 'd', run_in_background: false },
                { toolCallId: 'c1', messages: [], context: {} }
            )
        );
        if (typeof out !== 'object' || out === null || !('stdout' in out) || typeof out.stdout !== 'string') {
            throw new Error('Bash did not return stdout');
        }
        return out.stdout.trim();
    };
    it('is none for a turn sent in the app', async () => {
        expect(await chat()).toBe('[|thread1]');
    });
    it('is the thread’s for a turn from the channel or one that resumes it', async () => {
        expect(await chat('weixin')).toBe('[wx-1|thread1]');
        expect(await chat('background-resume')).toBe('[wx-1|thread1]');
    });
    it('keeps the chat address when the mapping has no platform', async () => {
        stub.mapping.platform = undefined;
        expect(await chat('background-resume')).toBe('[wx-1|thread1]');
    });
    it('includes the plugin platform in the chat address', async () => {
        stub.mapping.platform = 'plugin:relay';
        expect(await chat('background-resume')).toBe('[plugin:relay/wx-1|thread1]');
    });
});

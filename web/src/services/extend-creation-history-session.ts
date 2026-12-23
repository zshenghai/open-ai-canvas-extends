import { localForageStorageForScope } from "@/lib/localforage-storage";
import { getActiveUserScope, type UserSessionSnapshot } from "@/lib/user-scope";
import type { CreationConversation } from "@/pages/create/creation-types";
import { creationHistoryAPI } from "./api/creation-history";
import { readCreationConversationNavigation, writeCreationConversationSnapshot } from "./creation-conversation-snapshot";
import { loadCreationConversations, removeCreationConversationSnapshot } from "./creation-conversation-store";
import { creationHistoryMedia } from "./creation-history-media";
import { CREATION_HISTORY_SYNC_KEY, CreationHistorySync, type HistorySyncStatus } from "./creation-history-sync";

export function createHistorySession(
    scope: string,
    signal: AbortSignal,
    options: {
        active: () => boolean;
        cloud: boolean;
        onChange: (items: CreationConversation[]) => void;
        onStatus: (status: HistorySyncStatus) => void;
    },
) {
    const storage = localForageStorageForScope(scope);
    return new CreationHistorySync({
        ...options,
        read: async () => await storage.getItem(CREATION_HISTORY_SYNC_KEY),
        readLegacy: () => loadCreationConversations<CreationConversation>(scope),
        write: async (value) => {
            await storage.setItem(CREATION_HISTORY_SYNC_KEY, value);
        },
        api: creationHistoryAPI(scope, signal),
        prepare: creationHistoryMedia(scope, signal, options.active),
    });
}

// 非创作页只同步本次删除，不拉取其他历史或迁移媒体。
export async function deleteSidebarConversation(user: UserSessionSnapshot, id: string) {
    const { scope, signal } = user;
    const active = () => !signal.aborted && getActiveUserScope() === scope && !readCreationConversationNavigation(scope);
    const session = createHistorySession(scope, signal, { active, cloud: true, onChange: () => {}, onStatus: () => {} });
    try {
        const next = removeCreationConversationSnapshot(await session.load(), id);
        const persisted = await session.remove(id, next);
        if (active()) writeCreationConversationSnapshot(scope, persisted);
        try {
            await session.syncDeletion(id);
            return "synced";
        } catch {
            // 删除已在本机排队，下次进入创作页时自动重试。
            return "pending";
        }
    } finally {
        session.dispose();
    }
}

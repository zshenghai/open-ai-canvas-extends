import { App } from "antd";
import { useTranslation } from "react-i18next";
import { assertCurrentUserSession, captureUserSession, isUserSessionInvalidated } from "@/lib/user-scope";
import { readCreationConversationNavigation } from "@/services/creation-conversation-snapshot";

export function useConfirmDeleteCreationConversation(scope: string) {
    const { t } = useTranslation();
    const { modal, message } = App.useApp();
    return (conversation: { id: string; title: string }) => {
        const user = captureUserSession(true);
        const page = readCreationConversationNavigation(scope);
        if (!conversation.id || isUserSessionInvalidated() || scope !== user.scope || page?.canSelect === false) {
            message.warning(t("nav.sidebar.switchUnavailable"));
            return;
        }
        const title = conversation.title.trim() || t("create.conversation.untitled");
        modal.confirm({
            className: "workspace-modal workspace-modal-compact",
            title: t("create.page.deleteTitle"),
            content: t("create.page.deleteContent", { title: title.length > 32 ? `${title.slice(0, 32)}...` : title }),
            okText: t("create.history.delete"),
            okButtonProps: { danger: true },
            cancelText: t("create.page.deleteKeep"),
            onOk: async () => {
                try {
                    assertCurrentUserSession(user);
                    if (page !== readCreationConversationNavigation(scope)) throw new Error(t("nav.sidebar.switchUnavailable"));
                    if (page) {
                        await page.deleteConversation(conversation.id);
                    } else {
                        const { deleteSidebarConversation } = await import("@/services/extend-creation-history-session");
                        const status = await deleteSidebarConversation(user, conversation.id);
                        if (status === "pending") {
                            if (!user.signal.aborted) message.warning(t("create.historySync.pending"));
                            return;
                        }
                    }
                    if (!user.signal.aborted) message.success(t("create.page.deleted"));
                } catch (error) {
                    if (user.signal.aborted) return;
                    message.error(error instanceof Error ? error.message : t("create.page.deleteFailed"));
                    throw error;
                }
            },
        });
    };
}

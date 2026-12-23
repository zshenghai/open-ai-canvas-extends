import { afterAll, afterEach, beforeEach, expect, mock, test } from "bun:test";
import { Window } from "happy-dom";
import type { CreationConversation } from "@/pages/create/creation-types";

const dom = new Window({ url: "http://localhost/" });
for (const [key, value] of Object.entries({
    window: dom,
    document: dom.document,
    navigator: dom.navigator,
    localStorage: dom.localStorage,
    HTMLElement: dom.HTMLElement,
    Element: dom.Element,
    Node: dom.Node,
    Event: dom.Event,
    MouseEvent: dom.MouseEvent,
    IS_REACT_ACT_ENVIRONMENT: true,
}))
    Object.defineProperty(globalThis, key, { configurable: true, writable: true, value });
mock.module("@/stores/use-user-store", () => ({ useUserStore: (selector: (state: { hydrated: boolean }) => unknown) => selector({ hydrated: true }) }));
let load: () => Promise<CreationConversation[] | null> = async () => [];
let disk: string | null = null;
let failWrite = false;
let offline = false;
let dialog: { title: string; content: string; cancelText: string; okButtonProps: { danger: boolean }; onOk: () => Promise<void> } | undefined;
const notices: string[] = [];
const requests: unknown[] = [];
const pageDeletes: string[] = [];
mock.module("antd", () => ({
    App: {
        useApp: () => ({
            modal: {
                confirm: (options: typeof dialog) => {
                    dialog = options;
                },
            },
            message: { success: (text: string) => notices.push(text), error: (text: string) => notices.push(text), warning: (text: string) => notices.push(text) },
        }),
    },
}));
mock.module("@/lib/localforage-storage", () => ({
    localForageStorageForScope: () => ({
        getItem: async (key: string) => (key === "creation-history-sync-v1" ? disk : JSON.stringify(await load())),
        setItem: async (_key: string, value: string) => {
            if (failWrite) throw new Error("disk full");
            disk = value;
        },
    }),
}));
mock.module("@/services/creation-history-media", () => ({
    creationHistoryMedia: () => async () => {
        throw new Error("不应上传媒体");
    },
}));
mock.module("@/services/api/request", () => ({
    http: {
        post: async (path: string, body: unknown, config: { headers: Record<string, string> }) => {
            requests.push([path, body, config.headers["X-Canvas-Expected-User"]]);
            if (offline) throw new Error("offline");
            return { id: path.split("/")[2], revision: 1, deleted: true, messages: [], conflicts: [] };
        },
    },
}));
await import("@/i18n");
const { act, useState } = await import("react");
const { createRoot } = await import("react-dom/client");
const { MemoryRouter, useLocation, useNavigate } = await import("react-router");
const { setActiveUserScope } = await import("@/lib/user-scope");
const { clearCreationConversationSnapshot, writeCreationConversationSnapshot, readCreationConversationSnapshot, readCreationConversationNavigation } = await import("@/services/creation-conversation-snapshot");
const { useCreationSidebarHistory } = await import("@/hooks/use-creation-sidebar-history");
const { useCreationConversationRoute } = await import("@/pages/create/use-creation-conversation-route");
let host: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
let history: ReturnType<typeof useCreationSidebarHistory>;
let newCount = 0;
let selected: string[] = [];
const video: CreationConversation = { id: "video", title: "视频对话", updatedAt: "2026-11-10T01:00:00Z", messages: [{ id: "m1", role: "user", mode: "video", content: "镜头", createdAt: "2026-11-10T00:00:00Z" }] };
const text: CreationConversation = { ...video, id: "text", title: "文本对话", updatedAt: "2026-11-10T00:00:00Z", messages: [{ ...video.messages[0], mode: "text" }] };
function History({ userId }: { userId: string }) {
    history = useCreationSidebarHistory(userId);
    return <p>{history.items.map((item) => item.title).join("|")}</p>;
}
function Page({ ready, busy }: { ready: boolean; busy: boolean }) {
    const [activeId, setActiveId] = useState("text");
    const location = useLocation();
    const navigate = useNavigate();
    const selectRoute = useCreationConversationRoute({
        scope: "user-a",
        ready,
        activeId,
        canSelect: !busy,
        ids: ["text", "video", "new-id"],
        onSelect: (id) => {
            selected.push(id);
            setActiveId(id);
        },
        onNew: () => {
            newCount++;
            setActiveId("new-id");
            return "new-id";
        },
        onDelete: async (id) => {
            pageDeletes.push(id);
        },
    });
    return (
        <>
            <output>
                {activeId}|{location.search}
            </output>
            <button onClick={() => navigate("/?conversation=video")}>video</button>
            <button
                onClick={() => {
                    setActiveId("text");
                    selectRoute("text");
                }}
            >
                drawer
            </button>
        </>
    );
}
async function renderPage(initial: string, ready = true, busy = false) {
    await act(async () =>
        root.render(
            <MemoryRouter initialEntries={[initial]}>
                <Page ready={ready} busy={busy} />
                <History userId="user-a" />
            </MemoryRouter>,
        ),
    );
}
async function renderHistory(userId = "user-a") {
    await act(async () =>
        root.render(
            <MemoryRouter initialEntries={["/assets"]}>
                <History userId={userId} />
            </MemoryRouter>,
        ),
    );
}
async function eventually(check: () => void) {
    const deadline = Date.now() + 1500;
    let failure: unknown;
    do {
        try {
            check();
            return;
        } catch (error) {
            failure = error;
        }
        await act(async () => {
            await new Promise((resolve) => setTimeout(resolve, 10));
        });
    } while (Date.now() < deadline);
    throw failure;
}
beforeEach(() => {
    setActiveUserScope("user-a");
    clearCreationConversationSnapshot();
    newCount = 0;
    selected = [];
    disk = null;
    dialog = undefined;
    notices.length = requests.length = pageDeletes.length = 0;
    offline = failWrite = false;
    load = async () => [text, video];
    host = document.createElement("div");
    document.body.append(host);
    root = createRoot(host);
});
afterEach(async () => {
    await act(async () => root.unmount());
    host.remove();
    clearCreationConversationSnapshot();
});
afterAll(() => dom.happyDOM.abort());

test("在其他页面取消删除不写入，确认后仅删除选中的对话并同步到当前账号", async () => {
    await renderHistory();
    history.confirmDelete(history.items[0]);
    expect(dialog?.title).toBe("删除历史对话？");
    expect(dialog?.content).toContain("视频对话");
    expect(dialog?.okButtonProps.danger).toBe(true);
    expect(dialog?.cancelText).toBe("保留");
    dialog = undefined;
    expect(disk).toBeNull();
    expect(requests).toHaveLength(0);
    expect(history.items).toHaveLength(2);
    history.confirmDelete(history.items[1]);
    await act(async () => dialog!.onOk());
    expect(requests).toEqual([["/creation-conversations/text/sync", { delete: true }, "user-a"]]);
    expect(history.items.map((item) => item.id)).toEqual(["video"]);
    expect(JSON.parse(disk!).deleted).toEqual([]);
    expect(JSON.parse(disk!).conversations).toEqual([video]);
    expect(notices).toEqual(["历史对话已删除，素材仍保留"]);
});

test("在其他页面本地保存失败不发请求，重试时离线保留删除队列", async () => {
    disk = JSON.stringify({ version: 1, conversations: [video], bases: {}, deleted: [], conflicts: [], removedMessages: {} });
    await renderHistory();
    history.confirmDelete(history.items[0]);
    failWrite = true;
    await expect(dialog!.onOk()).rejects.toThrow("disk full");
    expect(history.items[0].id).toBe("video");
    expect(requests).toHaveLength(0);
    failWrite = false;
    offline = true;
    await act(async () => dialog!.onOk());
    expect(history.items).toHaveLength(0);
    expect(JSON.parse(disk!).deleted).toEqual(["video"]);
    expect(notices).toEqual(["disk full", "历史待同步"]);
});

test("确认前切换账号不会执行旧账号删除", async () => {
    await renderHistory();
    history.confirmDelete(history.items[0]);
    setActiveUserScope("user-b");
    await act(async () => dialog!.onOk());
    expect(disk).toBeNull();
    expect(requests).toHaveLength(0);
    expect(notices).toHaveLength(0);
});

test("首页删除走现有创作会话，确认期间进入忙碌状态会拦截", async () => {
    await renderPage("/?conversation=text");
    history.confirmDelete(history.items[0]);
    await act(async () => dialog!.onOk());
    expect(pageDeletes).toEqual(["video"]);
    expect(disk).toBeNull();
    expect(requests).toHaveLength(0);
    history.confirmDelete(history.items[1]);
    await renderPage("/?conversation=text", true, true);
    await expect(dialog!.onOk()).rejects.toThrow();
    expect(pageDeletes).toEqual(["video"]);
});

test("真实历史 hook 读取创作记录，过滤空对话，按时间与最近模式展示", async () => {
    await renderHistory();
    await eventually(() =>
        expect(history.items.map((item) => [item.id, item.mode])).toEqual([
            ["video", "video"],
            ["text", "text"],
        ]),
    );
    await act(async () => writeCreationConversationSnapshot("user-a", [text, { ...video, messages: [...video.messages, { ...video.messages[0], mode: "image" }] }, { ...text, id: "empty", messages: [] }]));
    expect(history.items.map((item) => [item.id, item.mode])).toEqual([
        ["video", "image"],
        ["text", "text"],
    ]);
});

test("磁盘迟到结果不能覆盖首页新快照；切换账号立即隐藏旧记录", async () => {
    let resolveLoad!: (value: CreationConversation[]) => void;
    load = () =>
        new Promise((resolve) => {
            resolveLoad = resolve;
        });
    await renderHistory();
    await act(async () => writeCreationConversationSnapshot("user-a", [video]));
    await act(async () => resolveLoad([text]));
    expect(history.items.map((item) => item.id)).toEqual(["video"]);
    setActiveUserScope("user-b");
    load = async () => [];
    await renderHistory("user-b");
    await eventually(() => expect(history.loading).toBe(false));
    expect(history.items).toEqual([]);
    expect(readCreationConversationSnapshot("user-a")).toBeNull();
});

test("历史加载失败显示错误，重试后恢复", async () => {
    load = async () => {
        throw new Error("storage unavailable");
    };
    await renderHistory();
    await eventually(() => expect(history.error).toBe("storage unavailable"));
    expect(history.loading).toBe(false);
    load = async () => [video];
    await act(async () => history.refetch());
    await eventually(() => expect(history.items[0]?.id).toBe("video"));
    expect(history.error).toBe("");
});

test("深链接等待首页恢复后选择正确对话，内部抽屉同步 URL", async () => {
    await renderPage("/?conversation=video", false);
    expect(selected).toEqual([]);
    await renderPage("/?conversation=video", true);
    expect(selected).toEqual(["video"]);
    expect(host.querySelector("output")?.textContent).toBe("video|?conversation=video");
    expect(readCreationConversationNavigation("user-a")?.activeId).toBe("video");
    await act(async () => host.querySelectorAll<HTMLButtonElement>("button")[1].click());
    expect(host.querySelector("output")?.textContent).toBe("text|?conversation=text");
});

test("新建只执行一次，URL 替换为真实身份", async () => {
    await renderPage("/?conversation=new");
    await renderPage("/?conversation=new");
    expect(newCount).toBe(1);
    expect(host.querySelector("output")?.textContent).toBe("new-id|?conversation=new-id");
});

test("忙碌时拒绝切换，任务结束不自动执行旧请求", async () => {
    await renderPage("/?conversation=video", true, true);
    expect(selected).toEqual([]);
    expect(host.querySelector("output")?.textContent).toBe("text|?conversation=text");
    await renderPage("/?conversation=video", true, false);
    expect(selected).toEqual([]);
    expect(readCreationConversationNavigation("user-a")?.canSelect).toBe(true);
});

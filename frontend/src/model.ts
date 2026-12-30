export type Step = {
  Prompt: string;
  ViewsPrompt: string;
  App: string;
  AppOverride: boolean;
  Approved?: string;
};
export type Workspace = { Name: string; Chapters: string[]; Next: string };
export type Settings = {
  Root: string;
  Recent: string[];
  Apps: Record<string, string>;
  Detected?: Record<string, string>;
  WorkBuddyPrefillPath?: string;
  Defaults: Step[];
};
export function detectedApps(settings: Settings) {
  const paths = new Set(Object.values(settings.Apps));
  return Object.entries(settings.Detected ?? {}).filter(
    ([id, path]) => id !== "Codex" && !settings.Apps[id] && !paths.has(path),
  );
}

export function applicationNames(settings: Settings, current: string) {
  const detected = detectedApps(settings).map(([name]) => name);
  return [
    ...new Set(
      ["Codex", ...detected, ...Object.keys(settings.Apps), current].filter(
        Boolean,
      ),
    ),
  ];
}

export type Recovery = {
  Stage: number;
  Hash: string;
  Draft: string | null;
  Prompt: string | null;
  ViewsPrompt: string | null;
  AppOverride: string | null;
};
export type View = {
  Recovery: Recovery | null;
  Restore: Record<string, string>;
  Dir: string;
  Name: string;
  Steps: Step[];
  Files: string[];
  Text: string[];
  Hashes: string[];
  Unlocked: boolean[];
  Confirmed: boolean[];
  Images: Record<string, string>;
  LinkedIDs: Record<string, Record<string, boolean>>;
};
export type Asset = {
  id: string;
  name: string;
  description: string;
  aliases?: string;
  prompt3D?: string;
  origin?: string;
};
export type Shot = {
  id: string;
  seconds: number;
  frame: string;
  prompt: string;
};
export type PromptKey = "Prompt" | "ViewsPrompt";
export type Edits = {
  Prompt?: string;
  ViewsPrompt?: string;
  appOverride?: string;
};
type Bridge = {
  SetUnsaved(value: boolean): Promise<void>;
  Settings(): Promise<Settings>;
  Configure(s: Settings): Promise<void>;
  Folder(): Promise<string>;
  SelectApp(): Promise<string>;
  Open(
    root: string,
    space: string,
    chapter: string,
    source: string,
  ): Promise<View>;
  ResetBrokenSettings(): Promise<void>;
  UpdateRecovery(dir: string, draft: Recovery): Promise<void>;
  ChapterHistory(
    dir: string,
    clear: boolean,
    includeTasks: boolean,
  ): Promise<{ Count: number; Bytes: number }>;
  Refresh(): Promise<View>;
  CloseProject(): Promise<void>;
  SetRoot(path: string): Promise<void>;
  Library(): Promise<Workspace[]>;
  NameFolder(
    root: string,
    space: string,
    chapter: string,
    name: string,
  ): Promise<void>;
  TrashWorkspace(
    root: string,
    space: string,
    chapters: string[],
  ): Promise<void>;
  TrashChapter(root: string, space: string, chapter: string): Promise<void>;
  RemoveRecent(path: string): Promise<void>;
  Save(
    v: Pick<View, "Dir" | "Hashes" | "Steps">,
    i: number,
    t: string,
    s: Step,
    action: string,
  ): Promise<View>;
  Preview(path: string, large: boolean): Promise<string>;
  Upload(path: string): Promise<void>;
  RemoveImage(path: string, stamp: string): Promise<void>;
  Catalog(dir: string, i: number): Promise<Asset[]>;
  ImportAsset(dir: string, i: number, id: string, hash: string): Promise<void>;
  Launch(i: number, t: string, h: string, target: string): Promise<boolean>;
  Reveal(): Promise<void>;
  Copy(t: string): Promise<void>;
  Export(version: string): Promise<string>;
};
declare global {
  interface Window {
    go: { main: { App: Bridge } };
    runtime: { EventsOn(event: string, fn: (p: string) => void): () => void };
  }
}
export const api = window.go.main.App;
export const labels = [
  "章节原文",
  "小说改文",
  "改编剧本",
  "人物提取",
  "场景提取",
  "道具提取",
  "人物形象",
  "场景生图",
  "道具生图",
  "剧本分镜",
];
export const promptExamples = [
  "",
  "保留主线和人物关系，压缩心理描写，用动作和对话表现冲突。",
  "按场景拆分剧本，交代时间、地点、人物动作和对白。",
  "合并人物代称，不同时期分开提取，形象提示词以“3D动漫风格”开头。",
  "按地点整理场景，描述空间布局、光线和时间。",
  "提取关键道具，写出纯白背景的 3D 动漫绘图提示词。",
  "根据人物描述生成单人正面站立全身形象图，纯白背景。",
  "根据场景描述生成图片，保留空间布局和光影细节。",
  "在纯白背景下以 3D 动漫风格展示道具，突出材质与结构。",
  "按动作节奏拆分镜头，写清景别、运镜和时长，并引用出镜资源。",
];
export const viewsExample =
  "参考人物形象图，保持五官、发型和服装一致，横向排列正面、侧面和背面全身像。";
export const num = (i: number) => String(i).padStart(2, "0");
export function list<T>(text: string): T[] | null {
  if (!text.trim()) return [];
  try {
    const arr = JSON.parse(text);
    return Array.isArray(arr) &&
      arr.every(
        (a) =>
          a &&
          typeof a.id === "string" &&
          ((typeof a.name === "string" && typeof a.description === "string") ||
            (typeof a.prompt === "string" &&
              typeof a.frame === "string" &&
              typeof a.seconds === "number")),
      )
      ? arr
      : null;
  } catch {
    return null;
  }
}
export function resources(v: View, i?: number) {
  return [3, 4, 5]
    .filter((k) => !i || k === i)
    .flatMap((k) =>
      (list<Asset>(v.Text[k]) || []).flatMap((a) => {
        const base = v.Files[k + 3] + a.id;
        const main = {
          tag: "@{" + a.id + "}",
          path: base + ".png",
          reference: "",
          name: a.name,
          asset: a,
        };
        return k === 3
          ? [
              main,
              {
                tag: "@{" + a.id + ":views}",
                path: base + "-views.png",
                reference: main.path,
                asset: a,
                name: a.name + " · 三视图",
              },
            ]
          : [main];
      }),
    );
}
export function formatPrompt(
  prompt: string,
  all: ReturnType<typeof resources>,
) {
  const used: string[] = [];
  const numbered = prompt.replace(/@\{[^}]+\}/g, (key) => {
    if (!all.some((a) => a.tag === key)) return key;
    if (!used.includes(key)) used.push(key);
    return "@图片" + (used.indexOf(key) + 1);
  });
  const formatted = numbered
    .split("\n")
    .map((line) => {
      // Keep in sync with labelReferences in assets.go.
      if (!line.includes("资源引用")) return line;
      return line.replace(
        /@图片(\d+)/g,
        (token, n: string, offset: number, text: string) => {
          const name = all.find((a) => a.tag === used[+n - 1])?.name;
          if (!name) return token;
          const rest = text.slice(offset + token.length);
          // Already labelled text must not grow a second name.
          if (rest.startsWith("：") || rest.startsWith(":")) return token;
          return token + "：" + name;
        },
      );
    })
    .join("\n");
  return { formatted, used };
}

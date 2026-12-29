import { Dropdown } from "./Dropdown";
import { ask, Modal } from "./Modal";

import { useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  Aperture,
  ArrowUpRight,
  Clock3,
  Pencil,
  BookOpen,
  FolderPlus,
  FolderOpen,
  Settings2,
  Sparkles,
  X,
  Plus,
  Film,
  Trash2,
  ChevronRight,
  FileText,
  Check,
} from "lucide-react";
import {
  api,
  applicationNames,
  detectedApps,
  labels,
  num,
  promptExamples,
  viewsExample,
  type Settings,
  type View,
  type Workspace,
} from "./model";
import { Studio } from "./Studio";
import "./style.css";

function Brand() {
  return (
    <strong className="brand">
      <Aperture size={24} />
      Director <span>Studio</span>
    </strong>
  );
}
const stages = labels.slice(1).map((label, i) => num(i + 1) + " · " + label);

function Config({
  initialStage,
  onDirty,
  settings,
  close,
  apply,
}: {
  initialStage: number;
  onDirty: (value: boolean) => void;
  settings: Settings;
  close: () => void;
  apply: (s: Settings) => Promise<void>;
}) {
  const [form, set] = useState(settings),
    [index, select] = useState(initialStage || 1),
    [alias, setAlias] = useState(""),
    [appError, setAppError] = useState("");
  const dirty =
    form.Apps !== settings.Apps || form.Defaults !== settings.Defaults;
  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);
  const [saving, setSaving] = useState(false);
  async function submit() {
    if (saving) return;
    setSaving(true);
    try {
      await apply(form);
    } finally {
      setSaving(false);
    }
  }
  async function dismiss() {
    if (saving) return;
    if (!dirty || (await ask("放弃尚未保存的偏好修改？"))) close();
  }
  const step = form.Defaults[index];
  function patch(field: string, value: string) {
    const Defaults = form.Defaults.map((s, i) =>
      i === index ? { ...s, [field]: value } : s,
    );
    set({ ...form, Defaults });
  }
  const apps = applicationNames(form, step.App);
  const detected = detectedApps(form);
  async function refreshApps() {
    const { Detected, DoubaoPrefillPath } = await api.Settings();
    set((old) => ({ ...old, Detected, DoubaoPrefillPath }));
  }
  async function add() {
    setAppError("");
    const path = await api.SelectApp();
    if (!path) return;

    const file = path.split(/[\\/]/).pop() ?? "";
    const base = file.replace(/\.(app|exe)$/i, "").trim();
    const id =
      alias.trim() || (base.toLowerCase() === "doubao" ? "豆包" : base);
    if (!id) {
      setAppError("无法识别应用名称，请填写名称后重新选择。");
      return;
    }
    if (apps.some((item) => item.toLowerCase() === id.toLowerCase())) {
      setAppError("应用名称已存在，请换个名称后重新选择。");
      return;
    }
    set({ ...form, Apps: { ...form.Apps, [id]: path } });
    setAlias("");
  }
  function changeAlias(value: string) {
    setAlias(value);
    setAppError("");
  }
  function remove(id: string) {
    const Apps = { ...form.Apps };
    delete Apps[id];
    const Defaults = form.Defaults.map((s) =>
      s.App === id ? { ...s, App: "Codex" } : s,
    );
    set({ ...form, Apps, Defaults });
  }
  return (
    <Modal title="创作偏好" close={dismiss} busy={saving}>
      <div className="row">
        <h4>本机软件</h4>
        <button onClick={refreshApps}>重新检测</button>
      </div>
      <div className="row">
        <b>Codex</b>
        <small>
          {form.Detected?.Codex
            ? "已检测 · " + form.Detected.Codex
            : "内置 · 使用 Codex 协议"}
        </small>
      </div>
      {detected.map(([id, path]) => (
        <div className="row" key={id}>
          <b>{id}</b>
          <small>已检测 · {path}</small>
        </div>
      ))}
      {Object.entries(form.Apps).map(([id, p]) => (
        <div className="row" key={id}>
          <b>{id}</b>
          <small>{p}</small>
          <button onClick={() => remove(id)}>移除</button>
        </div>
      ))}
      <div className="line">
        <input
          aria-label="应用名称"
          placeholder="应用名称（选填，默认使用文件名）"
          value={alias}
          onChange={(e) => changeAlias(e.target.value)}
        />
        <button onClick={add}>
          <Plus />
          选择应用
        </button>
      </div>
      {appError && <small role="alert">{appError}</small>}
      <h4>阶段默认设置</h4>
      <small>
        选择阶段和执行软件，写下希望 AI
        如何处理素材。可以先保存一个阶段，其他阶段以后补充。
      </small>
      <div className="line">
        <Dropdown
          label="创作阶段"
          value={stages[index - 1]}
          options={stages}
          onChange={(stage) => select(stages.indexOf(stage) + 1)}
        />
        <Dropdown
          label="默认执行软件"
          value={step.App}
          options={apps}
          onChange={(app) => patch("App", app)}
        />
      </div>
      {index === 6 && (
        <label htmlFor="default-prompt">人物形象图提示词</label>
      )}
      <textarea
        id="default-prompt"
        autoFocus={initialStage > 0}
        aria-label={
          index === 6 ? "人物形象图提示词" : labels[index] + "默认提示词"
        }
        rows={5}
        placeholder={"例如，" + promptExamples[index]}
        value={step.Prompt}
        onChange={(e) => patch("Prompt", e.target.value)}
      />
      {index === 6 && (
        <>
          <label htmlFor="default-views">三视图提示词</label>
          <textarea
            id="default-views"
            rows={5}
            placeholder={"例如，" + viewsExample}
            value={step.ViewsPrompt}
            onChange={(e) => patch("ViewsPrompt", e.target.value)}
          />
        </>
      )}
      <small>
        保存后，未单独指定软件的阶段会立即跟随默认软件。本章提示词为空时沿用默认值，保存或执行阶段后固定。
      </small>
      <button className="primary" onClick={submit}>
        <Check />
        {saving ? "保存中…" : "保存偏好"}
      </button>
    </Modal>
  );
}
type Naming = { space: string; chapter: string };
type Removal = Naming & { recent?: string };

function App() {
  const [s, set] = useState<Settings>();
  const [loading, setLoading] = useState(true);
  const [spaces, listSpaces] = useState<Workspace[]>([]);
  const [selected, select] = useState("");
  const [v, open] = useState<View>();
  const [config, show] = useState<number | null>(null);
  const [text, edit] = useState("");
  const [title, name] = useState("");
  const [error, notify] = useState("");
  const [busy, lock] = useState(false);
  const [naming, setNaming] = useState<Naming>();
  const [input, setInput] = useState("");
  const [removing, selectRemoval] = useState<Removal>();
  const [trash, setTrash] = useState(false);
  const [stageDirty, setStageDirty] = useState(false);
  const [configDirty, setConfigDirty] = useState(false);
  const unsaved = !!(
    text ||
    title ||
    (v && stageDirty) ||
    (config !== null && configDirty)
  );
  useEffect(() => {
    void api.SetUnsaved(unsaved);
  }, [unsaved]);
  const recent = (s?.Recent ?? []).flatMap((path) => {
    const [space, chapter] = path.split(/[\\/]/).slice(-2);
    return spaces.some((w) => w.Name === space && w.Chapters.includes(chapter))
      ? [{ space, chapter, recent: path }]
      : [];
  });
  const active =
    spaces.find((w) => w.Name === selected) ??
    spaces.find((w) => w.Name === recent[0]?.space) ??
    spaces[0];
  const missing =
    s?.Defaults.findIndex(
      (step, i) =>
        i > 0 && (!step.Prompt.trim() || (i === 6 && !step.ViewsPrompt.trim())),
    ) ?? -1;
  const modal = !!(naming || removing || config !== null);
  async function reload() {
    setLoading(true);
    try {
      const settings = await api.Settings();
      set(settings);
      listSpaces(await api.Library());
    } catch (err) {
      listSpaces([]);
      throw err;
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    const handle = (event: PromiseRejectionEvent) =>
      notify(String(event.reason));
    window.addEventListener("unhandledrejection", handle);
    void reload();
    return () => window.removeEventListener("unhandledrejection", handle);
  }, []);
  async function run(action: () => Promise<void>) {
    if (busy) return;
    lock(true);
    notify("");
    try {
      await action();
    } catch (err) {
      notify(String(err));
    } finally {
      lock(false);
    }
  }
  function closeConfig() {
    setConfigDirty(false);
    show(null);
  }
  async function apply(next: Settings) {
    await api.Configure(next);
    set(await api.Settings());
    closeConfig();
  }
  async function resetSettings() {
    if (
      !(await ask(
        "损坏的配置将备份在原位置。重置后请重新选择创作目录，章节文件不受影响。",
        "备份并重置",
      ))
    )
      return;
    await api.ResetBrokenSettings();
    await reload();
  }
  async function pick() {
    const path = await api.Folder();
    if (!path || path === s?.Root) return;
    if (
      s?.Root &&
      !(await ask("切换创作目录？原文件会保留在原位置，最近记录将清空。"))
    )
      return;
    await api.SetRoot(path);
    select("");
    await reload();
  }
  function beginNaming(space = "", chapter = "") {
    setNaming({ space, chapter });
    setInput(chapter || space);
  }
  function submitName(event: React.FormEvent) {
    event.preventDefault();
    void run(saveName);
  }
  async function saveName() {
    if (!naming || !s) return;
    const next = input.trim();
    if (
      naming.space &&
      next !== (naming.chapter || naming.space) &&
      active?.Chapters.length &&
      !(await ask(
        "重命名会改变章节路径。请确认外部任务已经结束。",
        "继续重命名",
      ))
    )
      return;
    await api.NameFolder(s.Root, naming.space, naming.chapter, next);
    setNaming(undefined);
    select(naming.chapter ? naming.space : next);
    await reload();
  }
  async function enter(space: string, chapter: string, source = "") {
    if (!s) return;
    const next = await api.Open(s.Root, space, chapter, source);
    select(space);
    open(next);
    if (source) {
      edit("");
      name("");
    }
  }
  async function home() {
    await api.CloseProject();
    setStageDirty(false);
    open(undefined);
    await reload();
  }
  function askRemoval(item: Removal) {
    selectRemoval(item);
    setTrash(!item.recent);
  }
  async function remove() {
    if (!removing || !s || !active) return;
    select(active.Name);
    if (!removing.chapter) {
      await api.TrashWorkspace(s.Root, removing.space, active.Chapters);
      select("");
    } else if (trash)
      await api.TrashChapter(s.Root, removing.space, removing.chapter);
    else if (removing.recent) await api.RemoveRecent(removing.recent);
    selectRemoval(undefined);
    await reload();
  }
  const drafting = !!(text || title);
  const removingSpace = removing && !removing.chapter;
  const separator = s?.Root.includes("\\") ? "\\" : "/";
  const removalPath =
    removing && s
      ? [s.Root.replace(/[\\/]$/, ""), removing.space, removing.chapter]
          .filter(Boolean)
          .join(separator)
      : "";
  const removalTitle = removingSpace
    ? "删除工作区"
    : removing?.recent
      ? "移除最近记录"
      : "删除章节";
  const removalMessage = removingSpace
    ? "整个工作区文件夹将移入回收站，包括全部章节、导出文件和章节内的其他文件。工作区顶层有额外文件时会停止删除。请先确认外部任务已结束。"
    : trash
      ? "整个章节文件夹将移入回收站，包括原文、阶段产物和导出文件。"
      : "章节仍保留在工作区中。";
  const namingTitle = naming?.chapter
    ? "重命名章节"
    : naming?.space
      ? "重命名工作区"
      : "新建工作区";
  const chapters =
    active?.Chapters.slice().sort((a, b) =>
      a.localeCompare(b, "zh-CN", { numeric: true }),
    ) ?? [];
  return (
    <>
      <header inert={modal || busy}>
        <Brand />
        {v && (
          <>
            <ChevronRight />
            <b>{selected}</b>
            <ChevronRight />
            <b>{v.Name}</b>
          </>
        )}
        <div className="spacer" />
        {v && (
          <button title="打开章节文件夹" onClick={() => api.Reveal()}>
            <FolderOpen />
          </button>
        )}
        {s?.Root && (
          <button onClick={() => show(0)}>
            <Settings2 />
            偏好设置
          </button>
        )}
      </header>
      {s && v ? (
        <Studio
          key={v.Dir}
          initial={v}
          settings={s}
          home={() => run(home)}
          notice={notify}
          configurePrompt={show}
          onDirty={setStageDirty}
        />
      ) : (
        <main className="home library" inert={modal || busy}>
          {s?.Root && (
            <aside>
              <div className="row">
                <h3>工作区</h3>
                <button
                  title="新建工作区"
                  disabled={drafting}
                  onClick={() => beginNaming()}
                >
                  <Plus />
                </button>
              </div>
              {spaces.map((w) => (
                <button
                  key={w.Name}
                  className={active === w ? "active" : ""}
                  disabled={drafting && active !== w}
                  onClick={() => select(w.Name)}
                >
                  <BookOpen />
                  <span>{w.Name}</span>
                  <small>{w.Chapters.length}</small>
                </button>
              ))}
              {drafting && (
                <small>请先创建章节或清空输入，再切换工作区。</small>
              )}
              {!!recent.length && (
                <div className="row">
                  <h4>
                    <Clock3 /> 最近打开
                  </h4>
                </div>
              )}
              {recent.slice(0, 4).map((item) => (
                <div className="line shortcut" key={item.recent}>
                  <button
                    disabled={drafting}
                    onClick={() => run(() => enter(item.space, item.chapter))}
                  >
                    <span>
                      {item.chapter}
                      <small>{item.space}</small>
                    </span>
                  </button>
                  <button title="移除最近记录" onClick={() => askRemoval(item)}>
                    <X />
                  </button>
                </div>
              ))}
              <div className="spacer" />
              <button
                className="root-picker"
                disabled={drafting}
                title={s.Root}
                onClick={() => run(pick)}
              >
                <FolderOpen />
                <span>
                  更换创作目录<small>{s.Root}</small>
                </span>
              </button>
            </aside>
          )}
          <div className="shelf" key={active?.Name}>
            {!loading && !s && (
              <section className="hero">
                <h2>无法读取偏好设置</h2>
                <p>{error}</p>
                <button disabled={busy} onClick={() => run(reload)}>
                  重新读取
                </button>
                <button disabled={busy} onClick={() => run(resetSettings)}>
                  备份并重置损坏的配置
                </button>
              </section>
            )}
            {s && !loading && !active && (
              <div className="hero">
                <div className="orb">
                  <Film />
                </div>
                <small>DIRECTOR STUDIO</small>
                <h1>{s.Root ? "为小说创建工作区" : "选择创作目录"}</h1>
                <p>
                  {s.Root
                    ? "一部小说一个工作区。每章都有独立的原文、剧本、图片和分镜。"
                    : "所有工作区、章节和导出文件都会保存在这里。之后可在首页更换目录。"}
                </p>
                <button
                  className="primary"
                  onClick={() => (s.Root ? beginNaming() : run(pick))}
                >
                  <FolderPlus />
                  {s.Root ? "新建工作区" : "选择文件夹"}
                </button>
              </div>
            )}
            {active && (
              <div className="wrap">
                <div className="line book-title">
                  <h1>{active.Name}</h1>
                  <button
                    title="重命名工作区"
                    onClick={() => beginNaming(active.Name)}
                  >
                    <Pencil />
                  </button>
                  <button
                    className="remove-recent"
                    title="删除工作区"
                    aria-label="删除工作区"
                    disabled={drafting}
                    onClick={() =>
                      askRemoval({ space: active.Name, chapter: "" })
                    }
                  >
                    <Trash2 />
                  </button>
                </div>
                {missing > 0 && (
                  <section className="prompt-guide row">
                    <Sparkles />
                    <div className="spacer">
                      <h3>设置「{labels[missing]}」的默认提示词</h3>
                      <p>各章自动沿用，也可以进入章节后单独填写。</p>
                    </div>
                    <button onClick={() => show(missing)}>
                      配置提示词
                      <ChevronRight />
                    </button>
                  </section>
                )}
                <section className="composer">
                  <textarea
                    aria-label="小说原文"
                    placeholder="粘贴新一章的原文…"
                    value={text}
                    onChange={(e) => edit(e.target.value)}
                  />
                  <div className="row bottom">
                    <div className="line">
                      <FileText />
                      <input
                        aria-label="章节名称"
                        placeholder={"章节名称 · 默认" + active.Next}
                        value={title}
                        onChange={(e) => name(e.target.value)}
                      />
                    </div>
                    <small>{text.length.toLocaleString()} 字</small>
                    <button
                      className="primary"
                      disabled={!text.trim()}
                      onClick={() =>
                        run(() =>
                          enter(active.Name, title.trim() || active.Next, text),
                        )
                      }
                    >
                      创建章节
                      <ArrowUpRight />
                    </button>
                  </div>
                </section>
                <div className="row recent">
                  <h3>
                    全部章节 <small>{chapters.length}</small>
                  </h3>
                </div>
                {!chapters.length && (
                  <p className="empty">粘贴原文，创建第一章</p>
                )}
                {chapters.map((chapter) => (
                  <div className="line recent-item" key={chapter}>
                    <button
                      className="entry"
                      disabled={drafting}
                      onClick={() => run(() => enter(active.Name, chapter))}
                    >
                      <Film />
                      <b>{chapter}</b>
                      <div className="spacer" />
                      <ChevronRight />
                    </button>
                    <button
                      title="重命名章节"
                      onClick={() => beginNaming(active.Name, chapter)}
                    >
                      <Pencil />
                    </button>
                    <button
                      className="remove-recent"
                      title="删除章节"
                      onClick={() =>
                        askRemoval({ space: active.Name, chapter })
                      }
                    >
                      <Trash2 />
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </main>
      )}
      {naming && (
        <Modal title={namingTitle} close={() => !busy && setNaming(undefined)}>
          <form className="folder-form" onSubmit={submitName}>
            <input
              autoFocus
              aria-label={namingTitle}
              placeholder={naming.chapter ? "输入章节名称" : "输入小说名称"}
              value={input}
              onChange={(e) => setInput(e.target.value)}
            />
            <p>
              {naming.space
                ? "将同步重命名文件夹。请先等待外部任务完成，已发出的任务仍使用旧路径。"
                : "将在创作目录下新建同名文件夹。"}
            </p>
            <button className="primary" disabled={busy || !input.trim()}>
              {naming.space ? "保存名称" : "创建工作区"}
            </button>
          </form>
        </Modal>
      )}
      {removing && (
        <Modal
          title={removalTitle}
          close={() => !busy && selectRemoval(undefined)}
        >
          <p>
            {removing.space}
            {removingSpace
              ? " · " + chapters.length + " 章"
              : " / " + removing.chapter}
          </p>
          {trash && <small>{removalPath}</small>}
          {removing.recent && (
            <label className="line trash-option">
              <input
                type="checkbox"
                checked={trash}
                onChange={(e) => setTrash(e.target.checked)}
              />
              同时删除章节文件
            </label>
          )}
          <p className={trash ? "trash-warning" : ""}>{removalMessage}</p>
          <div className="line">
            <div className="spacer" />
            <button
              autoFocus
              disabled={busy}
              onClick={() => selectRemoval(undefined)}
            >
              取消
            </button>
            <button
              className={trash ? "trash-confirm" : "primary"}
              disabled={busy}
              onClick={() => run(remove)}
            >
              {trash ? "移入回收站" : "仅移除记录"}
            </button>
          </div>
        </Modal>
      )}
      {s && config !== null && (
        <Config
          initialStage={config}
          settings={s}
          close={closeConfig}
          onDirty={setConfigDirty}
          apply={apply}
        />
      )}
      {error && (
        <button className="notice" onClick={() => notify("")}>
          {error}
          <X />
        </button>
      )}
    </>
  );
}
// Wails leaves the native context menu enabled in development.
document.oncontextmenu = (event) => event.preventDefault();

createRoot(document.getElementById("root")!).render(<App />);

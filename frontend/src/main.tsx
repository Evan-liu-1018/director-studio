import { Modal } from "./Modal";

import { useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  Aperture,
  ArrowUpRight,
  Clock3,
  FolderOpen,
  Settings2,
  X,
  Plus,
  Film,
  ChevronRight,
  FileText,
  Check,
} from "lucide-react";
import { api, labels, num, type Settings, type View } from "./model";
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
function Config({
  settings,
  close,
  apply,
}: {
  settings: Settings;
  close: () => void;
  apply: (s: Settings) => void;
}) {
  const [form, set] = useState(settings),
    [index, select] = useState(1),
    [app, name] = useState("");
  const step = form.Defaults[index];
  function patch(field: string, value: string) {
    const Defaults = form.Defaults.map((s, i) =>
      i === index ? { ...s, [field]: value } : s,
    );
    set({ ...form, Defaults });
  }
  async function add() {
    const id = app.trim();
    if (!id || id === "Codex") return;
    const path = await api.SelectApp();
    if (path) {
      set({ ...form, Apps: { ...form.Apps, [id]: path } });
      name("");
    }
  }
  function remove(id: string) {
    const Apps = { ...form.Apps };
    delete Apps[id];
    const Defaults = form.Defaults.map((s) =>
      s.App === id ? { ...s, App: "Codex" } : s,
    );
    set({ ...form, Apps, Defaults });
  }
  const apps = ["Codex", ...Object.keys(form.Apps)];
  return (
    <Modal title="创作偏好" close={close}>
      <h4>本机软件</h4>
      <div className="row">
        <b>Codex</b>
        <small>内置 · 打开工作目录并预填任务</small>
      </div>
      {Object.entries(form.Apps).map(([id, p]) => (
        <div className="row" key={id}>
          <b>{id}</b>
          <small>{p}</small>
          <button onClick={() => remove(id)}>移除</button>
        </div>
      ))}
      <div className="line">
        <input
          placeholder="豆包、WorkBuddy 或其他应用名称"
          value={app}
          onChange={(e) => name(e.target.value)}
        />
        <button onClick={add}>
          <Plus />
          选择应用
        </button>
      </div>
      <h4>新工作流默认值</h4>
      <div className="line">
        <select value={index} onChange={(e) => select(+e.target.value)}>
          {labels.slice(1).map((x, j) => (
            <option value={j + 1} key={x}>
              {num(j + 1)} · {x}
            </option>
          ))}
        </select>
        <select value={step.App} onChange={(e) => patch("App", e.target.value)}>
          {apps.map((x) => (
            <option key={x}>{x}</option>
          ))}
        </select>
      </div>
      <textarea
        rows={7}
        placeholder="填写此阶段的创作提示词。留空时需在工作流中补充。"
        value={step.Prompt}
        onChange={(e) => patch("Prompt", e.target.value)}
      />
      <button className="primary" onClick={() => apply(form)}>
        <Check />
        保存偏好
      </button>
    </Modal>
  );
}
function App() {
  const [s, set] = useState<Settings>(),
    [v, open] = useState<View>(),
    [config, show] = useState(false);
  const [text, edit] = useState(""),
    [path, folder] = useState(""),
    [title, name] = useState(""),
    [error, notify] = useState(""),
    [busy, lock] = useState(false);
  useEffect(() => {
    const handle = (ev: PromiseRejectionEvent) => {
      notify(String(ev.reason));
      lock(false);
    };
    window.addEventListener("unhandledrejection", handle);
    api.Settings().then(set);
    return () => window.removeEventListener("unhandledrejection", handle);
  }, []);
  async function enter(p?: string) {
    const dir = p ?? (await api.Folder());
    if (!dir) return;
    lock(true);
    try {
      open(await api.Open(dir, "", ""));
    } finally {
      lock(false);
    }
  }
  async function create() {
    lock(true);
    try {
      const label = title.trim() || path.split(/[\\/]/).pop() || "Untitled";
      open(await api.Open(path, label, text));
      edit("");
      folder("");
      name("");
    } finally {
      lock(false);
    }
  }
  async function home() {
    await api.CloseProject();
    set(await api.Settings());
    open(undefined);
  }
  async function apply(next: Settings) {
    await api.Configure(next);
    set(next);
    show(false);
  }
  async function pick() {
    const dir = await api.Folder();
    if (dir) folder(dir);
  }
  const recent = s?.Recent ?? [];
  return (
    <>
      <header>
        <Brand />
        {v && (
          <>
            <ChevronRight />
            <b>{v.Name}</b>
          </>
        )}
        <div className="spacer" />
        <small className="online">本地工作空间</small>
        {v && (
          <button title="在文件管理器中打开" onClick={() => api.Reveal()}>
            <FolderOpen />
          </button>
        )}
        <button onClick={() => show(true)}>
          <Settings2 />
          偏好设置
        </button>
      </header>
      {s && v ? (
        <Studio
          key={v.Dir}
          initial={v}
          settings={s}
          home={home}
          notice={notify}
        />
      ) : (
        <main className="home">
          <div className="wrap">
            <div className="hero">
              <div className="orb">
                <Film size={26} />
              </div>
              <small>DIRECTOR STUDIO　/　01 — 09</small>
              <h1>从一章小说，开始创作</h1>
              <p>粘贴原文，逐步完成剧本、视觉资源与分镜提示词。</p>
            </div>
            <section className="composer">
              <textarea
                aria-label="小说原文"
                placeholder="把这一章的文字粘贴到这里…"
                value={text}
                onChange={(e) => edit(e.target.value)}
              />
              <div className="row">
                <div className="line">
                  <FileText />
                  <input
                    placeholder="章节名称（默认使用文件夹名）"
                    value={title}
                    onChange={(e) => name(e.target.value)}
                  />
                </div>
                <small>{text.length.toLocaleString()} 字</small>
              </div>
              <div className="row bottom">
                <button className="path" title={path} onClick={pick}>
                  <FolderOpen />
                  <span>{path || "选择空文件夹"}</span>
                </button>
                <button
                  className="primary"
                  disabled={!s || !path || !text.trim() || busy}
                  onClick={create}
                >
                  开始创作
                  <ArrowUpRight />
                </button>
              </div>
            </section>
            <div className="row recent">
              <h3>
                <Clock3 />
                最近工作流
              </h3>
              <button onClick={() => enter()}>
                <FolderOpen />
                打开已有工作流
              </button>
            </div>
            {!recent.length && (
              <p className="empty">在这里继续编辑保存在本机的章节</p>
            )}
            {recent.map((p) => (
              <button
                className="entry"
                key={p}
                onClick={() => enter(p)}
                disabled={busy}
              >
                <Film />
                <b>{p.split(/[\\/]/).pop()}</b>
                <small>{p}</small>
                <ChevronRight />
              </button>
            ))}
          </div>
        </main>
      )}
      {s && config && (
        <Config settings={s} close={() => show(false)} apply={apply} />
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
createRoot(document.getElementById("root")!).render(<App />);

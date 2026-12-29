import { useState, useEffect, useRef } from "react";
import {
  ArrowLeft,
  Check,
  Lock,
  Copy,
  RefreshCw,
  FolderInput,
  Save,
  Sparkles,
  ArrowUpRight,
  Download,
  Eye,
  ChevronRight,
  Clapperboard,
} from "lucide-react";
import {
  api,
  labels,
  num,
  resources,
  task,
  type Asset,
  type Settings,
  type View,
} from "./model";
import { Modal } from "./Modal";
import { Editor } from "./Editor";
type Props = {
  initial: View;
  settings: Settings;
  home: () => void;
  notice: (s: string) => void;
};
export function Studio({ initial, settings, home, notice }: Props) {
  const [v, set] = useState(initial),
    [i, select] = useState(Math.min(initial.Ready, 9));
  const [step, patch] = useState(v.Steps[i]),
    [draft, edit] = useState(v.Text[i]),
    [raw, mode] = useState(false);
  const [busy, lock] = useState(false),
    [conflict, warn] = useState(false),
    [preview, peek] = useState(false);
  const [catalog, source] = useState<{ dir: string; items: Asset[] }>();
  const serial = useRef(0);
  const image = i >= 6 && i <= 8,
    extract = i >= 3 && i <= 5;
  const dirty =
    step.Prompt !== v.Steps[i].Prompt ||
    step.App !== v.Steps[i].App ||
    draft !== v.Text[i];
  const locked = i > v.Ready || (i > 0 && !step.Prompt.trim());
  const apps = Array.from(
    new Set(["Codex", ...Object.keys(settings.Apps), step.App]),
  );
  const taskText = task(v, i, step);
  function load(next: View, j = i) {
    serial.current++;
    set(next);
    select(j);
    patch(next.Steps[j]);
    edit(next.Text[j]);
    warn(false);
    mode(false);
  }
  useEffect(() => {
    const off = window.runtime.EventsOn("updated", async (path) => {
      if (path !== v.Dir || busy) return;
      const request = ++serial.current;
      const next = await api.Refresh();
      if (request !== serial.current) return;
      if (dirty && next.Hashes[i] !== v.Hashes[i]) {
        warn(true);
        return;
      }
      if (dirty) set(next);
      else load(next);
    });
    return () => {
      serial.current++;
      off();
    };
  }, [v, i, dirty, busy]);
  function canLeave() {
    return !dirty || window.confirm("放弃尚未保存的修改？");
  }
  async function move(j: number) {
    if (busy || !canLeave()) return;
    if (j < 0) {
      home();
      return;
    }
    load(await api.Refresh(), j);
  }
  async function run(fn: () => Promise<void>) {
    if (busy) return;
    serial.current++;
    lock(true);
    try {
      await fn();
    } finally {
      lock(false);
    }
  }
  async function save(action: string, target = "") {
    const value = image && action === "confirm" ? "[]" : draft;
    const next = await api.Save(v, i, value, step, action);
    load(next, action === "confirm" ? Math.min(i + 1, 9) : i);
    if (action === "launch") {
      await api.Launch(
        i,
        task(next, i, next.Steps[i], target),
        next.Hashes[i],
        target,
      );
      notice(
        step.App === "Codex"
          ? "已请求打开 Codex，请检查任务后发送"
          : "已复制任务，请在目标软件中粘贴并发送",
      );
    }
  }
  async function importFrom() {
    const dir = await api.Folder();
    if (!dir || dir === v.Dir) return;
    const items = await api.Catalog(dir, i);
    source({ dir, items: items || [] });
  }
  async function adopt(id: string) {
    if (!catalog) return;
    await api.ImportAsset(catalog.dir, i, id, v.Hashes[i]);
    source(undefined);
    load(await api.Refresh());
  }
  async function upload(p: string) {
    await api.Upload(p);
    load(await api.Refresh());
  }
  async function copy(t: string) {
    await api.Copy(t);
    notice("已复制到剪贴板");
  }
  async function exportFiles() {
    const dest = await api.Export();
    notice("已导出至 " + dest);
    await api.Reveal();
  }
  const done = Math.max(0, v.Ready - 1);
  const images = image ? resources(v, i - 3) : [];
  const missing = images.filter((a) => !v.Images[a.path]).length;
  const allow = !busy && !locked && !conflict;
  const state = conflict
    ? "外部文件已变更"
    : dirty
      ? "尚未保存"
      : i < v.Ready
        ? "已确认"
        : i > v.Ready
          ? "等待前序确认"
          : locked
            ? "缺少提示词"
            : draft || (image && !missing)
              ? "待审核"
              : "等待结果";
  const nextLabel = i === 9 ? "确认分镜" : "确认并继续";
  return (
    <main className="studio">
      <aside>
        <button onClick={() => move(-1)}>
          <ArrowLeft />
          全部工作流
        </button>
        <div className="row">
          <h4>章节进度</h4>
          <small>{done} / 9</small>
        </div>
        <progress value={done} max={9} />
        {labels.map((x, j) => (
          <button
            className={"nav " + (i === j ? "active" : "")}
            key={x}
            disabled={busy}
            onClick={() => move(j)}
          >
            <span>{num(j)}</span>
            {x}
            <div className="spacer" />
            {j < v.Ready ? (
              <Check className="ok" />
            ) : j > v.Ready ? (
              <Lock />
            ) : (
              <div className="dot" />
            )}
          </button>
        ))}
        <div className="spacer" />
        <small className="dir" title={v.Dir}>
          {v.Dir}
        </small>
      </aside>
      <section className="center">
        <div className="row toolbar">
          <h2>{labels[i]}</h2>
          <small className="state">{state}</small>
          <div className="spacer" />
          {extract && (
            <button
              title="请先保存编辑"
              disabled={dirty || !allow}
              onClick={() => run(importFrom)}
            >
              <FolderInput />
              导入
            </button>
          )}
          {(extract || i === 9) && (
            <button onClick={() => mode(!raw)}>{raw ? "卡片" : "JSON"}</button>
          )}
          <button
            title="从磁盘重新读取"
            disabled={busy}
            onClick={() => move(i)}
          >
            <RefreshCw />
          </button>
        </div>
        <div className="work" key={i}>
          <Editor
            v={v}
            i={i}
            draft={draft}
            edit={edit}
            raw={raw}
            generate={(p) => run(() => save("launch", p))}
            upload={(p) => run(() => upload(p))}
            disabled={!allow}
            dirty={dirty}
            copy={copy}
          />
        </div>
        <footer>
          <small>{image ? "还需 " + missing + " 张图片" : v.Files[i]}</small>
          <div className="spacer" />
          {conflict ? (
            <button onClick={() => copy(draft)}>复制草稿后刷新</button>
          ) : (
            <>
              {!image && (
                <button
                  disabled={!allow || !dirty}
                  onClick={() => run(() => save("draft"))}
                >
                  <Save />
                  保存草稿
                </button>
              )}
              {i === 9 && v.Ready === 10 && !dirty ? (
                <button
                  className="primary"
                  onClick={() => run(exportFiles)}
                  disabled={busy}
                >
                  <Download />
                  导出分镜包
                </button>
              ) : (
                <button
                  className="primary"
                  disabled={!allow || missing > 0}
                  onClick={() => run(() => save("confirm"))}
                >
                  {nextLabel}
                  <ChevronRight />
                </button>
              )}
            </>
          )}
        </footer>
      </section>
      <aside className="inspector">
        {i === 0 ? (
          <>
            <Clapperboard />
            <h3>章节原文</h3>
            <p>原文修改后需要重新确认下游结果。文件保留在当前章节目录内。</p>
          </>
        ) : (
          <>
            <h3>
              <Sparkles />
              AI 创作
            </h3>
            <label>执行软件</label>
            <select
              value={step.App}
              disabled={busy}
              onChange={(e) => patch({ ...step, App: e.target.value })}
            >
              {apps.map((a) => (
                <option key={a}>{a}</option>
              ))}
            </select>
            <small>
              {step.App === "Codex"
                ? "新建对话并预填任务，发送前可修改。"
                : "复制完整文案并打开应用，请手动粘贴。"}
            </small>
            <div className="row">
              <label>创作提示词</label>
              <button
                disabled={busy}
                onClick={() =>
                  patch({ ...step, Prompt: settings.Defaults[i].Prompt })
                }
              >
                使用默认
              </button>
            </div>
            <textarea
              className="prompt"
              disabled={busy}
              value={step.Prompt}
              onChange={(e) => patch({ ...step, Prompt: e.target.value })}
              placeholder="必填 · 输入创作规则，工作台将自动补全输入资料和输出格式。"
            />
            <button
              disabled={busy || conflict || draft !== v.Text[i]}
              onClick={() => run(() => save("config"))}
            >
              <Save />
              保存阶段配置
            </button>
            <label>任务与输出</label>
            <small>
              {image ? v.Files[i].split("/")[0] + "/ · PNG" : v.Files[i]}
            </small>
            <div className="line">
              <button onClick={() => peek(true)}>
                <Eye />
                预览任务
              </button>
              <button disabled={!allow} onClick={() => copy(taskText)}>
                <Copy />
                复制
              </button>
            </div>
            <button
              className="primary"
              disabled={!allow || (dirty && draft !== v.Text[i])}
              onClick={() => run(() => save("launch"))}
            >
              {step.App === "Codex"
                ? "在 Codex 中打开"
                : "复制并打开 " + step.App}
              <ArrowUpRight />
            </button>
          </>
        )}
      </aside>
      {preview && (
        <Modal title="完整任务" close={() => peek(false)}>
          <pre>{taskText}</pre>
        </Modal>
      )}
      {catalog && (
        <Modal title="从其他工作流复制资源" close={() => source(undefined)}>
          <p>作为新资源加入，原有条目保留。请删除不需要的重复项。</p>
          {!catalog.items.length && <p>未找到可导入的资源</p>}
          {catalog.items.map((x) => (
            <button
              className="entry"
              key={x.id}
              onClick={() => run(() => adopt(x.id))}
            >
              <b>{x.name}</b>
              <small>{x.description}</small>
              <FolderInput />
            </button>
          ))}
        </Modal>
      )}
    </main>
  );
}

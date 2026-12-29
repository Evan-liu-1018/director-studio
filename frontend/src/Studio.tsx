import { useState, useEffect, useRef, useMemo } from "react";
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
  applicationNames,
  labels,
  list,
  type Shot,
  num,
  promptExamples,
  resources,
  task,
  type Asset,
  type Recovery,
  type Settings,
  type View,
} from "./model";
import { Dropdown } from "./Dropdown";
import { Modal, ask } from "./Modal";
import { Editor } from "./Editor";
type Props = {
  initial: View;
  onDirty: (dirty: boolean) => void;
  settings: Settings;
  home: () => Promise<void>;
  notice: (s: string) => void;
  configurePrompt: (stage: number) => void;
};
export function Studio({
  initial,
  onDirty,
  settings,
  home,
  notice,
  configurePrompt,
}: Props) {
  const [v, set] = useState(initial),
    [i, select] = useState(Math.min(initial.Ready, 9));
  const [edits, patch] = useState<{ Prompt?: string; appOverride?: string }>(
      {},
    ),
    [draft, edit] = useState(v.Text[i]),
    [raw, mode] = useState(false);
  const [busy, lock] = useState(false),
    [conflict, warn] = useState(false),
    [preview, peek] = useState(false);
  const [catalog, source] = useState<{ dir: string; items: Asset[] }>();
  const serial = useRef(0);
  const image = i >= 6 && i <= 8,
    extract = i >= 3 && i <= 5;
  const promptField = useRef<HTMLTextAreaElement>(null);
  const saved = v.Steps[i];
  const defaultPrompt = i > 0 ? settings.Defaults[i].Prompt.trim() : "";
  const baseline = saved.Prompt.trim() ? saved.Prompt : defaultPrompt;
  const savedOverride = saved.AppOverride ? saved.App : "";
  const appOverride = edits.appOverride ?? savedOverride;
  const step = {
    ...saved,
    Prompt: edits.Prompt ?? baseline,
    App: appOverride || settings.Defaults[i].App || "Codex",
    AppOverride: !!appOverride,
  };
  const appPath =
    settings.Apps[step.App] || settings.Detected?.[step.App] || "";
  const doubao = !!appPath && appPath === settings.DoubaoPrefillPath;
  const launchLabel =
    step.App === "Codex" || doubao
      ? "在 " + step.App + " 中打开"
      : "复制并打开 " + step.App;
  const launchHint =
    step.App === "Codex"
      ? "尝试新建对话并预填指令，确认后手动发送。"
      : doubao
        ? "尝试新建对话并预填。若输入框为空，请粘贴已复制的任务。"
        : "复制完整任务并打开应用，请在新对话中粘贴。";
  const draftChanged = draft !== v.Text[i];
  const dirty =
    step.Prompt !== baseline || appOverride !== savedOverride || draftChanged;
  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);
  const images = image ? resources(v, i - 3) : [];
  const skipImage = image && !images.length && i <= v.Ready;
  const needsPrompt = i > 0 && !skipImage && !step.Prompt.trim();
  const restore = v.Restore[v.Files[i]];
  const originalHash = useRef("");
  const [recovery, setRecovery] = useState(initial.Recovery);
  const writes = useRef(Promise.resolve());
  const hadDraft = useRef(!!initial.Recovery);
  function queueRecovery(value: Recovery) {
    writes.current = writes.current
      .catch(() => {})
      .then(() => api.UpdateRecovery(v.Dir, value));
    return writes.current;
  }
  async function clearRecovery() {
    if (!hadDraft.current) return;
    await queueRecovery({
      Stage: -1,
      Hash: "",
      Draft: null,
      Prompt: null,
      AppOverride: null,
    });
    hadDraft.current = false;
  }
  useEffect(() => {
    if (recovery || busy) return;
    if (!dirty) {
      void clearRecovery();
      return;
    }
    const timer = setTimeout(() => {
      hadDraft.current = true;
      void queueRecovery({
        Stage: i,
        Hash: originalHash.current || v.Hashes[i],
        Draft: draftChanged ? draft : null,
        Prompt: edits.Prompt ?? null,
        AppOverride: edits.appOverride ?? null,
      }).catch(() => notice("自动保存失败，请手动保存草稿"));
    }, 2000);
    return () => clearTimeout(timer);
  }, [recovery, busy, dirty, i, v.Hashes[i], draft, edits]);
  function resume() {
    if (!recovery) return;
    const j = recovery.Stage;
    load(v, j);
    if (recovery.Draft !== null) {
      edit(recovery.Draft);
      if (recovery.Draft !== v.Text[j] && recovery.Hash !== v.Hashes[j]) {
        originalHash.current = recovery.Hash;
        warn(true);
      }
    }
    patch({
      Prompt: recovery.Prompt ?? undefined,
      appOverride: recovery.AppOverride ?? undefined,
    });
    setRecovery(null);
  }
  async function discard() {
    if (!(await ask("放弃未保存的恢复草稿？", "放弃草稿"))) return;
    await run(async () => {
      await clearRecovery();
      setRecovery(null);
    });
  }
  const [includeTasks, setIncludeTasks] = useState(false);
  const [history, setHistory] = useState<{ Count: number; Bytes: number }>();
  async function showHistory(tasks: boolean) {
    const result = await api.ChapterHistory(v.Dir, false, tasks);
    setIncludeTasks(tasks);
    setHistory(result);
  }
  async function clean() {
    if (
      !history ||
      !(await ask(
        "将永久清理本章所选历史文件，无法撤销。请确认外部任务已结束。",
        "清理文件",
      ))
    )
      return;
    const result = await api.ChapterHistory(v.Dir, true, includeTasks);
    setHistory(undefined);
    notice("已清理 " + result.Count + " 个历史文件");
  }
  async function restoreCatalog() {
    if (
      !(await ask(
        "将上次确认的清单放入编辑区。保存后才会替换磁盘文件，原文件将备份到历史目录。",
        "载入清单",
      ))
    )
      return;
    edit(restore);
  }
  const inherited =
    !saved.Prompt.trim() && !!defaultPrompt && edits.Prompt === undefined;
  const locked = i > v.Ready || needsPrompt;
  function focusPrompt() {
    promptField.current?.focus();
    promptField.current?.scrollIntoView({ block: "nearest" });
  }
  async function applyDefaultPrompt() {
    if (
      !needsPrompt &&
      step.Prompt.trim() !== defaultPrompt &&
      !(await ask("用默认提示词替换本阶段的内容？"))
    )
      return;
    patch({ ...edits, Prompt: defaultPrompt });
    focusPrompt();
  }
  const defaultAction =
    defaultPrompt && !inherited ? applyDefaultPrompt : () => configurePrompt(i);
  const defaultButton = (
    <button disabled={busy} onClick={defaultAction}>
      {inherited ? "编辑默认" : defaultPrompt ? "使用默认" : "设置默认"}
    </button>
  );
  const apps = applicationNames(settings, step.App);
  const taskText = useMemo(
    () => task(v, i, step),
    [v, i, step.Prompt, step.App],
  );
  function load(next: View, j = i) {
    originalHash.current = "";
    serial.current++;
    set(next);
    select(j);
    patch({});
    edit(next.Text[j]);
    warn(false);
    mode(false);
  }
  const pendingRefresh = useRef(false);
  useEffect(() => {
    async function refresh() {
      pendingRefresh.current = true;
      if (busy) return;
      const request = ++serial.current;
      const next = await api.Refresh();
      if (request !== serial.current) return;
      pendingRefresh.current = false;
      if (
        draftChanged &&
        next.Hashes[i] !== (originalHash.current || v.Hashes[i])
      ) {
        warn(true);
        return;
      }
      if (!draftChanged) edit(next.Text[i]);
      warn(false);
      set(next);
    }
    if (pendingRefresh.current) void refresh();
    const off = window.runtime.EventsOn("updated", (path) => {
      if (path === v.Dir) void refresh();
    });
    return () => {
      serial.current++;
      off();
    };
  }, [v, i, draftChanged, busy]);

  async function resolveConflict() {
    await api.Copy(draft);
    const next = await api.Refresh();
    originalHash.current = "";
    set(next);
    edit(next.Text[i]);
    warn(false);
    notice("草稿已复制，已加载磁盘内容。本章配置修改已保留。");
  }
  async function move(j: number) {
    if (busy || (dirty && !(await ask("放弃尚未保存的修改？", "放弃修改"))))
      return;
    if (j < 0) {
      await run(async () => {
        await clearRecovery();
        await home();
      });
      return;
    }
    await run(async () => {
      const next = await api.Refresh();
      await clearRecovery();
      load(next, j);
    });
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
  async function confirmShots() {
    const shots = list<Shot>(draft) ?? [];
    const missing = shots.filter(
      (shot) => typeof shot.prompt === "string" && !shot.prompt.includes("@{"),
    );
    if (!missing.length) return true;
    const ids = missing
      .slice(0, 5)
      .map((shot) => shot.id)
      .join("、");
    return ask(
      `有 ${missing.length} 个镜头未引用资源（${ids}）。这些镜头不会导出参考图，仍要确认吗？`,
    );
  }
  async function save(action: string, target = "") {
    if (action === "confirm" && i === 9 && !(await confirmShots())) return;
    const value = image && action === "confirm" ? "[]" : draft;
    const next = await api.Save(
      { Dir: v.Dir, Hashes: v.Hashes, Steps: v.Steps },
      i,
      value,
      step,
      action,
    );
    await clearRecovery().catch(() => notice("内容已保存，但恢复草稿清理失败"));
    load(next, action === "confirm" ? Math.min(i + 1, 9) : i);
    if (action === "launch") {
      const requested = await api.Launch(
        i,
        task(next, i, next.Steps[i], target),
        next.Hashes[i],
        target,
      );
      if (requested) {
        notice(
          "已请求在 " +
            step.App +
            " 中预填，请检查内容。若为空或不完整，可手动粘贴。",
        );
      } else if (step.App === "Codex") {
        notice("指令已复制，请在 Codex 中打开本章目录后粘贴。");
      } else {
        notice("任务已复制，请在 " + step.App + " 中新建会话并粘贴。");
      }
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
  const missing = images.filter((a) => !v.Images[a.path]).length;
  const allow = !busy && !locked && !conflict;
  const canLaunch = allow && !skipImage && !restore;
  const canSave = !busy && !conflict && dirty && (i <= v.Ready || draftChanged);
  const canConfirm = allow && missing === 0 && !(restore && !draftChanged);
  const canEdit = !busy && !conflict && (i <= v.Ready || draftChanged);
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
  const nextLabel = skipImage
    ? "跳过并继续"
    : i === 9
      ? "确认分镜"
      : "确认并继续";
  return (
    <main className="studio">
      <aside>
        <button onClick={() => move(-1)}>
          <ArrowLeft />
          返回工作区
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
        <button disabled={busy} onClick={() => run(() => showHistory(false))}>
          清理历史文件
        </button>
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
              disabled={dirty || !allow || !!restore}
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
        {restore && (
          <section className="prompt-guide row">
            <div className="spacer">
              <h3>资源清单缺少已关联的 ID</h3>
              <p>请补回图片或分镜引用的 ID，或载入上次确认的清单再保存。</p>
            </div>
            <button
              disabled={busy || conflict || draftChanged}
              onClick={restoreCatalog}
            >
              载入上次清单
            </button>
          </section>
        )}
        {needsPrompt && (
          <section className="prompt-guide row">
            <Sparkles />
            <div className="spacer">
              <h3>为「{labels[i]}」填写提示词</h3>
              <p>
                {defaultPrompt
                  ? "已清空本章输入，可恢复默认提示词或重新填写。"
                  : "在右侧「AI 创作」填写本章要求，或到偏好设置配置默认提示词。"}
              </p>
            </div>
            <button disabled={busy} onClick={focusPrompt}>
              填写本章
            </button>
            {defaultButton}
          </section>
        )}
        <div className="work" key={i}>
          <Editor
            v={v}
            i={i}
            app={step.App}
            draft={draft}
            edit={edit}
            raw={raw}
            generate={(p) => run(() => save("launch", p))}
            upload={(p) => run(() => upload(p))}
            disabled={image ? !allow : !canEdit}
            dirty={dirty}
            copy={copy}
          />
        </div>
        <footer>
          <small>{image ? "还需 " + missing + " 张图片" : v.Files[i]}</small>
          <div className="spacer" />
          {conflict ? (
            <button disabled={busy} onClick={() => run(resolveConflict)}>
              复制草稿后刷新
            </button>
          ) : (
            <>
              {!image && (
                <button
                  disabled={!canSave}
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
                  disabled={!canConfirm}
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
            <div className="row">
              <label>执行软件 · {appOverride ? "本章指定" : "沿用默认"}</label>
              {appOverride && (
                <button
                  disabled={busy}
                  onClick={() => patch({ ...edits, appOverride: "" })}
                >
                  跟随默认
                </button>
              )}
            </div>
            <Dropdown
              label="执行软件"
              value={step.App}
              disabled={busy}
              options={apps}
              onChange={(appOverride) => patch({ ...edits, appOverride })}
            />
            <small>{launchHint}</small>
            <div className="row">
              <label htmlFor="chapter-prompt">
                创作提示词 ·{" "}
                {skipImage ? "无需填写" : inherited ? "沿用默认" : "必填"}
              </label>
              {defaultButton}
            </div>
            <textarea
              id="chapter-prompt"
              ref={promptField}
              className="prompt"
              disabled={busy}
              value={step.Prompt}
              onChange={(e) => patch({ ...edits, Prompt: e.target.value })}
              placeholder={"例如，" + promptExamples[i]}
            />
            <button
              disabled={busy || conflict || draftChanged}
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
              <button disabled={!canLaunch} onClick={() => copy(taskText)}>
                <Copy />
                复制
              </button>
            </div>
            <button
              className="primary"
              disabled={!canLaunch || draftChanged}
              onClick={() => run(() => save("launch"))}
            >
              {launchLabel}
              <ArrowUpRight />
            </button>
          </>
        )}
      </aside>
      {recovery && (
        <Modal title="找到未保存的草稿" close={resume} busy={busy}>
          <p>
            「{labels[recovery.Stage]}
            」有未保存的修改。恢复后可继续编辑，不会直接覆盖磁盘文件。
          </p>
          <div className="line">
            <button onClick={discard}>放弃草稿</button>
            <button className="primary" onClick={resume}>
              恢复并查看
            </button>
          </div>
        </Modal>
      )}
      {history && (
        <Modal
          title="清理本章历史文件"
          close={() => setHistory(undefined)}
          busy={busy}
        >
          <p>
            共 {history.Count} 个文件，约 {(history.Bytes / 1048576).toFixed(2)}{" "}
            MB。清理旧版本备份，保留当前文件、恢复草稿、资源清单和导出结果。
          </p>
          <label className="line trash-option">
            <input
              type="checkbox"
              checked={includeTasks}
              onChange={() => run(() => showHistory(!includeTasks))}
            />
            同时清理任务文件（已有 Codex 指令将失效）
          </label>
          <button
            className="trash-confirm"
            disabled={!history.Count}
            onClick={() => run(clean)}
          >
            永久清理
          </button>
        </Modal>
      )}
      {preview && (
        <Modal title="完整任务" close={() => peek(false)}>
          <pre>{taskText}</pre>
        </Modal>
      )}
      {catalog && (
        <Modal title="从其他章节复制资源" close={() => source(undefined)}>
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

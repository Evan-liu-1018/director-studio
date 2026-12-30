import { useState, useEffect, useRef, useMemo } from "react";
import {
  Check,
  Lock,
  RefreshCw,
  FolderInput,
  Save,
  Sparkles,
  Download,
  ChevronRight,
} from "lucide-react";
import {
  api,
  applicationNames,
  labels,
  list,
  type Shot,
  num,
  resources,
  type Asset,
  type Edits,
  type PromptKey,
  type Recovery,
  type Settings,
  type View,
} from "./model";
import { task } from "./task";
import { ask } from "./Modal";
import { Editor } from "./Editor";
import { Inspector } from "./Inspector";
import { StageNav } from "./StageNav";
import { StudioModals } from "./StudioModals";
type Props = {
  initial: View;
  onDirty: (dirty: boolean) => void;
  settings: Settings;
  home: () => Promise<void>;
  notice: (s: string) => void;
  configurePrompt: (stage: number) => void;
};
function initialStage(v: View) {
  const pending = v.Confirmed.findIndex((confirmed) => !confirmed);
  return pending < 0 ? 9 : pending;
}

export function Studio({
  initial,
  onDirty,
  settings,
  home,
  notice,
  configurePrompt,
}: Props) {
  const [v, set] = useState(initial),
    [i, select] = useState(initialStage(initial));
  const [edits, patch] = useState<Edits>({}),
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
  const viewsField = useRef<HTMLTextAreaElement>(null);
  const saved = v.Steps[i];
  const defaults = settings.Defaults[i];
  const baseline = saved.Prompt.trim() ? saved.Prompt : defaults.Prompt.trim();
  const viewsBaseline = saved.ViewsPrompt.trim()
    ? saved.ViewsPrompt
    : defaults.ViewsPrompt.trim();
  const savedOverride = saved.AppOverride ? saved.App : "";
  const appOverride = edits.appOverride ?? savedOverride;
  const step = {
    ...saved,
    Prompt: edits.Prompt ?? baseline,
    ViewsPrompt: edits.ViewsPrompt ?? viewsBaseline,
    App: appOverride || defaults.App,
    AppOverride: !!appOverride,
  };
  const appPath =
    (step.App === "WorkBuddy" && settings.WorkBuddyPrefillPath) ||
    settings.Apps[step.App] ||
    settings.Detected?.[step.App] ||
    "";
  const workbuddy = !!appPath && appPath === settings.WorkBuddyPrefillPath;
  const launchLabel =
    step.App === "Codex" || workbuddy
      ? "在 " + step.App + " 中打开"
      : "复制并打开 " + step.App;
  const launchHint =
    step.App === "Codex"
      ? "尝试新建对话并预填指令，确认后手动发送。"
      : workbuddy
        ? "尝试新建对话并预填任务指令，确认后手动发送。"
        : "复制完整任务并打开应用，请在新对话中粘贴。";
  const draftChanged = draft !== v.Text[i];
  const dirty =
    step.Prompt !== baseline ||
    step.ViewsPrompt !== viewsBaseline ||
    appOverride !== savedOverride ||
    draftChanged;
  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);
  const images = image ? resources(v, i - 3) : [];
  const skipImage = image && !images.length && v.Unlocked[i];
  const needsPrompt = i > 0 && !skipImage && !step.Prompt.trim();
  const restore = v.Restore[v.Files[i]];
  const currentHash = v.Hashes[i];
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
      ViewsPrompt: null,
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
        Hash: originalHash.current || currentHash,
        Draft: draftChanged ? draft : null,
        Prompt: edits.Prompt ?? null,
        ViewsPrompt: edits.ViewsPrompt ?? null,
        AppOverride: edits.appOverride ?? null,
      }).catch(() => notice("自动保存失败，请手动保存草稿"));
    }, 2000);
    return () => clearTimeout(timer);
  }, [recovery, busy, dirty, i, currentHash, draft, edits]);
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
      ViewsPrompt: recovery.ViewsPrompt ?? undefined,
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
  const locked = !v.Unlocked[i] || needsPrompt;
  const needsViews = i === 6 && !skipImage && !step.ViewsPrompt.trim();
  function focusPrompt(key: PromptKey) {
    const field = key === "Prompt" ? promptField : viewsField;
    field.current?.focus();
    field.current?.scrollIntoView({ block: "nearest" });
  }
  function promptDefault(key: PromptKey, label: string) {
    const value = defaults[key].trim();
    const inherited = !saved[key].trim() && !!value && edits[key] === undefined;
    async function applyDefault() {
      if (!value || inherited) return configurePrompt(i);
      if (
        step[key].trim() &&
        step[key].trim() !== value &&
        !(await ask("用默认提示词替换本章的" + label + "？"))
      )
        return;
      patch({ ...edits, [key]: value });
      // eslint-disable-next-line react-hooks/refs -- applyDefault 只作为按钮 onClick 调用，focusPrompt 在事件处理期读写 ref
      focusPrompt(key);
    }
    return {
      inherited,
      button: (
        <button disabled={busy} onClick={applyDefault}>
          {inherited ? "编辑默认" : value ? "使用默认" : "设置默认"}
        </button>
      ),
    };
  }
  const primaryLabel = i === 6 ? "人物形象图提示词" : "创作提示词";
  function promptControls(key: PromptKey, label: string, example: string) {
    const { inherited, button } = promptDefault(key, label);
    const field = key === "Prompt" ? promptField : viewsField;
    const status = skipImage
      ? "无需填写"
      : inherited
        ? "沿用默认"
        : key === "ViewsPrompt"
          ? "生成时必填"
          : "必填";
    return (
      <>
        <div className="row">
          <label htmlFor={"chapter-" + key}>
            {label} · {status}
          </label>
          {button}
        </div>
        <textarea
          id={"chapter-" + key}
          ref={field}
          className="prompt"
          disabled={busy}
          value={step[key]}
          onChange={(e) => patch({ ...edits, [key]: e.target.value })}
          placeholder={"例如，" + example}
        />
      </>
    );
  }
  const apps = applicationNames(settings, step.App);
  const taskText = useMemo(
    () => task(v, i, step),
    [v, i, step.Prompt, step.ViewsPrompt, step.App],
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
  async function confirmExport() {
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
      `有 ${missing.length} 个镜头未引用资源（${ids}）。这些镜头不会导出参考图，仍要导出吗？`,
    );
  }
  async function save(action: string, target = "") {
    const next = await api.Save(
      { Dir: v.Dir, Hashes: v.Hashes, Steps: v.Steps },
      i,
      draft,
      step,
      action,
    );
    await clearRecovery().catch(() => notice("内容已保存，但恢复草稿清理失败"));
    load(next, action === "confirm" && i < 3 ? i + 1 : i);
    if (action === "draft" && i === 9) notice("分镜已保存");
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
            " 中预填，请检查内容后手动发送。若为空或不完整，可手动粘贴。",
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
  async function removeImage(path: string) {
    if (
      !(await ask(
        "将这张图片移到本章历史目录？分镜中的资源引用会保留。",
        "移除图片",
      ))
    )
      return;
    await api.RemoveImage(path, v.Images[path]);
    load(await api.Refresh());
  }
  async function copy(t: string) {
    await api.Copy(t);
    notice("已复制到剪贴板");
  }
  async function exportFiles() {
    if (!(await confirmExport())) return;
    const dest = await api.Export(v.Hashes[9]);
    notice("已导出至 " + dest);
    await api.Reveal();
  }
  const done = v.Confirmed.slice(1).filter(Boolean).length;
  const allow = !busy && !locked && !conflict;
  const canLaunch = allow && !needsViews && !skipImage && !restore;
  const canConfirm = allow && !(restore && !draftChanged);
  const canExport =
    !busy && !conflict && v.Unlocked[9] && !draftChanged && !!draft.trim();
  const canEdit = !busy && !conflict && (v.Unlocked[i] || draftChanged);
  const canSave = canEdit && dirty;
  function stageStatus() {
    if (conflict) return "外部文件已变更";
    if (dirty) return "尚未保存";
    if (!v.Unlocked[i]) return "等待前序确认";
    if (i >= v.Confirmed.length) return "";
    if (needsPrompt) return "缺少提示词";
    if (v.Confirmed[i]) return "已确认";
    return draft ? "待审核" : "等待结果";
  }
  const state = stageStatus();

  function navigationItem(label: string, j: number) {
    const preparation = j < v.Confirmed.length;
    return (
      <button
        className={"nav " + (i === j ? "active" : "")}
        key={label}
        disabled={busy}
        onClick={() => move(j)}
      >
        <span>{num(j)}</span>
        {label}
        <div className="spacer" />
        {!v.Unlocked[j] && <Lock />}
        {preparation && v.Confirmed[j] && <Check className="ok" />}
        {preparation && v.Unlocked[j] && !v.Confirmed[j] && (
          <div className="dot" />
        )}
      </button>
    );
  }
  const navigation = labels.map(navigationItem);
  return (
    <main className="studio">
      <StageNav
        v={v}
        done={done}
        busy={busy}
        navigation={navigation}
        move={move}
        onHistory={() => run(() => showHistory(false))}
      />
      <section className="center">
        <div className="row toolbar">
          <h2>{labels[i]}</h2>
          {state && <small className="state">{state}</small>}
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
                {defaults.Prompt.trim()
                  ? "已清空本章输入，可恢复默认提示词或重新填写。"
                  : "在右侧「AI 创作」填写本章要求，或到偏好设置配置默认提示词。"}
              </p>
            </div>
            <button disabled={busy} onClick={() => focusPrompt("Prompt")}>
              填写本章
            </button>
            {promptDefault("Prompt", primaryLabel).button}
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
            removeImage={(p) => run(() => removeImage(p))}
            disabled={image ? busy || conflict || !v.Unlocked[i] : !canEdit}
            needsPrompt={needsPrompt}
            needsViews={needsViews}
            dirty={dirty}
            copy={copy}
          />
        </div>
        {!image && (
          <footer>
            <small>{v.Files[i]}</small>
            <div className="spacer" />
            {conflict ? (
              <button disabled={busy} onClick={() => run(resolveConflict)}>
                复制草稿后刷新
              </button>
            ) : (
              <>
                <button
                  disabled={!canSave}
                  onClick={() => run(() => save("draft"))}
                >
                  <Save />
                  {i === 9 ? "保存分镜" : "保存草稿"}
                </button>
                {i === 9 ? (
                  <button
                    className="primary"
                    onClick={() => run(exportFiles)}
                    disabled={!canExport}
                    title={draftChanged ? "请先保存分镜" : undefined}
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
                    {extract ? "确认清单" : "确认并继续"}
                    {!extract && <ChevronRight />}
                  </button>
                )}
              </>
            )}
          </footer>
        )}
      </section>
      <Inspector
        v={v}
        i={i}
        busy={busy}
        conflict={conflict}
        draftChanged={draftChanged}
        image={image}
        skipImage={skipImage}
        needsPrompt={needsPrompt}
        needsViews={needsViews}
        step={step}
        appOverride={appOverride}
        apps={apps}
        launchHint={launchHint}
        launchLabel={launchLabel}
        canLaunch={canLaunch}
        taskText={taskText}
        primaryLabel={primaryLabel}
        edits={edits}
        patch={patch}
        peek={peek}
        run={run}
        save={save}
        copy={copy}
        promptControls={promptControls}
      />
      <StudioModals
        recovery={recovery}
        busy={busy}
        resume={resume}
        discard={discard}
        history={history}
        includeTasks={includeTasks}
        closeHistory={() => setHistory(undefined)}
        showHistory={showHistory}
        clean={clean}
        preview={preview}
        taskText={taskText}
        peek={peek}
        catalog={catalog}
        closeCatalog={() => source(undefined)}
        adopt={adopt}
        run={run}
      />
    </main>
  );
}

import { Dropdown } from "./Dropdown";
import { ask, Modal } from "./Modal";

import { useState, useEffect } from "react";
import { Plus, Check } from "lucide-react";
import {
  api,
  applicationNames,
  detectedApps,
  labels,
  num,
  promptExamples,
  viewsExample,
  type Settings,
} from "./model";

const stages = labels.slice(1).map((label, i) => num(i + 1) + " · " + label);

export function Config({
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
    const { Detected, WorkBuddyPrefillPath } = await api.Settings();
    set((old) => ({
      ...old,
      Detected,
      WorkBuddyPrefillPath,
    }));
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
      {index === 6 && <label htmlFor="default-prompt">人物形象图提示词</label>}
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

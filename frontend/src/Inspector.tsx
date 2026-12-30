import { type ReactNode } from "react";
import {
  Sparkles,
  Save,
  Copy,
  ArrowUpRight,
  Eye,
  Clapperboard,
} from "lucide-react";
import {
  promptExamples,
  viewsExample,
  type Edits,
  type PromptKey,
  type Step,
  type View,
} from "./model";
import { Dropdown } from "./Dropdown";
type Props = {
  v: View;
  i: number;
  busy: boolean;
  conflict: boolean;
  draftChanged: boolean;
  image: boolean;
  skipImage: boolean;
  needsPrompt: boolean;
  needsViews: boolean;
  step: Step;
  appOverride: string;
  apps: string[];
  launchHint: string;
  launchLabel: string;
  canLaunch: boolean;
  taskText: string;
  primaryLabel: string;
  edits: Edits;
  patch: (value: Edits) => void;
  peek: (value: boolean) => void;
  run: (fn: () => Promise<void>) => Promise<void>;
  save: (action: string, target?: string) => Promise<void>;
  copy: (t: string) => Promise<void>;
  promptControls: (key: PromptKey, label: string, example: string) => ReactNode;
};
export function Inspector({
  v,
  i,
  busy,
  conflict,
  draftChanged,
  image,
  skipImage,
  needsPrompt,
  needsViews,
  step,
  appOverride,
  apps,
  launchHint,
  launchLabel,
  canLaunch,
  taskText,
  primaryLabel,
  edits,
  patch,
  peek,
  run,
  save,
  copy,
  promptControls,
}: Props) {
  return (
    <aside className="inspector">
      {i === 0 ? (
        <>
          <Clapperboard />
          <h3>章节原文</h3>
          <p>原文修改后需重新确认改文、剧本和三份清单。已有文件会保留。</p>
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
          {i === 8 && (
            <small>自动附上「05 道具提取」中的 3D 动漫绘图提示词。</small>
          )}
          {i === 7 && <small>自动附上「04 场景提取」中的场景描述。</small>}
          {promptControls("Prompt", primaryLabel, promptExamples[i])}
          {i === 6 &&
            promptControls("ViewsPrompt", "三视图提示词", viewsExample)}
          {i === 6 && !skipImage && (
            <small>
              单独生成三视图需先有对应形象图。批量生成会先制作形象图，再制作三视图。
              {needsViews && "请填写三视图提示词后再生成三视图或批量执行。"}
            </small>
          )}
          <button
            disabled={busy || conflict || draftChanged}
            onClick={() => run(() => save("config"))}
          >
            <Save />
            保存阶段配置
          </button>
          <label>任务与输出</label>
          <small>{image ? v.Files[i] + " · PNG" : v.Files[i]}</small>
          <div className="line">
            <button
              disabled={i === 6 && (needsPrompt || needsViews || skipImage)}
              onClick={() => peek(true)}
            >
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
  );
}

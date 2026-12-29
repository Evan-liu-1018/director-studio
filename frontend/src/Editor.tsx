import { useEffect, useState, useRef } from "react";
import { Plus, Trash2, ImagePlus, Copy, Upload } from "lucide-react";
import {
  api,
  formatPrompt,
  labels,
  list,
  resources,
  type Asset,
  type Shot,
  type View,
} from "./model";
import { Modal } from "./Modal";
type Props = {
  app: string;
  v: View;
  i: number;
  draft: string;
  edit: (s: string) => void;
  raw: boolean;
  generate: (path: string) => void;
  upload: (path: string) => void;
  removeImage: (path: string) => void;
  disabled: boolean;
  needsPrompt: boolean;
  needsViews: boolean;
  dirty: boolean;
  copy: (s: string) => void;
};
function Picture({ path, large = false }: { path: string; large?: boolean }) {
  const el = useRef<HTMLImageElement>(null);
  const [url, show] = useState(""),
    [failed, fail] = useState(false);
  useEffect(() => {
    let active = true;
    const observer = new IntersectionObserver((entries) => {
      if (!entries[0].isIntersecting) return;
      observer.disconnect();
      api
        .Preview(path, large)
        .then((data) => {
          if (active) show(data);
        })
        .catch(() => fail(true));
    });
    observer.observe(el.current!);
    return () => {
      active = false;
      observer.disconnect();
    };
  }, [path, large]);
  return (
    <img
      ref={el}
      className={large ? "big" : "thumb"}
      alt={failed ? "图片读取失败" : "预览"}
      src={url || undefined}
    />
  );
}
function ShotList({ v, draft, edit, copy, disabled }: Props) {
  const arr = list<Shot>(draft) ?? [];
  const all = resources(v);
  const [index, pick] = useState(0);
  const n = Math.min(index, Math.max(0, arr.length - 1)),
    shot = arr[n];
  const input = useRef<HTMLTextAreaElement>(null);
  const { formatted, used } = formatPrompt(shot?.prompt ?? "", all);
  function update(change: Partial<Shot>) {
    edit(
      JSON.stringify(
        arr.map((x, k) => (n === k ? { ...x, ...change } : x)),
        null,
        2,
      ),
    );
  }
  function add() {
    pick(arr.length);
    edit(
      JSON.stringify(
        [
          ...arr,
          { id: "shot-" + Date.now(), seconds: 5, frame: "", prompt: "" },
        ],
        null,
        2,
      ),
    );
  }
  function remove() {
    edit(
      JSON.stringify(
        arr.filter((_, k) => k !== n),
        null,
        2,
      ),
    );
  }
  function insert(tag: string) {
    const field = input.current;
    if (!field) return;
    const start = field.selectionStart;
    update({
      prompt:
        shot.prompt.slice(0, start) +
        tag +
        shot.prompt.slice(field.selectionEnd),
    });
    requestAnimationFrame(() => {
      field.focus();
      field.setSelectionRange(start + tag.length, start + tag.length);
    });
  }
  return (
    <>
      <div className="row">
        <h3>
          {arr.length} 镜 · {arr.reduce((a, b) => a + b.seconds, 0).toFixed(1)}{" "}
          秒
        </h3>
        <button disabled={disabled} onClick={add}>
          <Plus />
          添加镜头
        </button>
      </div>
      <div className="strip">
        {arr.map((x, k) => (
          <button
            key={k}
            className={k === n ? "active" : ""}
            onClick={() => pick(k)}
          >
            {String(k + 1).padStart(3, "0")} · {x.seconds}s
          </button>
        ))}
      </div>
      {!shot ? (
        <p className="empty">等待分镜文件，或切换 JSON 粘贴结果</p>
      ) : (
        <section className="card">
          <div className="line">
            <input
              disabled={disabled}
              value={shot.id}
              onChange={(e) => update({ id: e.target.value })}
            />
            <input
              type="number"
              aria-label="秒"
              min=".1"
              step=".1"
              disabled={disabled}
              value={shot.seconds}
              onChange={(e) => update({ seconds: +e.target.value })}
            />
            秒
            <button onClick={remove} disabled={disabled}>
              <Trash2 />
            </button>
          </div>
          <label>画面与运镜</label>
          <textarea
            disabled={disabled}
            rows={3}
            value={shot.frame}
            onChange={(e) => update({ frame: e.target.value })}
          />
          <label>分镜提示词 · 点击下方资源插入引用</label>
          <textarea
            ref={input}
            rows={5}
            disabled={disabled}
            value={shot.prompt}
            onChange={(e) => update({ prompt: e.target.value })}
          />
          <div className="strip">
            {all.map((x) => (
              <button
                key={x.tag}
                disabled={disabled}
                className={used.includes(x.tag) ? "asset active" : "asset"}
                onClick={() => insert(x.tag)}
              >
                {v.Images[x.path] && (
                  <Picture key={x.path + v.Images[x.path]} path={x.path} />
                )}
                {x.name}
              </button>
            ))}
          </div>
          <h4>导出顺序</h4>
          {used.map((tag, k) => (
            <span key={tag} className="tag">
              @图片{k + 1} · {all.find((a) => a.tag === tag)?.name}
            </span>
          ))}
          <p>{formatted}</p>
          <button
            disabled={!formatted.trim() || formatted.includes("@{")}
            onClick={() => copy(formatted)}
          >
            <Copy />
            复制编号提示词
          </button>
        </section>
      )}
    </>
  );
}
export function Editor(props: Props) {
  const { v, i, draft, edit, raw, upload, disabled, dirty } = props;
  const [zoom, view] = useState("");
  const text = (
    <textarea
      className="paper"
      disabled={disabled}
      spellCheck={false}
      value={draft}
      onChange={(e) => edit(e.target.value)}
      placeholder="等待 AI 保存结果，或在这里粘贴内容…"
    />
  );
  if (i <= 2)
    return (
      <div className="papers">
        {i > 0 && (
          <section>
            <h4>{labels[i - 1]} · 只读</h4>
            <textarea className="paper" readOnly value={v.Text[i - 1]} />
          </section>
        )}
        <section>
          <h4>
            {labels[i]} · {draft.length} 字
          </h4>
          {text}
        </section>
      </div>
    );
  if (i >= 6 && i <= 8) {
    const pics = resources(v, i - 3);
    return (
      <>
        <h3>
          {pics.filter((x) => v.Images[x.path]).length} / {pics.length} 张图片
        </h3>
        {dirty && <p>生成时会保存阶段配置。导入图片前请先保存配置。</p>}
        {!pics.length && <p className="empty">本章暂无此类资源</p>}
        <div className="grid">
          {pics.map((x) => {
            const missingReference = x.reference && !v.Images[x.reference];
            const missingPrompt = x.reference
              ? props.needsViews
              : props.needsPrompt;
            return (
              <div className="card" key={x.path}>
                <button
                  className="photo"
                  disabled={!v.Images[x.path]}
                  onClick={() => view(x.path)}
                >
                  {v.Images[x.path] ? (
                    <Picture key={v.Images[x.path]} path={x.path} />
                  ) : (
                    <ImagePlus />
                  )}
                </button>
                <div className="row">
                  <h3>{x.name}</h3>
                  {v.Images[x.path] && (
                    <button
                      disabled={disabled || dirty}
                      aria-label={"移除图片 " + x.name}
                      title="移到本章历史目录"
                      onClick={() => props.removeImage(x.path)}
                    >
                      <Trash2 />
                    </button>
                  )}
                </div>
                <small>{x.path}</small>
                <button
                  disabled={disabled || dirty}
                  onClick={() => upload(x.path)}
                >
                  <Upload />
                  选择图片
                </button>
                <button
                  disabled={disabled || missingPrompt || !!missingReference}
                  onClick={() => props.generate(x.path)}
                >
                  {missingReference
                    ? "请先生成或导入形象图"
                    : "在 " + props.app + " 中生成此图"}
                </button>
              </div>
            );
          })}
        </div>
        {zoom && (
          <Modal title={zoom} close={() => view("")}>
            <Picture path={zoom} large />
          </Modal>
        )}
      </>
    );
  }
  const arr = list<Asset>(draft);
  if (
    raw ||
    !arr ||
    arr.some((x) =>
      i === 9
        ? !("prompt" in x) ||
          typeof x.prompt !== "string" ||
          !("seconds" in x) ||
          typeof x.seconds !== "number"
        : typeof x.name !== "string" || typeof x.description !== "string",
    )
  )
    return (
      <section className="json">
        {!raw && <p>请检查 JSON 结构，修正后可切换卡片。</p>}
        {text}
      </section>
    );
  if (i === 9) return <ShotList {...props} />;
  const savedAssets = list<Asset>(v.Text[i]) ?? [];
  const linked = (id: string) =>
    v.LinkedIDs[v.Files[i]][id] === true &&
    savedAssets.some((asset) => asset.id === id);
  const lockedMessage = "已关联图片或分镜，不能修改或删除 ID";
  function change(k: number, changes: Partial<Asset>) {
    edit(
      JSON.stringify(
        arr!.map((x, j) => (k === j ? { ...x, ...changes } : x)),
        null,
        2,
      ),
    );
  }
  function add() {
    edit(
      JSON.stringify(
        [...arr!, { id: "asset-" + Date.now(), name: "", description: "" }],
        null,
        2,
      ),
    );
  }
  function remove(k: number) {
    edit(
      JSON.stringify(
        arr!.filter((_, j) => j !== k),
        null,
        2,
      ),
    );
  }
  return (
    <>
      <div className="row">
        <h3>{arr.length} 项资源</h3>
        <button onClick={add} disabled={disabled}>
          <Plus />
          添加资源
        </button>
      </div>
      {!arr.length && (
        <div className="empty">
          等待资源文件，或切换 JSON 粘贴结果
          <br />
          <button disabled={disabled} onClick={() => edit("[]")}>
            本章无此类资源
          </button>
        </div>
      )}
      <div className="grid">
        {arr.map((x, k) => {
          const locked =
            linked(x.id) && arr.findIndex((a) => a.id === x.id) === k;
          return (
            <div key={k} className="card">
              <div className="line">
                <input
                  disabled={disabled}
                  value={x.name}
                  placeholder="名称"
                  onChange={(e) => change(k, { name: e.target.value })}
                />
                <button
                  title={locked ? lockedMessage : "删除资源"}
                  disabled={disabled || locked}
                  onClick={() => remove(k)}
                >
                  <Trash2 />
                </button>
              </div>
              <input
                disabled={disabled}
                value={x.id}
                aria-label="ID"
                readOnly={locked}
                title={locked ? lockedMessage : undefined}
                onChange={(e) => change(k, { id: e.target.value })}
              />
              {i === 3 && (
                <input
                  disabled={disabled}
                  value={x.aliases ?? ""}
                  aria-label="代称"
                  placeholder="代称与备注"
                  onChange={(e) => change(k, { aliases: e.target.value })}
                />
              )}
              <label>
                {i === 3
                  ? "人物形象提示词"
                  : i === 4
                    ? "场景提示词"
                    : "道具资料"}
              </label>
              <textarea
                disabled={disabled}
                rows={6}
                value={x.description}
                placeholder={i === 3 ? "3D动漫风格，…" : "外观与设定"}
                onChange={(e) => change(k, { description: e.target.value })}
              />
              {i === 5 && (
                <>
                  <label>3D 动漫绘图提示词</label>
                  <textarea
                    disabled={disabled}
                    rows={4}
                    value={x.prompt3D ?? ""}
                    onChange={(e) => change(k, { prompt3D: e.target.value })}
                  />
                </>
              )}
              {x.origin && <small>来自 {x.origin}</small>}
            </div>
          );
        })}
      </div>
    </>
  );
}

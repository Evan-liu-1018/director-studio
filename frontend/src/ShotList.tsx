import { useState, useRef } from "react";
import { Plus, Trash2, Copy } from "lucide-react";
import { formatPrompt, list, resources, type Shot, type View } from "./model";
import { append, removeAt, toText, updateAt } from "./jsonList";
import { Picture } from "./Picture";
type Props = {
  v: View;
  draft: string;
  edit: (s: string) => void;
  copy: (s: string) => void;
  disabled: boolean;
};
export function ShotList({ v, draft, edit, copy, disabled }: Props) {
  const arr = list<Shot>(draft) ?? [];
  const all = resources(v);
  const [index, pick] = useState(0);
  const n = Math.min(index, Math.max(0, arr.length - 1)),
    shot = arr[n];
  const input = useRef<HTMLTextAreaElement>(null);
  const { formatted, used } = formatPrompt(shot?.prompt ?? "", all);
  function update(change: Partial<Shot>) {
    edit(toText(updateAt(arr, n, change)));
  }
  /* eslint-disable react-hooks/purity -- add 只作为按钮 onClick 事件处理器调用，不会在渲染期执行；镜头 ID 需要时间戳保证唯一 */
  function add() {
    pick(arr.length);
    edit(
      toText(
        append(arr, {
          id: "shot-" + Date.now(),
          seconds: 5,
          frame: "",
          prompt: "",
        }),
      ),
    );
  }
  /* eslint-enable react-hooks/purity */
  function remove() {
    edit(toText(removeAt(arr, n)));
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

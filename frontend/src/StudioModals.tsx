import { FolderInput } from "lucide-react";
import { Modal } from "./Modal";
import { labels, type Asset, type Recovery } from "./model";
type Props = {
  recovery?: Recovery | null;
  busy: boolean;
  resume: () => void;
  discard: () => void;
  history?: { Count: number; Bytes: number };
  includeTasks: boolean;
  closeHistory: () => void;
  showHistory: (tasks: boolean) => Promise<void>;
  clean: () => Promise<void>;
  preview: boolean;
  taskText: string;
  peek: (value: boolean) => void;
  catalog?: { dir: string; items: Asset[] };
  closeCatalog: () => void;
  adopt: (id: string) => Promise<void>;
  run: (fn: () => Promise<void>) => Promise<void>;
};
export function StudioModals({
  recovery,
  busy,
  resume,
  discard,
  history,
  includeTasks,
  closeHistory,
  showHistory,
  clean,
  preview,
  taskText,
  peek,
  catalog,
  closeCatalog,
  adopt,
  run,
}: Props) {
  return (
    <>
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
        <Modal title="清理本章历史文件" close={closeHistory} busy={busy}>
          <p>
            共 {history.Count} 个文件，约 {(history.Bytes / 1048576).toFixed(2)}{" "}
            MB。清理编辑备份，保留当前文件、恢复草稿、资源清单和导出结果。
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
        <Modal title="从其他章节复制资源" close={closeCatalog}>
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
    </>
  );
}

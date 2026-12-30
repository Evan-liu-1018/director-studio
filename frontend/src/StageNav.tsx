import { type ReactNode } from "react";
import { ArrowLeft } from "lucide-react";
import { type View } from "./model";
type Props = {
  v: View;
  done: number;
  busy: boolean;
  navigation: ReactNode[];
  move: (j: number) => Promise<void>;
  onHistory: () => void;
};
export function StageNav({
  v,
  done,
  busy,
  navigation,
  move,
  onHistory,
}: Props) {
  return (
    <aside>
      <button onClick={() => move(-1)}>
        <ArrowLeft />
        返回工作区
      </button>
      <div className="row">
        <h4>章节准备</h4>
        <small>{done} / 5</small>
      </div>
      <progress value={done} max={5} />
      {navigation.slice(0, v.Confirmed.length)}
      <div className="row">
        <h4>创作工作台</h4>
      </div>
      {navigation.slice(v.Confirmed.length)}
      <div className="spacer" />
      <button disabled={busy} onClick={onHistory}>
        清理历史文件
      </button>
      <small className="dir" title={v.Dir}>
        {v.Dir}
      </small>
    </aside>
  );
}

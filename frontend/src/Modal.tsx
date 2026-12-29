import { createRoot } from "react-dom/client";
import { type ReactNode } from "react";
import { X } from "lucide-react";
export function Modal({
  title,
  close,
  children,
  busy = false,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
  busy?: boolean;
}) {
  return (
    <div className="veil">
      <section className="modal" inert={busy} aria-busy={busy}>
        <div className="row">
          <h2>{title}</h2>
          <button onClick={close}>
            <X />
          </button>
        </div>
        {children}
      </section>
    </div>
  );
}

export function ask(message: string, accept = "确定") {
  return new Promise<boolean>((resolve) => {
    const dialog = document.createElement("dialog");
    dialog.className = "confirmation";
    document.body.append(dialog);
    const root = createRoot(dialog);
    function finish(ok: boolean) {
      dialog.close();
      root.unmount();
      dialog.remove();
      resolve(ok);
    }
    dialog.oncancel = (event) => {
      event.preventDefault();
      finish(false);
    };
    dialog.showModal();
    root.render(
      <Modal title="请确认" close={() => finish(false)}>
        <p>{message}</p>
        <div className="line">
          <div className="spacer" />
          <button autoFocus onClick={() => finish(false)}>
            取消
          </button>
          <button className="primary" onClick={() => finish(true)}>
            {accept}
          </button>
        </div>
      </Modal>,
    );
  });
}

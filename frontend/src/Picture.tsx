import { useEffect, useState, useRef } from "react";
import { api } from "./model";

export function Picture({
  path,
  large = false,
}: {
  path: string;
  large?: boolean;
}) {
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

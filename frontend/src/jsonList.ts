// 资源清单与分镜清单共用的 JSON 数组编辑逻辑。
// 序列化格式固定为 JSON.stringify(arr, null, 2)，与原有实现保持一致。
export function toText<T>(arr: T[]) {
  return JSON.stringify(arr, null, 2);
}

export function updateAt<T>(arr: T[], index: number, changes: Partial<T>) {
  return arr.map((x, k) => (index === k ? { ...x, ...changes } : x));
}

export function removeAt<T>(arr: T[], index: number) {
  return arr.filter((_, k) => k !== index);
}

export function append<T>(arr: T[], item: T) {
  return [...arr, item];
}

/**
 * 列表条目的共享样式常量。
 *
 * 单独成文件是为了让 Fast Refresh 正常工作——组件文件里不应该同时导出常量。
 * 组件侧从 `list-shell.tsx` 引入即可，那里做了 re-export。
 */

/** 条目内边距。骨架屏必须引用同一组值，否则会出现布局跳动。 */
export const listItemPadding = "px-3 py-3"
export const listItemPaddingDense = "px-3 py-2"

/** 可点击条目共用的交互类。业务侧不要手写 hover/focus。 */
export const listItemInteractiveClasses =
  "block transition-colors hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:ring-inset focus-visible:outline-none"

import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { listItemPadding, listItemPaddingDense } from "./list-item-styles"

/**
 * 列表容器与条目。
 *
 * 设计约束（改动前先读 DESIGN.md）：
 * - 条目之间的分隔线由容器统一画（`divide-y`），条目自己不画 border-b。
 * - hover / focus 反馈统一在 `listItemInteractiveClasses` 里，
 *   不要在业务组件里再写。
 * - 骨架屏复用 `listItemPadding`，保证加载前后不跳位。
 *
 * 样式常量在 `./list-item-styles` 单独存放，避免组件文件同时导出常量。
 *
 * 之所以不用 Card：这是一个信息密集的点评站，条目之间靠分隔线分组比堆卡片
 * 更省垂直空间，阅读节奏也更接近文档而不是仪表盘。
 */

interface ListShellProps {
  children: ReactNode
  /** 容器是否画顶部边线。列表紧跟在标题下方时用 true。 */
  bordered?: boolean
  dense?: boolean
  className?: string
}

export function ListShell({
  children,
  bordered = true,
  dense = false,
  className,
}: ListShellProps) {
  return (
    <div
      className={cn(
        "divide-y",
        bordered && "border-t",
        dense && "[&>*]:py-2",
        className
      )}
    >
      {children}
    </div>
  )
}

interface ListItemProps {
  children: ReactNode
  className?: string
  dense?: boolean
}

/** 静态列表条目（不可点击）。可点击的用 `listItemInteractiveClasses` 配合 Link。 */
export function ListItem({ children, className, dense }: ListItemProps) {
  return (
    <div
      className={cn(dense ? listItemPaddingDense : listItemPadding, className)}
    >
      {children}
    </div>
  )
}

import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

interface EmptyStateProps {
  /** 可选的图标元素，传 remixicon 的组件即可。没有合适的图标就别放。 */
  icon?: ReactNode
  title: string
  description?: ReactNode
  /** 引导用户下一步的操作，例如"清除筛选"按钮。 */
  action?: ReactNode
  /** 紧凑模式用于侧栏等窄容器，去掉多余留白。 */
  size?: "default" | "sm"
  className?: string
}

/**
 * 全站唯一的空状态实现。不要再写 `py-12 text-center text-sm text-muted-foreground`。
 *
 * 文案规范：title 说清"现在没有什么"，description 说"可以做什么"或"为什么"。
 * 不要写"暂无数据"这种没有信息量的话。
 */
export function EmptyState({
  icon,
  title,
  description,
  action,
  size = "default",
  className,
}: EmptyStateProps) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center text-center",
        size === "default" ? "px-6 py-16" : "px-4 py-10",
        className
      )}
    >
      {icon && (
        <div
          aria-hidden="true"
          className={cn(
            "mb-3 text-muted-foreground/60",
            size === "default" ? "[&_svg]:size-10" : "[&_svg]:size-7"
          )}
        >
          {icon}
        </div>
      )}
      <p
        className={cn(
          "font-medium",
          size === "default" ? "text-item-title" : "text-meta"
        )}
      >
        {title}
      </p>
      {description && (
        <p className="mt-1 max-w-sm text-meta text-muted-foreground">
          {description}
        </p>
      )}
      {action && <div className="mt-4">{action}</div>}
    </div>
  )
}

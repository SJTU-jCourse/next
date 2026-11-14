import type { ReactNode } from "react"
import { cn } from "@/lib/utils"

interface PageHeaderProps {
  title: string
  description?: ReactNode
  /** 右侧操作区，通常是按钮组。窄屏时自动换行到标题下方。 */
  actions?: ReactNode
  className?: string
}

/**
 * 全站页面标题。所有一级路由页必须用它，不要再手写 h1。
 *
 * 标题是 h1；如果页面内还有 `PageShell` 的页面轨道，标题之上的返回按钮请用
 * `BackLink`，不要塞进 actions。
 */
export function PageHeader({
  title,
  description,
  actions,
  className,
}: PageHeaderProps) {
  return (
    <div
      className={cn(
        "flex flex-wrap items-start justify-between gap-x-6 gap-y-2",
        className
      )}
    >
      <div className="min-w-0 space-y-1">
        <h1 className="text-page-title">{title}</h1>
        {description && (
          <p className="text-meta text-muted-foreground">{description}</p>
        )}
      </div>
      {actions && (
        <div className="flex shrink-0 items-center gap-2">{actions}</div>
      )}
    </div>
  )
}

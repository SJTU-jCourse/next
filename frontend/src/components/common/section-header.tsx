import type { ReactNode } from "react"
import { Link } from "@tanstack/react-router"
import { cn } from "@/lib/utils"

interface SectionHeaderProps {
  title: string
  /** 计数或补充说明，显示在标题右侧。传字符串时自动套 `count` 样式。 */
  meta?: ReactNode
  /** 右侧操作区，例如"查看更多"链接或按钮组。 */
  actions?: ReactNode
  className?: string
}

/**
 * 区块标题（对应 h2）。用于页面内的分区，不要用在页面主标题上。
 */
export function SectionHeader({
  title,
  meta,
  actions,
  className,
}: SectionHeaderProps) {
  return (
    <div className={cn("flex items-baseline justify-between gap-4", className)}>
      <div className="flex min-w-0 items-baseline gap-2">
        <h2 className="text-section-title">{title}</h2>
        {meta != null && (
          <span className="shrink-0 text-meta text-muted-foreground tabular-nums">
            {meta}
          </span>
        )}
      </div>
      {actions && (
        <div className="flex shrink-0 items-center gap-2">{actions}</div>
      )}
    </div>
  )
}

interface SectionMoreLinkProps {
  to: string
  children?: string
}

/**
 * "查看更多"链接。全站统一这一种写法，不要各页面自己写 hover 颜色。
 */
export function SectionMoreLink({
  to,
  children = "查看更多",
}: SectionMoreLinkProps) {
  return (
    <Link
      to={to}
      className="text-meta text-muted-foreground transition-colors hover:text-foreground"
    >
      {children}
    </Link>
  )
}

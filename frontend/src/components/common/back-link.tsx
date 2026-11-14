import { Link } from "@tanstack/react-router"
import { RiArrowLeftLine } from "@remixicon/react"

interface BackLinkProps {
  /** 有 `to` 时渲染成路由链接；没有时配合 `onClick` 渲染成按钮。 */
  to?: string
  label: string
  onClick?: () => void
  className?: string
}

/**
 * 二级页面返回入口。全站统一，不要在各页面重复写 Button + ghost + mb-4。
 *
 * 用 muted 前景色而不是主色——返回是导航辅助，不是操作。
 */
export function BackLink({ to, label, onClick, className }: BackLinkProps) {
  const classes =
    "text-meta inline-flex items-center gap-1 rounded-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"

  const content = (
    <>
      <RiArrowLeftLine aria-hidden="true" className="size-4" />
      {label}
    </>
  )

  return (
    <div className={className ?? "mb-4"}>
      {to ? (
        <Link to={to} className={classes}>
          {content}
        </Link>
      ) : (
        <button type="button" onClick={onClick} className={classes}>
          {content}
        </button>
      )}
    </div>
  )
}

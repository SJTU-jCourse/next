import type { ReactNode } from "react"
import { AnnouncementBanner } from "@/components/announcement/announcement-banner"
import { cn } from "@/lib/utils"

interface PageShellProps {
  children: ReactNode
  showAnnouncements?: boolean
  /** 长文页（关于、FAQ、设置）用它把内容收窄到阅读宽度。 */
  width?: "page" | "read"
  className?: string
}

/**
 * 页面容器。全站只有这一个容器组件，不要在页面里自己写 `mx-auto max-w-*`。
 *
 * 宽度策略：外层保持 90rem（1440px）以容纳课程列表的横向信息，
 * 但长文正文另有 `--container-read`（68ch）约束，见 `ProseShell`。
 */
export function PageShell({
  children,
  showAnnouncements = true,
  width = "page",
  className,
}: PageShellProps) {
  return (
    <main className={cn("mx-auto max-w-page px-3 py-6 sm:px-4", className)}>
      {showAnnouncements && <AnnouncementBanner />}
      <div className={cn(width === "read" && "max-w-read")}>{children}</div>
    </main>
  )
}

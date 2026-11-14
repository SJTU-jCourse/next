import { Skeleton } from "@/components/ui/skeleton"
import { listItemPadding } from "@/components/common/list-item-styles"

interface ReviewCardSkeletonProps {
  showCourse?: boolean
}

/**
 * 点评骨架屏。行顺序、行高与 `ReviewCard` 一一对应：
 * 课程行（可选）→ 元信息行 → 星级/学期行 → 正文 3 行 → 操作行。
 *
 * 用 Skeleton 原语而不是自绘 div，保持和卡片里其他骨架同一种脉冲节奏。
 */
export function ReviewCardSkeleton({ showCourse }: ReviewCardSkeletonProps) {
  return (
    <div className={listItemPadding}>
      <div className="space-y-2.5">
        {showCourse && (
          <div className="flex items-center gap-2">
            <Skeleton className="h-3.5 w-16" />
            <Skeleton className="h-3.5 w-28" />
          </div>
        )}
        <div className="flex items-center gap-2">
          <Skeleton className="h-3 w-12" />
          <Skeleton className="h-3 w-16" />
        </div>
        <div className="flex items-center gap-2">
          <Skeleton className="h-3.5 w-16" />
          <Skeleton className="h-5 w-20 rounded-sm" />
        </div>
        <div className="space-y-1.5">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-11/12" />
          <Skeleton className="h-4 w-3/4" />
        </div>
        <div className="flex items-center gap-2 pt-0.5">
          <Skeleton className="h-7 w-12 rounded-md" />
          <Skeleton className="h-7 w-12 rounded-md" />
        </div>
      </div>
    </div>
  )
}

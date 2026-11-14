import { Stars } from "@/components/common/stars"
import { cn } from "@/lib/utils"
import type { RatingInfoDTO } from "@/api/course"

interface RatingDisplayProps {
  rating: RatingInfoDTO
  size?: "sm" | "md"
  /** 窄容器（如侧栏）里改为上下堆叠，避免和课程名抢横向空间。 */
  layout?: "row" | "stack"
  className?: string
}

/**
 * 列表/侧栏用的评分摘要：星级 + 均分 + 点评条数。
 *
 * 层级约束：均分用 `text-meta` 且是 medium 而非 bold，点评条数更弱。
 * 评分是筛选辅助信息，不该在列表里盖过课程名。
 */
export function RatingDisplay({
  rating,
  size = "sm",
  layout = "row",
  className,
}: RatingDisplayProps) {
  const hasRating = rating.count > 0 && rating.avg > 0

  if (layout === "stack") {
    return (
      <div className={cn("flex flex-col items-end gap-0.5", className)}>
        <div className="flex items-center gap-1.5">
          <Stars value={rating.avg} size={size === "sm" ? "xs" : "sm"} />
          {hasRating && (
            <span className="text-meta font-medium tabular-nums">
              {rating.avg.toFixed(1)}
            </span>
          )}
        </div>
        <span className="text-meta text-muted-foreground tabular-nums">
          {rating.count} 条点评
        </span>
      </div>
    )
  }

  return (
    <div className={cn("flex items-center gap-2", className)}>
      <Stars value={rating.avg} size={size === "sm" ? "xs" : "sm"} />
      {hasRating ? (
        <span className="text-meta font-medium tabular-nums">
          {rating.avg.toFixed(1)}
        </span>
      ) : null}
      <span className="text-meta text-muted-foreground tabular-nums">
        {rating.count} 条
      </span>
    </div>
  )
}

import { Fragment } from "react"
import { Stars } from "@/components/common/stars"
import type { RatingInfoDTO } from "@/api/course"

interface RatingDistributionProps {
  rating: RatingInfoDTO
}

/**
 * 评分分布。用于课程详情页右栏。
 *
 * 均分是这里唯一允许使用大字号的地方——它是整个课程页最重要的单一指标，
 * 但即便如此也不加粗到 4xl，避免和课程名在视觉权重上打平。
 */
export function RatingDistribution({ rating }: RatingDistributionProps) {
  const total = Math.max(rating.count, 1)
  const hasRating = rating.count > 0 && rating.avg > 0

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-4">
        <span className="text-3xl leading-none font-semibold tabular-nums">
          {hasRating ? rating.avg.toFixed(1) : "—"}
        </span>
        <div className="space-y-1">
          <Stars value={rating.avg} size="sm" />
          <p className="text-meta text-muted-foreground tabular-nums">
            {rating.count} 条点评
          </p>
        </div>
      </div>

      <div className="grid grid-cols-[1.75rem_minmax(0,1fr)_auto] items-center gap-x-2.5 gap-y-1.5">
        {[5, 4, 3, 2, 1].map((star) => {
          const count = rating.distribution[star - 1] ?? 0
          const pct = (count / total) * 100
          return (
            <Fragment key={star}>
              <span className="text-meta text-muted-foreground tabular-nums">
                {star} 星
              </span>
              <div className="h-1.5 min-w-0 overflow-hidden rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-rating"
                  style={{ width: `${pct}%` }}
                />
              </div>
              <span className="w-14 text-right text-meta whitespace-nowrap text-muted-foreground tabular-nums">
                {count} 条
              </span>
            </Fragment>
          )
        })}
      </div>
    </div>
  )
}

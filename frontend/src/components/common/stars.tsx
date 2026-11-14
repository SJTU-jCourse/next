import { RiStarFill, RiStarLine } from "@remixicon/react"
import { cn } from "@/lib/utils"

interface StarsProps {
  /** 0-5，允许小数。半星按四舍五入取整显示，与站点既有的整数星级一致。 */
  value: number
  size?: "xs" | "sm" | "md"
  className?: string
}

const starSizeClasses = {
  xs: "size-3",
  sm: "size-3.5",
  md: "size-4",
} as const

/**
 * 只读星级。全站唯一的星级实现——评测/点评/分布图都用它。
 *
 * 注意：金色用 --rating，饱和度刻意低于常见的 amber-400。点评站的核心资产
 * 是文字，星级是索引信号而不是主角；高饱和黄配在灰白界面上会抢走全部注意力。
 */
export function Stars({ value, size = "sm", className }: StarsProps) {
  const filled = Math.round(Math.min(5, Math.max(0, value)))
  const sizeClass = starSizeClasses[size]

  return (
    <span
      className={cn("inline-flex items-center gap-0.5", className)}
      role="img"
      aria-label={`${value.toFixed(1)} 分，满分 5 分`}
    >
      {Array.from({ length: 5 }, (_, i) =>
        i < filled ? (
          <RiStarFill
            key={i}
            aria-hidden="true"
            className={cn(sizeClass, "text-rating")}
          />
        ) : (
          <RiStarLine
            key={i}
            aria-hidden="true"
            className={cn(sizeClass, "text-rating-muted")}
          />
        )
      )}
    </span>
  )
}

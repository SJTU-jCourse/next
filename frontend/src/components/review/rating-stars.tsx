import { useState } from "react"
import { RiStarFill, RiStarLine } from "@remixicon/react"
import { cn } from "@/lib/utils"

interface RatingStarsProps {
  value: number
  onChange?: (value: number) => void
  size?: "sm" | "md" | "lg"
  readOnly?: boolean
}

/**
 * 可交互星级（点评表单用）。只读场景请用 `@/components/common/stars` 的 `Stars`。
 *
 * 两个组件分开是刻意的：交互版需要 hover 预览、键盘可达、点击动画，这些
 * 代价在没有交互的列表页里全是浪费。它们的颜色和尺寸 token 是一致的，
 * 用户感知不到差异。
 */
export function RatingStars({
  value,
  onChange,
  size = "md",
  readOnly,
}: RatingStarsProps) {
  const [hoverValue, setHoverValue] = useState<number | null>(null)
  const [pulseKey, setPulseKey] = useState(0)
  const sizeClass =
    size === "sm" ? "size-4" : size === "lg" ? "size-5" : "size-4"
  const interactive = !readOnly && onChange
  const displayValue = interactive ? (hoverValue ?? value) : value

  function handleSelect(star: number) {
    if (!interactive) return
    onChange(star)
    setPulseKey((key) => key + 1)
  }

  return (
    <div
      className="inline-flex items-center gap-0.5"
      onMouseLeave={() => setHoverValue(null)}
    >
      {[1, 2, 3, 4, 5].map((star) => {
        const filled = star <= displayValue
        const selected = star <= value
        const shouldPulse = pulseKey > 0 && selected
        const Icon = filled ? RiStarFill : RiStarLine
        return (
          <button
            key={star}
            type="button"
            disabled={!interactive}
            onClick={() => handleSelect(star)}
            onFocus={() => interactive && setHoverValue(star)}
            onBlur={() => interactive && setHoverValue(null)}
            onMouseEnter={() => interactive && setHoverValue(star)}
            className={cn(
              "-m-0.5 rounded-sm p-0.5 transition-transform duration-150 ease-out focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none",
              interactive &&
                "cursor-pointer hover:-translate-y-0.5 hover:scale-110 active:scale-95",
              !interactive && "cursor-default"
            )}
            aria-label={`${star} 星`}
            aria-pressed={interactive ? selected : undefined}
          >
            <Icon
              key={shouldPulse ? `pulse-${pulseKey}` : "idle"}
              aria-hidden="true"
              className={cn(
                sizeClass,
                "transition-[color,transform] duration-150 ease-out",
                filled ? "text-rating" : "text-rating-muted",
                shouldPulse && "animate-rating-pop"
              )}
              style={
                shouldPulse
                  ? { animationDelay: `${(star - 1) * 35}ms` }
                  : undefined
              }
            />
          </button>
        )
      })}
    </div>
  )
}

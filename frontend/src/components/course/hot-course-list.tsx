import {
  CourseCompactCard,
  CourseCompactCardSkeleton,
} from "./course-compact-card"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import { RiTrophyLine } from "@remixicon/react"
import type { HotCourseListDTO } from "@/api/course"
import { useHotCourses } from "@/hooks/use-course"

interface HotCourseListProps {
  period: "week" | "month"
  limit: number
  skeletonCount?: number
  data?: HotCourseListDTO
  isLoading?: boolean
  fetchData?: boolean
}

/**
 * 热门课程排行。
 *
 * 排名数字的表达：前三名用中等字重 + 前景色，其余用弱化色。不用奖牌色——
 * 站点主色是青绿，加一组金/银/铜会把"热度"和"评分"两种信号搅在一起，
 * 而它们衡量的是完全不同的东西。
 */
const rankStyles = {
  top: "text-foreground font-semibold",
  rest: "text-muted-foreground font-normal",
} as const

export function HotCourseList({
  period,
  limit,
  skeletonCount = 5,
  data: providedData,
  isLoading: providedIsLoading,
  fetchData = true,
}: HotCourseListProps) {
  const query = useHotCourses(period, limit, fetchData)
  const data = providedData ?? query.data
  const isLoading = providedIsLoading ?? query.isLoading

  if (isLoading) {
    return (
      <ListShell>
        {Array.from({ length: skeletonCount }).map((_, i) => (
          <div key={i} className="flex items-start gap-2 px-3 py-3">
            <div className="mt-0.5 h-3 w-4 shrink-0 animate-pulse rounded bg-muted" />
            <div className="min-w-0 flex-1">
              <CourseCompactCardSkeleton />
            </div>
          </div>
        ))}
      </ListShell>
    )
  }

  const items = data?.items ?? []
  if (items.length === 0) {
    return (
      <EmptyState
        size="sm"
        icon={<RiTrophyLine />}
        title="这个周期还没有排行"
        description="等有同学开始浏览课程后就会出现"
      />
    )
  }

  return (
    <ListShell>
      {items.map((item, i) => (
        <div key={item.course.id} className="flex items-start gap-2">
          <div className="flex w-6 shrink-0 items-center justify-center pt-3">
            <span
              className={`text-meta tabular-nums ${
                i < 3 ? rankStyles.top : rankStyles.rest
              }`}
            >
              {i + 1}
            </span>
          </div>
          <div className="min-w-0 flex-1">
            <CourseCompactCard course={item.course} />
          </div>
          <div className="flex shrink-0 items-center gap-1 pt-3 pr-3">
            <span className="text-meta text-muted-foreground tabular-nums">
              {item.score}
            </span>
          </div>
        </div>
      ))}
    </ListShell>
  )
}

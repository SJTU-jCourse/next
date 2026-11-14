import { Link } from "@tanstack/react-router"
import type { ReactNode } from "react"
import { RatingDisplay } from "./rating-display"
import { CourseBadges } from "./course-badges"
import {
  listItemInteractiveClasses,
  listItemPadding,
} from "@/components/common/list-item-styles"
import { cn } from "@/lib/utils"
import type { CourseListItemDTO } from "@/api/course"

interface CourseCardProps {
  course: CourseListItemDTO
  /** 右侧附加操作，例如"取消关注"。传了以后整条不再可点击。 */
  action?: ReactNode
}

/**
 * 课程条目内容。字段顺序按决策重要性排：先能认出是哪门课（课程号/教师/名称），
 * 再看学院和学分，最后看评分。评分右对齐成独立视觉列，方便纵向扫读比较。
 */
function CourseCardContent({ course }: { course: CourseListItemDTO }) {
  return (
    <div className="flex min-w-0 items-start gap-4">
      <div className="min-w-0 flex-1 space-y-1.5">
        <div className="flex min-w-0 items-baseline gap-2">
          <span className="shrink-0 font-mono text-meta text-muted-foreground tabular-nums">
            {course.code}
          </span>
          <span className="min-w-0 truncate text-meta text-muted-foreground">
            {course.main_teacher.name}
          </span>
        </div>
        <div className="text-item-title wrap-break-word">{course.name}</div>
        <div className="text-meta text-muted-foreground">
          {course.department}
        </div>
        <CourseBadges
          credit={course.credit}
          language={course.language}
          categories={course.categories}
          categoryLimit={2}
          className="pt-0.5"
        />
      </div>
      <RatingDisplay
        rating={course.rating}
        layout="stack"
        className="shrink-0 pt-0.5"
      />
    </div>
  )
}

export function CourseCard({ course, action }: CourseCardProps) {
  const params = { courseID: String(course.id) }

  if (action) {
    return (
      <div className={cn("flex items-center gap-3", listItemPadding)}>
        <Link
          to="/course/$courseID"
          params={params}
          className="min-w-0 flex-1 rounded-sm focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          <CourseCardContent course={course} />
        </Link>
        <div className="flex shrink-0 flex-col items-end gap-2 self-center">
          {action}
        </div>
      </div>
    )
  }

  return (
    <Link
      to="/course/$courseID"
      params={params}
      className={cn(listItemPadding, listItemInteractiveClasses)}
    >
      <CourseCardContent course={course} />
    </Link>
  )
}

/**
 * 骨架屏。padding 与 `CourseCard` 共用同一常量，行高按真实卡片的结构逐行对齐，
 * 保证加载完成时不发生位移。
 */
export function CourseCardSkeleton() {
  return (
    <div className={listItemPadding}>
      <div className="flex min-w-0 items-start gap-4">
        <div className="min-w-0 flex-1 space-y-1.5">
          <div className="flex items-baseline gap-2">
            <SkeletonLine className="h-3" style={{ width: "3.5rem" }} />
            <SkeletonLine className="h-3" style={{ width: "3rem" }} />
          </div>
          <SkeletonLine className="h-4" style={{ width: "60%" }} />
          <SkeletonLine className="h-3" style={{ width: "7rem" }} />
          <div className="flex gap-1.5 pt-0.5">
            <SkeletonLine
              className="h-5 rounded-sm"
              style={{ width: "3.5rem" }}
            />
            <SkeletonLine
              className="h-5 rounded-sm"
              style={{ width: "2.5rem" }}
            />
          </div>
        </div>
        <div className="flex shrink-0 flex-col items-end gap-1">
          <SkeletonLine className="h-3" style={{ width: "4rem" }} />
          <SkeletonLine className="h-3" style={{ width: "3rem" }} />
        </div>
      </div>
    </div>
  )
}

function SkeletonLine({
  className,
  style,
}: {
  className?: string
  style?: React.CSSProperties
}) {
  return (
    <div
      className={cn("animate-pulse rounded bg-muted", className)}
      style={style}
    />
  )
}

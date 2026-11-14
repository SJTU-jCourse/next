import { Link } from "@tanstack/react-router"
import { RatingDisplay } from "./rating-display"
import { TitleBadge } from "@/components/ui/title-badge"
import {
  listItemInteractiveClasses,
  listItemPadding,
} from "@/components/common/list-item-styles"
import { cn, displayTeacherTitle } from "@/lib/utils"
import type { CourseListItemDTO } from "@/api/course"

interface CourseCompactCardProps {
  course: CourseListItemDTO
  bordered?: boolean
}

/**
 * 紧凑课程条目（侧栏、关注列表用）。只保留识别所需的最少字段：
 * 课程号 + 教师 + 课程名，评分右对齐。
 */
export function CourseCompactCard({ course }: CourseCompactCardProps) {
  return (
    <Link
      to="/course/$courseID"
      params={{ courseID: String(course.id) }}
      className={cn(listItemPadding, listItemInteractiveClasses)}
    >
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex items-baseline gap-1.5 text-meta text-muted-foreground">
            <span className="shrink-0 font-mono tabular-nums">
              {course.code}
            </span>
            <span className="min-w-0 truncate">{course.main_teacher.name}</span>
          </div>
          <div className="text-item-title wrap-break-word">{course.name}</div>
        </div>
        <RatingDisplay
          rating={course.rating}
          layout="stack"
          className="shrink-0"
        />
      </div>
    </Link>
  )
}

interface SameCodeCourseCardProps {
  course: CourseListItemDTO
}

/**
 * 同课号不同教师的条目。这里的主体是教师而不是课程，
 * 所以教师名占一级位置，课程号退到上方小字。
 */
export function SameCodeCourseCard({ course }: SameCodeCourseCardProps) {
  const teacherTitle = displayTeacherTitle(course.main_teacher.title)

  return (
    <Link
      to="/course/$courseID"
      params={{ courseID: String(course.id) }}
      className={cn(listItemPadding, listItemInteractiveClasses)}
    >
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex items-baseline gap-1.5 text-item-title">
            <span>{course.main_teacher.name}</span>
            {teacherTitle && <TitleBadge>{teacherTitle}</TitleBadge>}
          </div>
          <div className="text-meta text-muted-foreground">
            {course.department}
          </div>
        </div>
        <RatingDisplay
          rating={course.rating}
          layout="stack"
          className="shrink-0"
        />
      </div>
    </Link>
  )
}

/** 紧凑列表的骨架屏，与 `CourseCompactCard` 两行结构对齐。 */
export function CourseCompactCardSkeleton() {
  return (
    <div className={listItemPadding}>
      <div className="flex items-start gap-3">
        <div className="min-w-0 flex-1 space-y-1.5">
          <div className="h-3 w-24 animate-pulse rounded bg-muted" />
          <div className="h-4 w-3/4 animate-pulse rounded bg-muted" />
        </div>
        <div className="flex shrink-0 flex-col items-end gap-1">
          <div className="h-3 w-14 animate-pulse rounded bg-muted" />
          <div className="h-3 w-10 animate-pulse rounded bg-muted" />
        </div>
      </div>
    </div>
  )
}

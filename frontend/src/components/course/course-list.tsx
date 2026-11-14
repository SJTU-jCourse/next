import type { ReactNode } from "react"
import { CourseCard, CourseCardSkeleton } from "./course-card"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import { RiBookOpenLine } from "@remixicon/react"
import type { CourseListItemDTO } from "@/api/course"

interface CourseListProps {
  courses: CourseListItemDTO[]
  isLoading?: boolean
  renderAction?: (course: CourseListItemDTO) => ReactNode
  skeletonCount?: number
  /** 筛选结果为空时的文案。不同页面语境不同，交给调用方定。 */
  emptyTitle?: string
  emptyDescription?: ReactNode
  emptyAction?: ReactNode
}

export function CourseList({
  courses,
  isLoading,
  renderAction,
  skeletonCount = 6,
  emptyTitle = "没有符合条件的课程",
  emptyDescription = "试试放宽筛选条件，或换一个关键词",
  emptyAction,
}: CourseListProps) {
  if (isLoading) {
    return (
      <ListShell>
        {Array.from({ length: skeletonCount }).map((_, i) => (
          <CourseCardSkeleton key={i} />
        ))}
      </ListShell>
    )
  }

  if (courses.length === 0) {
    return (
      <EmptyState
        icon={<RiBookOpenLine />}
        title={emptyTitle}
        description={emptyDescription}
        action={emptyAction}
      />
    )
  }

  return (
    <ListShell>
      {courses.map((course) => (
        <CourseCard
          key={course.id}
          course={course}
          action={renderAction?.(course)}
        />
      ))}
    </ListShell>
  )
}

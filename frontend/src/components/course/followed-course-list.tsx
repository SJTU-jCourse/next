import {
  CourseCompactCard,
  CourseCompactCardSkeleton,
} from "./course-compact-card"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import { RiStarLine } from "@remixicon/react"
import { useAuth } from "@/contexts/auth-context"
import { useFollowedCourses } from "@/hooks/use-course"

interface FollowedCourseListProps {
  limit?: number
  skeletonCount?: number
}

export function FollowedCourseList({
  limit = 10,
  skeletonCount = 5,
}: FollowedCourseListProps) {
  const { user, isLoading: authLoading } = useAuth()
  const { data, isLoading } = useFollowedCourses(
    { page: 1, page_size: limit },
    !!user
  )

  if (authLoading || (!!user && isLoading)) {
    return (
      <ListShell>
        {Array.from({ length: skeletonCount }).map((_, i) => (
          <CourseCompactCardSkeleton key={i} />
        ))}
      </ListShell>
    )
  }

  if (!user) {
    return (
      <EmptyState
        size="sm"
        icon={<RiStarLine />}
        title="登录后可以看到关注的课程"
        description="关注一门课会在开新课或有点评时提醒你"
      />
    )
  }

  const courses = data?.items ?? []
  if (courses.length === 0) {
    return (
      <EmptyState
        size="sm"
        icon={<RiStarLine />}
        title="还没有关注任何课程"
        description="在课程页把关心的课标为「关注」，它们会出现在这里"
      />
    )
  }

  return (
    <ListShell>
      {courses.map((course) => (
        <CourseCompactCard key={course.id} course={course} />
      ))}
    </ListShell>
  )
}

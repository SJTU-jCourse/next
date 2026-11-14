import { Link } from "@tanstack/react-router"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { CourseBadges, CourseSemesterBadge } from "./course-badges"
import { RatingDisplay } from "./rating-display"
import { EmptyState } from "@/components/common/empty-state"
import { listItemPadding } from "@/components/common/list-item-styles"
import { ListShell } from "@/components/common/list-shell"
import { RiBookMarkedLine, RiDeleteBinLine } from "@remixicon/react"
import { cn } from "@/lib/utils"
import { useDeleteCourseEnrollment } from "@/hooks/use-course"
import type { CourseEnrollmentDTO } from "@/api/course"

interface CourseEnrollmentListProps {
  enrollments: CourseEnrollmentDTO[]
  isLoading?: boolean
}

/** 与 `EnrollmentRow` 逐行对齐的骨架屏。 */
function CourseEnrollmentSkeleton() {
  return (
    <div className={listItemPadding}>
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1 space-y-1.5">
          <div className="h-3 w-32 animate-pulse rounded bg-muted" />
          <div className="h-4 w-2/3 animate-pulse rounded bg-muted" />
          <div className="h-5 w-40 animate-pulse rounded-sm bg-muted" />
        </div>
        <div className="flex shrink-0 flex-col items-end gap-1">
          <div className="h-3 w-14 animate-pulse rounded bg-muted" />
          <div className="h-3 w-10 animate-pulse rounded bg-muted" />
        </div>
      </div>
    </div>
  )
}

export function CourseEnrollmentList({
  enrollments,
  isLoading,
}: CourseEnrollmentListProps) {
  const deleteMutation = useDeleteCourseEnrollment()

  if (isLoading) {
    return (
      <ListShell>
        {Array.from({ length: 6 }).map((_, i) => (
          <CourseEnrollmentSkeleton key={i} />
        ))}
      </ListShell>
    )
  }

  if (enrollments.length === 0) {
    return (
      <EmptyState
        icon={<RiBookMarkedLine />}
        title="还没有选课记录"
        description="点「同步课表」可以用 jAccount 导入本学期的选课"
      />
    )
  }

  return (
    <ListShell>
      {enrollments.map((enrollment) => {
        const course = enrollment.course
        return (
          <div
            key={enrollment.id}
            className={cn("group flex items-center gap-3", listItemPadding)}
          >
            <Link
              to="/course/$courseID"
              params={{ courseID: String(course.id) }}
              className="min-w-0 flex-1 space-y-1.5 rounded-sm focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              <div className="flex min-w-0 items-baseline gap-2 text-meta text-muted-foreground">
                <span className="shrink-0 font-mono tabular-nums">
                  {course.code}
                </span>
                <span className="min-w-0 truncate">
                  {course.main_teacher.name}
                </span>
              </div>
              <div className="text-item-title wrap-break-word transition-colors group-hover:text-primary">
                {course.name}
              </div>
              <div className="flex flex-wrap items-center gap-1.5">
                <CourseSemesterBadge semester={enrollment.semester} />
                <CourseBadges
                  credit={course.credit}
                  language={course.language}
                  categories={course.categories}
                  categoryLimit={2}
                />
              </div>
            </Link>
            <RatingDisplay
              rating={course.rating}
              layout="stack"
              className="shrink-0"
            />
            <AlertDialog>
              <AlertDialogTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon-sm"
                  className="shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100 hover:bg-destructive/10 hover:text-destructive focus-visible:opacity-100"
                  aria-label={`删除 ${course.name} 的选课记录`}
                >
                  <RiDeleteBinLine />
                </Button>
              </AlertDialogTrigger>
              <AlertDialogContent size="sm">
                <AlertDialogHeader>
                  <AlertDialogTitle>删除选课记录</AlertDialogTitle>
                  <AlertDialogDescription>
                    将删除 {course.name} {enrollment.semester}{" "}
                    的选课记录。这与课程本身和他人点评无关。
                  </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                  <AlertDialogCancel>取消</AlertDialogCancel>
                  <AlertDialogAction
                    variant="destructive"
                    onClick={() => deleteMutation.mutate(enrollment.id)}
                  >
                    删除
                  </AlertDialogAction>
                </AlertDialogFooter>
              </AlertDialogContent>
            </AlertDialog>
          </div>
        )
      })}
    </ListShell>
  )
}

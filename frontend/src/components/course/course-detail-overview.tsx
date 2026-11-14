import { Link } from "@tanstack/react-router"
import { RiMailLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
import { CourseHeaderMeta } from "./course-header-meta"
import { CourseNotificationControl } from "./course-notification-control"
import { RatingDistribution } from "./rating-distribution"
import { CourseBadge, CourseBadges, CourseSemesterBadge } from "./course-badges"
import {
  CourseModeratorRemark,
  CourseModeratorRemarkButton,
} from "./course-detail-moderator-remark"
import type { CourseDetailDTO } from "@/api/course"

interface CourseDetailOverviewProps {
  course: CourseDetailDTO
  courseSemesters: string[]
  selectedSemesters: string[]
  feedbackMailto: string
  isAdmin: boolean
}

/**
 * 课程详情页头部信息区。
 *
 * 左栏是"这是什么课"（教师、学分、语言、单位、年级、学期），
 * 右栏是"大家怎么评价"（评分分布）。两栏之间用一条细竖线分隔，
 * 不用 Card 包评分——卡片会给它一个不属于它的边界感，
 * 让读者以为可以在这个框里做操作。
 */
export function CourseDetailOverview({
  course,
  courseSemesters,
  selectedSemesters,
  feedbackMailto,
  isAdmin,
}: CourseDetailOverviewProps) {
  const teacherGroup = course.teacher_group ?? []

  return (
    <div className="space-y-5">
      <CourseHeaderMeta course={course} />

      <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_18rem] md:items-start md:gap-8">
        <div className="space-y-3.5">
          <CourseBadges
            credit={course.credit}
            language={course.language}
            categories={course.categories}
          />

          <MetaRow label="开课单位">{course.department}</MetaRow>

          {course.target_years && course.target_years.length > 0 && (
            <MetaRow label="面向年级">
              <div className="flex flex-wrap items-center gap-1.5">
                {course.target_years.map((targetYear) => (
                  <CourseBadge key={targetYear}>{targetYear}</CourseBadge>
                ))}
              </div>
            </MetaRow>
          )}

          {teacherGroup.length > 1 && (
            <MetaRow label="合上教师">
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                {teacherGroup.map((teacher, index) => (
                  <span key={teacher.id} className="inline-flex items-baseline">
                    {index > 0 && (
                      <span
                        aria-hidden="true"
                        className="mr-2 text-muted-foreground/40"
                      >
                        /
                      </span>
                    )}
                    <Link
                      to="/teacher/$teacherID"
                      params={{ teacherID: String(teacher.id) }}
                      className="rounded-sm font-medium transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
                    >
                      {teacher.name}
                    </Link>
                  </span>
                ))}
              </div>
            </MetaRow>
          )}

          {courseSemesters.length > 0 && (
            <MetaRow label="开课学期">
              <div className="flex flex-wrap items-center gap-1.5">
                {courseSemesters.map((semester) => (
                  <CourseSemesterBadge key={semester} semester={semester} />
                ))}
              </div>
            </MetaRow>
          )}

          <CourseModeratorRemark course={course} />

          {selectedSemesters.length > 0 && (
            <MetaRow label="已选学期">
              <div className="flex flex-wrap items-center gap-1.5">
                {selectedSemesters.map((semester) => (
                  <CourseSemesterBadge key={semester} semester={semester} />
                ))}
                <Button
                  asChild
                  variant="link"
                  size="sm"
                  className="h-auto p-0 text-meta"
                >
                  <Link to="/course/mine" search={{ type: "enrolled" }}>
                    查看全部
                  </Link>
                </Button>
              </div>
            </MetaRow>
          )}

          <div className="flex flex-wrap items-center gap-2 pt-1">
            <CourseNotificationControl
              courseID={course.id}
              level={course.notification_level}
            />
            <Button
              asChild
              size="sm"
              variant="ghost"
              className="text-muted-foreground"
            >
              <a href={feedbackMailto}>
                <RiMailLine data-icon="inline-start" />
                反馈信息有误
              </a>
            </Button>
            {isAdmin && <CourseModeratorRemarkButton course={course} />}
          </div>
        </div>

        <div className="md:border-l md:pl-8">
          <RatingDistribution rating={course.rating} />
        </div>
      </div>
    </div>
  )
}

/**
 * 元信息行。label 定宽左对齐，value 左对齐成同一列——
 * 详情页的信息是"查表"性质，纵向对齐比横向紧凑更重要。
 */
function MetaRow({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <div className="flex items-baseline gap-3 text-sm">
      <span className="w-16 shrink-0 text-meta text-muted-foreground">
        {label}
      </span>
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  )
}

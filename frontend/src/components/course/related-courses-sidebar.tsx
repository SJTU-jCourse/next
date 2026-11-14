import { CourseCompactCard, SameCodeCourseCard } from "./course-compact-card"
import { byRatingDesc } from "./course-detail-utils"
import { SectionHeader } from "@/components/common/section-header"
import type { CourseDetailDTO } from "@/api/course"

/**
 * 课程详情页右栏：同课号的其他教师、同教师的其他课。
 *
 * 这两块是"你可能还想看"，视觉权重必须明显低于左侧正文。
 * 因此不套 Card，只用分节标题 + 分隔线列表。
 */
export function RelatedCoursesSidebar({ course }: { course: CourseDetailDTO }) {
  return (
    <aside className="space-y-8">
      {course.same_code_courses.length > 0 && (
        <section>
          <SectionHeader title={`其他教师的${course.name}`} className="mb-3" />
          <div className="divide-y border-t">
            {[...course.same_code_courses].sort(byRatingDesc).map((c) => (
              <SameCodeCourseCard key={c.id} course={c} />
            ))}
          </div>
        </section>
      )}

      {course.same_teacher_courses.length > 0 && (
        <section>
          <SectionHeader
            title={`${course.main_teacher.name}的其他课`}
            className="mb-3"
          />
          <div className="divide-y border-t">
            {[...course.same_teacher_courses].sort(byRatingDesc).map((c) => (
              <CourseCompactCard key={c.id} course={c} />
            ))}
          </div>
        </section>
      )}
    </aside>
  )
}

import { Link } from "@tanstack/react-router"

import { TitleBadge } from "@/components/ui/title-badge"
import type { TeacherDTO } from "@/api/types"
import { cn, displayTeacherTitle } from "@/lib/utils"

interface CourseHeaderMetaCourse {
  code: string
  name: string
  main_teacher: TeacherDTO
}

interface CourseHeaderMetaProps {
  course: CourseHeaderMetaCourse
  className?: string
}

/**
 * 课程详情页标题区。
 *
 * 课程名是页面的语义主标题；课程号跟随其后、用等宽小字，因为读者通常是
 * "已经知道课程号，来确认课程名"。教师名做成可点击的主色链接（而不是
 * 纯文本），因为从课程跳到教师是这条信息最常用的去向。
 */
export function CourseHeaderMeta({ course, className }: CourseHeaderMetaProps) {
  const teacherTitle = displayTeacherTitle(course.main_teacher.title)

  return (
    <header className={cn("space-y-2", className)}>
      <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h1 className="text-page-title">{course.name}</h1>
        <span className="font-mono text-meta text-muted-foreground tabular-nums">
          {course.code}
        </span>
      </div>
      <div className="flex items-baseline gap-1.5">
        <Link
          to="/teacher/$teacherID"
          params={{ teacherID: String(course.main_teacher.id) }}
          className="rounded-sm font-medium transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-ring/50 focus-visible:outline-none"
        >
          {course.main_teacher.name}
        </Link>
        {teacherTitle && <TitleBadge>{teacherTitle}</TitleBadge>}
      </div>
    </header>
  )
}

import { Link } from "@tanstack/react-router"
import { TitleBadge } from "@/components/ui/title-badge"
import {
  listItemInteractiveClasses,
  listItemPadding,
} from "@/components/common/list-item-styles"
import { cn, displayTeacherTitle } from "@/lib/utils"
import type { TeacherDTO } from "@/api/teacher"

interface TeacherCardProps {
  teacher: TeacherDTO
}

/**
 * 教师条目。教师名是唯一的一级信息，工号和职称都退成辅助。
 * 姓名字号比课程名略大一点——教师页的扫读目标就是"找到这个人"。
 */
export function TeacherCard({ teacher }: TeacherCardProps) {
  const teacherTitle = displayTeacherTitle(teacher.title)

  return (
    <Link
      to="/teacher/$teacherID"
      params={{ teacherID: String(teacher.id) }}
      className={cn(listItemPadding, listItemInteractiveClasses)}
    >
      <div className="space-y-1">
        <div className="flex items-baseline gap-1.5 text-item-title">
          <span>{teacher.name}</span>
          {teacherTitle && <TitleBadge>{teacherTitle}</TitleBadge>}
        </div>
        <div className="flex items-center gap-2 text-meta text-muted-foreground">
          <span className="font-mono tabular-nums">{teacher.code}</span>
          {teacher.department && (
            <>
              <span aria-hidden="true">·</span>
              <span>{teacher.department}</span>
            </>
          )}
        </div>
      </div>
    </Link>
  )
}

/** 与 `TeacherCard` 逐行对齐的骨架屏。 */
export function TeacherCardSkeleton() {
  return (
    <div className={listItemPadding}>
      <div className="space-y-1.5">
        <div className="h-5 w-32 animate-pulse rounded bg-muted" />
        <div className="h-3 w-44 animate-pulse rounded bg-muted" />
      </div>
    </div>
  )
}

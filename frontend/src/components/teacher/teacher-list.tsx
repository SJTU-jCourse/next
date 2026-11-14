import { RiUserSearchLine } from "@remixicon/react"
import { TeacherCard, TeacherCardSkeleton } from "./teacher-card"
import { EmptyState } from "@/components/common/empty-state"
import { ListShell } from "@/components/common/list-shell"
import type { TeacherDTO } from "@/api/teacher"

interface TeacherListProps {
  teachers: TeacherDTO[]
  isLoading?: boolean
  emptyTitle?: string
  emptyDescription?: string
}

export function TeacherList({
  teachers,
  isLoading,
  emptyTitle = "没有符合条件的教师",
  emptyDescription = "试试换个关键词或放宽筛选条件",
}: TeacherListProps) {
  if (isLoading) {
    return (
      <ListShell>
        {Array.from({ length: 6 }).map((_, i) => (
          <TeacherCardSkeleton key={i} />
        ))}
      </ListShell>
    )
  }

  if (teachers.length === 0) {
    return (
      <EmptyState
        icon={<RiUserSearchLine />}
        title={emptyTitle}
        description={emptyDescription}
      />
    )
  }

  return (
    <ListShell>
      {teachers.map((teacher) => (
        <TeacherCard key={teacher.id} teacher={teacher} />
      ))}
    </ListShell>
  )
}

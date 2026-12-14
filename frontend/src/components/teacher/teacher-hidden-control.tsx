import { useState } from "react"
import { RiEyeLine, RiEyeOffLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
import { HideEntityDialog } from "@/components/common/hide-entity-dialog"
import { useHideTeacher, useUnhideTeacher } from "@/hooks/use-teacher"
import type { TeacherDTO } from "@/api/teacher"

export function TeacherHiddenBanner({ teacher }: { teacher: TeacherDTO }) {
  if (!teacher.hidden_at) return null

  return (
    <section className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-100">
      <span className="font-medium">该教师的所有课程已从公开列表隐藏</span>
      <span>（原因：{(teacher.hidden_reason ?? "").trim() || "未填写"}）</span>
    </section>
  )
}

export function TeacherHiddenButton({ teacher }: { teacher: TeacherDTO }) {
  const [open, setOpen] = useState(false)
  const hidden = Boolean(teacher.hidden_at)
  const hideMutation = useHideTeacher()
  const unhideMutation = useUnhideTeacher()

  return (
    <>
      <Button
        type="button"
        variant="outline"
        size="sm"
        className="h-8 px-2 text-muted-foreground hover:text-foreground"
        onClick={() => setOpen(true)}
        aria-label={hidden ? "恢复教师课程显示" : "隐藏该教师所有课程"}
        title={hidden ? "恢复教师课程显示" : "隐藏该教师所有课程"}
      >
        {hidden ? (
          <RiEyeLine data-icon="inline-start" />
        ) : (
          <RiEyeOffLine data-icon="inline-start" />
        )}
        {hidden ? "恢复显示" : "隐藏该教师所有课程"}
      </Button>
      <HideEntityDialog
        open={open}
        onOpenChange={setOpen}
        hidden={hidden}
        hiddenReason={teacher.hidden_reason}
        hideTitle="隐藏该教师所有课程"
        hideDescription={`${teacher.name} 的所有主讲课程将从课程列表、搜索、热门、公开评价流和相关课程中隐藏；通过 URL 仍可访问教师、课程详情和评价。`}
        unhideTitle="恢复教师课程显示"
        unhideDescription={`${teacher.name} 的主讲课程将重新出现在公开列表中，但单独隐藏的课程仍保持隐藏。`}
        reasonPlaceholder="例如：应教师要求隐藏其所有课程"
        hideSubmitLabel="隐藏该教师所有课程"
        unhideSubmitLabel="恢复显示"
        onHide={(reason) =>
          hideMutation.mutateAsync({ teacherID: teacher.id, cmd: { reason } })
        }
        onUnhide={() => unhideMutation.mutateAsync(teacher.id)}
      />
    </>
  )
}

import { useState } from "react"
import { RiEyeLine, RiEyeOffLine } from "@remixicon/react"
import { Button } from "@/components/ui/button"
import { HideEntityDialog } from "@/components/common/hide-entity-dialog"
import { useHideCourse, useUnhideCourse } from "@/hooks/use-course"
import type { CourseDetailDTO } from "@/api/course"

export function CourseHiddenBanner({ course }: { course: CourseDetailDTO }) {
  const hasHiddenCourse = Boolean(course.hidden_at)
  const hasHiddenTeacher = Boolean(course.teacher_hidden_at)
  if (!hasHiddenCourse && !hasHiddenTeacher) return null

  return (
    <section className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-950 dark:border-amber-900/60 dark:bg-amber-950/30 dark:text-amber-100">
      <div className="space-y-1">
        {hasHiddenCourse && (
          <div>
            <span className="font-medium">该课程已从公开列表隐藏</span>
            <span>
              （原因：{(course.hidden_reason ?? "").trim() || "未填写"}）
            </span>
          </div>
        )}
        {hasHiddenTeacher && (
          <div>
            <span className="font-medium">主讲教师已隐藏</span>
            <span>
              ，该课程不会出现在公开列表中（原因：
              {(course.teacher_hidden_reason ?? "").trim() || "未填写"}）
            </span>
          </div>
        )}
      </div>
    </section>
  )
}

export function CourseHiddenButton({ course }: { course: CourseDetailDTO }) {
  const [open, setOpen] = useState(false)
  const hidden = Boolean(course.hidden_at)
  const hideMutation = useHideCourse()
  const unhideMutation = useUnhideCourse()

  return (
    <>
      <Button
        type="button"
        variant="outline"
        size="sm"
        className="h-8 px-2 text-muted-foreground hover:text-foreground"
        onClick={() => setOpen(true)}
        aria-label={hidden ? "恢复课程显示" : "隐藏课程"}
        title={hidden ? "恢复课程显示" : "隐藏课程"}
      >
        {hidden ? (
          <RiEyeLine data-icon="inline-start" />
        ) : (
          <RiEyeOffLine data-icon="inline-start" />
        )}
        {hidden ? "恢复显示" : "隐藏课程"}
      </Button>
      <HideEntityDialog
        open={open}
        onOpenChange={setOpen}
        hidden={hidden}
        hiddenReason={course.hidden_reason}
        hideTitle="隐藏课程"
        hideDescription={`${course.code} ${course.name} 将从课程列表、搜索、热门、公开评价流和相关课程中隐藏；通过 URL 仍可访问课程详情和评价。`}
        unhideTitle="恢复课程显示"
        unhideDescription={`${course.code} ${course.name} 将重新出现在公开列表中。`}
        reasonPlaceholder="例如：应教师要求隐藏该课程"
        hideSubmitLabel="隐藏课程"
        unhideSubmitLabel="恢复显示"
        onHide={(reason) =>
          hideMutation.mutateAsync({ courseID: course.id, cmd: { reason } })
        }
        onUnhide={() => unhideMutation.mutateAsync(course.id)}
      />
    </>
  )
}

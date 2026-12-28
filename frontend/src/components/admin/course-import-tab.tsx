import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { importCourses } from "@/api/course-import"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"

export function CourseImportTab() {
  const [semester, setSemester] = useState("")
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: importCourses,
    onSuccess: () => {
      void queryClient.invalidateQueries()
    },
  })

  return (
    <form
      className="max-w-lg space-y-5 py-4"
      onSubmit={(event) => {
        event.preventDefault()
        if (!mutation.isPending)
          mutation.mutate(new FormData(event.currentTarget))
      }}
    >
      <div className="space-y-2">
        <Label htmlFor="course-csv">课程 CSV 文件</Label>
        <Input
          id="course-csv"
          name="file"
          type="file"
          required
          accept=".csv"
          disabled={mutation.isPending}
          onChange={(event) => {
            mutation.reset()
            const file = event.target.files?.[0]
            setSemester(
              file?.name.match(/^(\d{4}-\d{4}-[123])\.csv$/i)?.[1] ?? ""
            )
          }}
        />
        <p className="text-sm text-muted-foreground">
          请上传 UTF-8 编码的教务导出文件，大小不超过 10 MB。
        </p>
      </div>
      <div className="space-y-2">
        <Label htmlFor="course-semester">导入学期</Label>
        <Input
          id="course-semester"
          name="semester"
          value={semester}
          required
          pattern="[0-9]{4}-[0-9]{4}-[123]"
          placeholder="2025-2026-1"
          disabled={mutation.isPending}
          onChange={(event) => {
            mutation.reset()
            setSemester(event.target.value)
          }}
        />
        <p className="text-sm text-muted-foreground">
          相同课程号和主讲教师的记录会合并。重复导入会更新该学期的开课信息。
        </p>
      </div>
      <Button type="submit" disabled={mutation.isPending}>
        {mutation.isPending ? "正在导入…" : "导入课程"}
      </Button>
      {mutation.error && (
        <p role="alert" className="text-sm text-destructive">
          {mutation.error.message}
        </p>
      )}
      {mutation.data && (
        <div role="status" className="space-y-1 text-sm">
          <p>
            {semester} 学期共读取 {mutation.data.rows} 行，导入{" "}
            {mutation.data.courses} 门课程。
          </p>
          {mutation.data.skipped_rows > 0 && (
            <p className="text-amber-700 dark:text-amber-400">
              有 {mutation.data.skipped_rows} 行未匹配到主讲教师，已跳过。
            </p>
          )}
        </div>
      )}
    </form>
  )
}

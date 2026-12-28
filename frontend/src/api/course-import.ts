import { apiClient } from "./client"
import { BASE_URL } from "./constants"

interface CourseImportResult {
  rows: number
  courses: number
  skipped_rows: number
}

export function importCourses(body: FormData) {
  return apiClient<CourseImportResult>(`${BASE_URL}/admin/course/import`, {
    method: "POST",
    body,
  })
}

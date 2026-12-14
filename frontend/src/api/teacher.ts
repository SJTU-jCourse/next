import type { PaginatedResult } from "./types"
import type { CourseListItemDTO } from "./course"
import { apiClient } from "./client"
import { BASE_URL } from "./constants"
import { buildQuery } from "./query"

export interface FilterItem {
  name: string
  count: number
}

export interface TeacherFilters {
  departments?: FilterItem[]
  titles?: FilterItem[]
}

export interface TeacherDTO {
  id: number
  code: string
  name: string
  department: string
  title?: string
  hidden_at?: string | null
  hidden_reason?: string
}

export interface HideTeacherCommand {
  reason: string
}

export interface TeacherListFilter {
  department?: string
  title?: string
  q?: string
  page?: number
  page_size?: number
  [key: string]: unknown
}

const teacherQueryOptions = { trimKeys: ["q"] }

export function getTeacherFilters(): Promise<TeacherFilters> {
  return apiClient(`${BASE_URL}/teacher/filter`)
}

export function listTeachers(
  filter: TeacherListFilter = {}
): Promise<PaginatedResult<TeacherDTO>> {
  return apiClient(
    `${BASE_URL}/teacher/${buildQuery(filter, teacherQueryOptions)}`
  )
}

export function getTeacher(teacherID: number): Promise<TeacherDTO> {
  return apiClient(`${BASE_URL}/teacher/${teacherID}`)
}

export function listTeacherCourses(
  teacherID: number,
  filter: Record<string, unknown> = {}
): Promise<PaginatedResult<CourseListItemDTO>> {
  return apiClient(
    `${BASE_URL}/teacher/${teacherID}/course${buildQuery(filter, teacherQueryOptions)}`
  )
}

export function hideTeacher(
  teacherID: number,
  cmd: HideTeacherCommand
): Promise<{ message: string }> {
  return apiClient(`${BASE_URL}/teacher/${teacherID}/hidden`, {
    method: "PUT",
    body: JSON.stringify(cmd),
  })
}

export function unhideTeacher(teacherID: number): Promise<{ message: string }> {
  return apiClient(`${BASE_URL}/teacher/${teacherID}/hidden`, {
    method: "DELETE",
  })
}

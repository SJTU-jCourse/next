import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query"
import {
  getTeacher,
  getTeacherFilters,
  hideTeacher,
  listTeachers,
  listTeacherCourses,
  unhideTeacher,
  type HideTeacherCommand,
  type TeacherListFilter,
} from "@/api/teacher"

export function useTeacherFilters() {
  return useQuery({
    queryKey: ["teacher-filters"],
    queryFn: getTeacherFilters,
  })
}

export function useTeachers(filter: TeacherListFilter = {}) {
  return useQuery({
    queryKey: ["teachers", filter],
    queryFn: () => listTeachers(filter),
    placeholderData: keepPreviousData,
  })
}

export function useTeacher(teacherID: number) {
  return useQuery({
    queryKey: ["teacher", teacherID],
    queryFn: () => getTeacher(teacherID),
    enabled: !!teacherID,
  })
}

export function useTeacherCourses(
  teacherID: number,
  filter: Record<string, unknown> = {}
) {
  return useQuery({
    queryKey: ["teacher-courses", teacherID, filter],
    queryFn: () => listTeacherCourses(teacherID, filter),
    enabled: !!teacherID,
    placeholderData: keepPreviousData,
  })
}

function invalidateTeacherVisibilityQueries(
  queryClient: ReturnType<typeof useQueryClient>,
  teacherID: number
) {
  void queryClient.invalidateQueries({ queryKey: ["teacher", teacherID] })
  void queryClient.invalidateQueries({ queryKey: ["teachers"] })
  void queryClient.invalidateQueries({ queryKey: ["teacher-filters"] })
  void queryClient.invalidateQueries({ queryKey: ["teacher-courses"] })
  void queryClient.invalidateQueries({ queryKey: ["course"] })
  void queryClient.invalidateQueries({ queryKey: ["courses"] })
  void queryClient.invalidateQueries({ queryKey: ["course-filters"] })
  void queryClient.invalidateQueries({ queryKey: ["hot-courses"] })
  void queryClient.invalidateQueries({ queryKey: ["reviews"] })
}

export function useHideTeacher() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: ({
      teacherID,
      cmd,
    }: {
      teacherID: number
      cmd: HideTeacherCommand
    }) => hideTeacher(teacherID, cmd),
    onSuccess: (_, { teacherID }) => {
      invalidateTeacherVisibilityQueries(queryClient, teacherID)
    },
  })
}

export function useUnhideTeacher() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (teacherID: number) => unhideTeacher(teacherID),
    onSuccess: (_, teacherID) => {
      invalidateTeacherVisibilityQueries(queryClient, teacherID)
    },
  })
}

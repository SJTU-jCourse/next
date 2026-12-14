package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"jcourse/internal/application"
	"jcourse/internal/domain/auth"
)

type TeacherController struct {
	teacherQuery *application.TeacherQueryService
	teacherCmd   *application.TeacherCommandService
	courseQuery  *application.CourseQueryService
}

func NewTeacherController(
	teacherQuery *application.TeacherQueryService,
	teacherCmd *application.TeacherCommandService,
	courseQuery *application.CourseQueryService,
) *TeacherController {
	return &TeacherController{
		teacherQuery: teacherQuery,
		teacherCmd:   teacherCmd,
		courseQuery:  courseQuery,
	}
}

func (ctrl *TeacherController) GetTeacherFilters(c *gin.Context) {
	result, err := ctrl.teacherQuery.GetTeacherFilters(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (ctrl *TeacherController) ListTeachers(c *gin.Context) {
	var f application.TeacherListFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		respondBindError(c, err)
		return
	}
	normalizePagination(&f.Page, &f.PageSize)

	result, err := ctrl.teacherQuery.ListTeachers(c.Request.Context(), f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (ctrl *TeacherController) GetTeacher(c *gin.Context) {
	teacherIDStr := c.Param("teacherID")
	teacherID, err := strconv.Atoi(teacherIDStr)
	if err != nil {
		respondBadRequest(c, "教师 ID 无效")
		return
	}

	u := auth.GetUserFromCtx(c.Request.Context())
	var result *application.TeacherDTO
	if u != nil && u.IsAdmin() {
		result, err = ctrl.teacherQuery.GetTeacherForAdmin(c.Request.Context(), teacherID)
	} else {
		result, err = ctrl.teacherQuery.GetTeacher(c.Request.Context(), teacherID)
	}
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

type hideTeacherCommand struct {
	Reason string `json:"reason"`
}

func (ctrl *TeacherController) HideTeacher(c *gin.Context) {
	teacherID, err := strconv.Atoi(c.Param("teacherID"))
	if err != nil {
		respondBadRequest(c, "教师 ID 无效")
		return
	}
	u := auth.GetUserFromCtx(c.Request.Context())
	if u == nil {
		respondUnauthorized(c)
		return
	}
	var cmd hideTeacherCommand
	if err := c.ShouldBindJSON(&cmd); err != nil {
		respondBindError(c, err)
		return
	}
	if err := ctrl.teacherCmd.HideTeacher(c.Request.Context(), u, teacherID, cmd.Reason); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (ctrl *TeacherController) UnhideTeacher(c *gin.Context) {
	teacherID, err := strconv.Atoi(c.Param("teacherID"))
	if err != nil {
		respondBadRequest(c, "教师 ID 无效")
		return
	}
	u := auth.GetUserFromCtx(c.Request.Context())
	if u == nil {
		respondUnauthorized(c)
		return
	}
	if err := ctrl.teacherCmd.UnhideTeacher(c.Request.Context(), u, teacherID); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func (ctrl *TeacherController) ListTeacherCourses(c *gin.Context) {
	teacherIDStr := c.Param("teacherID")
	teacherID, err := strconv.Atoi(teacherIDStr)
	if err != nil {
		respondBadRequest(c, "教师 ID 无效")
		return
	}

	f, ok := bindCourseListFilter(c)
	if !ok {
		return
	}

	result, err := ctrl.courseQuery.ListTeacherCourses(c.Request.Context(), teacherID, f)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"jcourse/internal/application"
	"jcourse/pkg/apperr"
	"jcourse/pkg/logx"
)

const maxCourseCSVSize = 10 << 20

func ImportCourses(command application.CourseImportCommand) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := c.Request
		req.Body = http.MaxBytesReader(c.Writer, req.Body, maxCourseCSVSize+(64<<10))
		if err := req.ParseMultipartForm(maxCourseCSVSize); err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "上传内容过大，CSV 文件不能超过 10 MB"})
			} else {
				respondBadRequest(c, "请使用 multipart/form-data 上传 CSV 文件")
			}
			return
		}
		form := req.MultipartForm
		if len(form.File["file"]) != 1 || len(form.File) != 1 {
			respondBadRequest(c, "请上传一个 CSV 文件")
			return
		}
		header := form.File["file"][0]
		if header.Size > maxCourseCSVSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "CSV 文件不能超过 10 MB"})
			return
		}
		if !strings.HasSuffix(strings.ToLower(header.Filename), ".csv") {
			respondBadRequest(c, "请选择 .csv 文件")
			return
		}
		file, err := header.Open()
		if err != nil {
			respondError(c, err)
			return
		}
		ctx := req.Context()
		defer func() {
			if err := file.Close(); err != nil {
				logx.Warn(ctx, "close course CSV", "err", err)
			}
		}()
		result, err := command.Import(ctx, strings.TrimSpace(req.PostForm.Get("semester")), file)
		if err != nil {
			if _, ok := errors.AsType[*apperr.AppError](err); !ok {
				logx.Error(ctx, "course import failed", "err", err)
			}
			respondError(c, err)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

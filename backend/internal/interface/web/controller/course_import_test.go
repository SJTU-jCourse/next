package controller

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
)

func TestCourseUpload(t *testing.T) {
	const header = "\ufeff课程号,课程名称,学分,合上教师,任课教师,开课院系,授课语言,通识课归属模块,年级\n"
	const valid = header + "CS1,算法（研）,2.5,T1/王老师/教授[计算机],,研究生院,中文,0,\"2024,2025\"\n"
	const semester = "2025-2026-1"
	for _, tc := range []struct {
		name, role, term, file, data string
		status                       int
	}{
		{"success", auth.RoleAdmin, semester, "input.csv", valid, 200},
		{"forbidden", auth.RoleUser, semester, "input.csv", valid, 403},
		{"invalid term", auth.RoleAdmin, "2025-2027-1", "input.csv", valid, 400},
		{"missing header", auth.RoleAdmin, semester, "input.csv", "课程号\nCS1", 400},
		{"no rows", auth.RoleAdmin, semester, "input.csv", header, 400},
		{"bad row", auth.RoleAdmin, semester, "input.csv", valid + "invalid\n", 400},
		{"invalid credit", auth.RoleAdmin, semester, "input.csv", strings.Replace(valid, "2.5", "NaN", 1), 400},
		{"wrong file", auth.RoleAdmin, semester, "input.xlsx", valid, 400},
		{"too large", auth.RoleAdmin, semester, "input.csv", strings.Repeat("x", maxCourseCSVSize+1), 413},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			w := multipart.NewWriter(&body)
			if err := w.WriteField("semester", tc.term); err != nil {
				t.Fatal(err)
			}
			part, err := w.CreateFormFile("file", tc.file)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write([]byte(tc.data)); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			ctx := auth.WithUser(t.Context(), &auth.User{Role: tc.role, ID: 1})
			c.Request = httptest.NewRequestWithContext(ctx, "POST", "/api/admin/course/import", &body)
			c.Request.Header.Set("Content-Type", w.FormDataContentType())
			defer func() {
				if c.Request.MultipartForm != nil {
					_ = c.Request.MultipartForm.RemoveAll()
				}
			}()
			called := false
			ImportCourses(func(_ context.Context, term string, rows []course.ImportRow) (course.ImportResult, error) {
				called = true
				if term != semester || len(rows) != 1 || rows[0].MainTeacher.Code != "T1" || rows[0].CourseName != "算法" || len(rows[0].TargetYears) != 2 || rows[0].Categories[0] != "研究生" {
					t.Fatalf("unexpected import: %s %+v", term, rows)
				}
				return course.ImportResult{Rows: 1, Courses: 1}, nil
			})(c)
			if rec.Code != tc.status || called != (tc.status == 200) {
				t.Fatalf("status=%d called=%t body=%s", rec.Code, called, rec.Body.String())
			}
		})
	}
}

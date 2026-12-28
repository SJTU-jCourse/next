package application

import (
	"bufio"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"jcourse/internal/domain/audit"
	"jcourse/internal/domain/auth"
	"jcourse/internal/domain/course"
	"jcourse/pkg/apperr"
)

type CourseImportCommand func(context.Context, string, []course.ImportRow) (course.ImportResult, error)

var semesterPattern = regexp.MustCompile(`^([0-9]{4})-([0-9]{4})-[123]$`)

func (save CourseImportCommand) Import(ctx context.Context, semester string, file io.Reader) (course.ImportResult, error) {
	var zero course.ImportResult
	actor := auth.GetUserFromCtx(ctx)
	if actor == nil {
		return zero, apperr.ErrUnauthorized
	}
	if !actor.IsAdmin() {
		return zero, apperr.Forbidden("需要管理员权限")
	}
	parts := semesterPattern.FindStringSubmatch(semester)
	if parts == nil {
		return zero, apperr.BadRequest("学期格式应为 2025-2026-1，学期序号为 1 至 3")
	}
	start, _ := strconv.Atoi(parts[1])
	end, _ := strconv.Atoi(parts[2])
	if end != start+1 {
		return zero, apperr.BadRequest("学年必须是连续的两年")
	}
	rows, err := parseCSV(file)
	if err != nil {
		return zero, apperr.BadRequest(err.Error())
	}
	result, err := save(ctx, semester, rows)
	if err != nil {
		return zero, err
	}
	audit.EnqueueLog(ctx, audit.Log{
		OccurredAt:  time.Now(),
		ActorUserID: actor.ID,
		Action:      audit.ActionCourseImport,
		TargetType:  audit.TargetTypeSemester,
		TargetID:    semester,
		Details: audit.Details{
			"courses":      result.Courses,
			"rows":         result.Rows,
			"skipped_rows": result.Skipped,
		},
	})
	return result, nil
}

var teacherPartRe = regexp.MustCompile(`^([^/]+)/([^/]+)/([^\[]+)\[([^\]]+)\]$`)

var gradSuffixRe = regexp.MustCompile(`[（(]研[）)]$`)

func parseTeacherField(raw string) []course.ImportTeacher {
	if raw == "" || raw == "0" {
		return nil
	}
	var teachers []course.ImportTeacher
	parts := strings.SplitSeq(raw, ";")
	for p := range parts {
		p = strings.TrimSpace(p)
		m := teacherPartRe.FindStringSubmatch(p)
		if m == nil {
			continue
		}
		teachers = append(teachers, course.ImportTeacher{
			Code:       strings.TrimSpace(m[1]),
			Name:       strings.TrimSpace(m[2]),
			Title:      strings.TrimSpace(m[3]),
			Department: strings.TrimSpace(m[4]),
		})
	}
	return teachers
}

func parseMainTeacher(raw string) course.ImportTeacher {
	if raw == "" {
		return course.ImportTeacher{}
	}
	parts := strings.SplitN(raw, "|", 2)
	if len(parts) == 2 {
		return course.ImportTeacher{Code: strings.TrimSpace(parts[0]), Name: strings.TrimSpace(parts[1])}
	}
	return course.ImportTeacher{Code: strings.TrimSpace(raw)}
}

func parseFloat(s string) (float32, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseFloat(s, 32)
	if err != nil {
		return 0, fmt.Errorf("parse float %q: %w", s, err)
	}
	return float32(v), nil
}

func parseList(raw string) []string {
	if raw == "" || raw == "0" {
		return nil
	}
	var result []string
	for s := range strings.SplitSeq(raw, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			result = append(result, s)
		}
	}
	return result
}

func parseCSV(f io.Reader) ([]course.ImportRow, error) {
	br := bufio.NewReader(f)
	bom, _ := br.Peek(3)
	if len(bom) >= 3 && bom[0] == 0xEF && bom[1] == 0xBB && bom[2] == 0xBF {
		if _, err := br.Discard(3); err != nil {
			return nil, fmt.Errorf("discard csv bom: %w", err)
		}
	}

	r := csv.NewReader(br)
	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("无法读取 CSV 表头")
	}

	colIndex := make(map[string]int)
	for i, h := range header {
		h = strings.TrimSpace(h)
		if _, ok := colIndex[h]; ok {
			return nil, fmt.Errorf("CSV 表头存在重复列")
		}
		colIndex[h] = i
	}

	for _, name := range []string{"课程号", "课程名称", "学分", "合上教师", "任课教师", "开课院系", "授课语言", "通识课归属模块", "年级"} {
		if _, ok := colIndex[name]; !ok {
			return nil, fmt.Errorf("CSV 缺少列「%s」，请检查表头及 UTF-8 编码", name)
		}
	}
	var rows []course.ImportRow
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("第 %d 条数据的列数或引号格式错误", len(rows)+1)
		}
		line, _ := r.FieldPos(0)
		row, err := parseCourseRecord(record, colIndex, line)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("CSV 没有课程数据")
	}
	return rows, nil
}

func parseCourseRecord(record []string, colIndex map[string]int, line int) (course.ImportRow, error) {
	for _, field := range record {
		if !utf8.ValidString(field) || strings.ContainsRune(field, 0) {
			return course.ImportRow{}, fmt.Errorf("第 %d 行编码错误，请使用 UTF-8", line)
		}
	}

	get := func(name string) string {
		if i, ok := colIndex[name]; ok && i < len(record) {
			return strings.TrimSpace(record[i])
		}
		return ""
	}

	allTeachers := parseTeacherField(get("合上教师"))
	mainTeacher := parseMainTeacher(get("任课教师"))
	credit, err := parseFloat(get("学分"))
	if err != nil || math.IsNaN(float64(credit)) || math.IsInf(float64(credit), 0) || credit < 0 {
		return course.ImportRow{}, fmt.Errorf("第 %d 行学分无效", line)
	}
	categories := parseList(get("通识课归属模块"))
	targetYears := parseList(get("年级"))
	department := get("开课院系")

	// 研究生院 → add "研究生" category
	if department == "研究生院" && !slices.Contains(categories, "研究生") {
		categories = append(categories, "研究生")
	}

	// empty main teacher → use first all-teacher
	if mainTeacher.Code == "" && len(allTeachers) > 0 {
		mainTeacher = allTeachers[0]
	}

	// strip (研) suffix from course name
	courseName := strings.TrimSpace(gradSuffixRe.ReplaceAllString(get("课程名称"), ""))

	if courseName == "" || get("课程号") == "" {
		return course.ImportRow{}, fmt.Errorf("第 %d 行缺少课程号或课程名称", line)
	}
	return course.ImportRow{
		CourseCode:  get("课程号"),
		CourseName:  courseName,
		Credit:      credit,
		Department:  department,
		Language:    get("授课语言"),
		Categories:  categories,
		TargetYears: targetYears,
		MainTeacher: mainTeacher,
		AllTeachers: allTeachers,
	}, nil
}

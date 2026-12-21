package content

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestSampleContent_KeyConsistency 合成夹具的键一致性守卫：
// 内容实体与展示投影（含示例）都在 cloud/（课程云导出）；班级与报名来自学习云导出（learn/classes.json）。
// 课程 stages 引用的课时必须存在且属于该课程；班级 course 键必须在课程云键集内。
func TestSampleContent_KeyConsistency(t *testing.T) {
	base := filepath.Join("..", "..", "..", "..", "tests", "fixtures", "sample-content")
	read := func(rel string, out any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(base, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("parse %s: %v", rel, err)
		}
	}

	var courses []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Stages []struct {
			ID        string   `json:"id"`
			Name      string   `json:"name"`
			LessonIDs []string `json:"lessonIds"`
		} `json:"stages"`
	}
	read("cloud/courses.json", &courses)
	courseKeys := make(map[string]bool, len(courses))
	for _, c := range courses {
		key := c.Name
		if key == "" {
			key = c.ID
		}
		if key == "" || c.ID == "" {
			t.Fatalf("课程缺键: %+v", c)
		}
		if courseKeys[key] {
			t.Fatalf("课程键重复: %s", key)
		}
		courseKeys[key] = true
	}

	var lessons []struct {
		ID       string `json:"id"`
		CourseID string `json:"courseId"`
	}
	read("cloud/lessons.json", &lessons)
	lessonCourse := make(map[string]string, len(lessons))
	for i, l := range lessons {
		if l.ID == "" {
			t.Fatalf("lessons[%d] 缺 id", i)
		}
		if _, ok := courseKeys[l.CourseID]; !ok {
			t.Fatalf("lessons[%d] courseId=%q 不在课程云键集", i, l.CourseID)
		}
		if _, dup := lessonCourse[l.ID]; dup {
			t.Fatalf("课时 ID 重复: %s", l.ID)
		}
		lessonCourse[l.ID] = l.CourseID
	}

	for _, c := range courses {
		for _, stage := range c.Stages {
			if stage.ID == "" || stage.Name == "" {
				t.Fatalf("课程 %s 阶段缺 id/name: %+v", c.ID, stage)
			}
			for _, lid := range stage.LessonIDs {
				courseID, ok := lessonCourse[lid]
				if !ok {
					t.Fatalf("课程 %s 阶段 %s 引用未知课时 %q", c.ID, stage.ID, lid)
				}
				if courseID != c.ID {
					t.Fatalf("课程 %s 阶段 %s 引用的课时 %q 属于 %q", c.ID, stage.ID, lid, courseID)
				}
			}
		}
	}

	var scenes []struct {
		ID       string `json:"id"`
		LessonID string `json:"lessonId"`
	}
	read("cloud/scenes.json", &scenes)
	for i, sc := range scenes {
		if sc.ID == "" {
			t.Fatalf("scenes[%d] 缺 id", i)
		}
		if _, ok := lessonCourse[sc.LessonID]; !ok {
			t.Fatalf("scenes[%d] lessonId=%q 不在课程云课时集", i, sc.LessonID)
		}
	}
	var criteria []struct {
		ID       string `json:"id"`
		LessonID string `json:"lessonId"`
	}
	read("cloud/criteria.json", &criteria)
	for i, cr := range criteria {
		if cr.ID == "" {
			t.Fatalf("criteria[%d] 缺 id", i)
		}
		if _, ok := lessonCourse[cr.LessonID]; !ok {
			t.Fatalf("criteria[%d] lessonId=%q 不在课程云课时集", i, cr.LessonID)
		}
	}

	// 班级来自学习云导出（learn/classes.json）：course 外键必须在课程云键集内。
	var classes []struct {
		ID     string `json:"id"`
		Course string `json:"course"`
	}
	read("learn/classes.json", &classes)
	for i, row := range classes {
		if _, ok := courseKeys[row.Course]; !ok {
			t.Fatalf("learn/classes.json[%d] course=%q 不在课程云键集", i, row.Course)
		}
	}
}

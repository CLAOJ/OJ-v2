package problem

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm/clause"
)

func (s *ProblemServiceTestSuite) TestUpdateProblem_ChangesCode() {
	t := s.T()
	root := t.TempDir()
	t.Chdir(t.TempDir()) // data/problems is relative to the working directory
	oldRoot := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = oldRoot })

	group := s.createTestGroup("g")
	p := s.createTestProblem("old", "Old", group.ID)
	s.createTestProblem("taken", "Taken", group.ID)
	write := func(path string) {
		s.Require().NoError(os.MkdirAll(filepath.Dir(path), 0o755))
		s.Require().NoError(os.WriteFile(path, []byte("x"), 0o644))
	}
	write(filepath.Join(root, "old", "init.yml"))
	write(filepath.Join("data", "problems", "old", "testcase", "1.in"))
	s.Require().NoError(s.database.Omit(clause.Associations).Create(&models.ProblemData{
		ProblemID: p.ID, Zipfile: "old/old_v2.zip", CustomChecker: "old/check.cpp", Generator: "old/gen.py"}).Error)
	for _, page := range []string{"p:old", "s:old", "p:older"} {
		s.Require().NoError(s.database.Omit(clause.Associations).Create(&models.Comment{AuthorID: 1, Page: page, Body: "b"}).Error)
	}
	s.Require().NoError(s.database.Create(&models.CommentLock{Page: "p:old"}).Error)

	change := func(code string) error {
		_, err := s.service.UpdateProblem(UpdateProblemRequest{ProblemCode: "old", Code: &code})
		return err
	}
	for _, bad := range []string{"", "../x", "a b", "a-b", strings.Repeat("a", 29)} {
		s.Require().ErrorIs(change(bad), ErrInvalidCode, bad)
	}
	s.Require().ErrorIs(change("taken"), ErrProblemCodeExists)

	sub := models.Submission{ProblemID: p.ID, Status: "QU"}
	s.Require().NoError(s.database.Omit(clause.Associations).Create(&sub).Error)
	s.Require().ErrorIs(change("new"), ErrProblemJudging)
	s.Require().NoError(s.database.Model(&sub).Update("status", "D").Error)

	// Leftover files of a deleted problem: nothing changes, in the DB or on disk.
	write(filepath.Join(root, "left", "init.yml"))
	s.Require().ErrorIs(change("left"), ErrCodeFilesExist)
	s.Require().FileExists(filepath.Join(root, "old", "init.yml"))
	s.Require().FileExists(filepath.Join("data", "problems", "old", "testcase", "1.in"))

	s.Require().NoError(change("old"), "the form resends the same code")
	code := "new"
	got, err := s.service.UpdateProblem(UpdateProblemRequest{ProblemCode: "old", Code: &code})
	s.Require().NoError(err)
	s.Require().Equal("new", got.Code)
	s.Require().FileExists(filepath.Join(root, "new", "init.yml"))
	s.Require().NoDirExists(filepath.Join(root, "old"))
	s.Require().FileExists(filepath.Join("data", "problems", "new", "testcase", "1.in"))

	var pd models.ProblemData
	s.Require().NoError(s.database.Where("problem_id = ?", p.ID).First(&pd).Error)
	s.Require().Equal("new/old_v2.zip", pd.Zipfile)
	s.Require().Equal("new/check.cpp", pd.CustomChecker)
	s.Require().Equal("new/gen.py", pd.Generator)
	var pages []string
	s.Require().NoError(s.database.Model(&models.Comment{}).Order("id").Pluck("page", &pages).Error)
	s.Require().Equal([]string{"p:new", "s:new", "p:older"}, pages)
	var lock models.CommentLock
	s.Require().NoError(s.database.First(&lock).Error)
	s.Require().Equal("p:new", lock.Page)
}

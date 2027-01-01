package problem

import (
	"os"
	"path/filepath"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
)

// A hidden problem becomes public only with a statement, languages and tests; one that
// is public already can still be saved without them.
func (s *ProblemServiceTestSuite) TestPublishing() {
	old := config.C.App.ProblemDataRoot
	s.T().Cleanup(func() { config.C.App.ProblemDataRoot = old })
	root := s.T().TempDir()
	config.C.App.ProblemDataRoot = root
	s.Require().NoError(os.Mkdir(filepath.Join(root, "other"), 0o755))

	lang := models.Language{Key: "CPP17", Name: "C++17"}
	s.Require().NoError(s.database.Create(&lang).Error)
	group := models.ProblemGroup{Name: "g"}
	s.Require().NoError(s.database.Create(&group).Error)
	yes, no := true, false
	create := func(code string, public, manual bool, langs ...uint) error {
		_, err := s.service.CreateProblem(CreateProblemRequest{
			Code: code, Name: "P", Description: "x", Points: 2, TimeLimit: 1, MemoryLimit: 65536, GroupID: group.ID,
			IsPublic: public, IsManuallyManaged: manual, AllowedLangIDs: langs,
		})
		return err
	}
	update := func(code string, req UpdateProblemRequest) error {
		req.ProblemCode = code
		_, err := s.service.UpdateProblem(req)
		return err
	}
	lacks := func(err error, missing ...string) {
		s.T().Helper()
		var notReady *NotReadyError
		s.Require().ErrorAs(err, &notReady)
		s.Equal(missing, notReady.Missing)
	}
	read := func(code string) models.Problem {
		var p models.Problem
		s.Require().NoError(s.database.Where("code = ?", code).First(&p).Error)
		return p
	}

	lacks(create("p", true, false), MissingLanguages, MissingTests)
	s.Require().NoError(create("p", false, false))
	name, empty := "New", " "
	lacks(update("p", UpdateProblemRequest{IsPublic: &yes, Name: &name, Description: &empty}), MissingStatement, MissingLanguages, MissingTests)
	s.Equal("P", read("p").Name, "nothing of a refused save is stored")

	// One save adds the last thing and publishes, also under a new code.
	s.Require().NoError(os.Mkdir(filepath.Join(root, "p"), 0o755))
	s.Require().NoError(os.WriteFile(filepath.Join(root, "p", "init.yml"), []byte("archive: a.zip\n"), 0o644))
	code := "q"
	s.Require().NoError(update("p", UpdateProblemRequest{IsPublic: &yes, AllowedLangIDs: &[]uint{lang.ID}, Code: &code}))
	s.True(read("q").IsPublic)

	// Public already: the tests may go, and the rest can be saved with the same form.
	s.Require().NoError(os.RemoveAll(filepath.Join(root, "q")))
	s.Require().NoError(update("q", UpdateProblemRequest{IsPublic: &yes, Name: &name, AllowedLangIDs: &[]uint{}}))
	p := read("q")
	s.Equal(name, p.Name)
	s.Equal(MissingTests, Locked(&p, 0))
	s.Require().NoError(update("q", UpdateProblemRequest{IsPublic: &no}))
	lacks(update("q", UpdateProblemRequest{IsPublic: &yes}), MissingLanguages, MissingTests)

	// Who manages the tests by hand answers for them.
	s.Require().NoError(create("m", true, true, lang.ID))
	p = read("m")
	s.Empty(Locked(&p, 1))
	s.Equal(MissingLanguages, Locked(&p, 0))
}

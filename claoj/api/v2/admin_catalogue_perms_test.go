package v2

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Languages, licences, problem types and problem groups follow their own
// permissions: one lets somebody do exactly its work, without being a superuser.
func TestExamPermissionGroups_CataloguePermissions(t *testing.T) {
	fx := setupPermissionGroups(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Problem{}, &models.Submission{}, &models.License{}, &models.ProblemType{}, &models.ProblemGroup{}))
	r := fx.router
	r.POST("/languages", AdminLanguageCreate)
	r.PATCH("/language/:id", AdminLanguageUpdate)
	r.DELETE("/language/:id", AdminLanguageDelete)
	r.POST("/licenses", AdminLicenseCreate)
	r.PATCH("/license/:id", AdminLicenseUpdate)
	r.DELETE("/license/:id", AdminLicenseDelete)
	r.POST("/problem-types", AdminProblemTypeCreate)
	r.PATCH("/problem-type/:id", AdminProblemTypeUpdate)
	r.DELETE("/problem-type/:id", AdminProblemTypeDelete)
	r.POST("/problem-groups", AdminProblemGroupCreate)
	r.PATCH("/problem-group/:id", AdminProblemGroupUpdate)
	r.DELETE("/problem-group/:id", AdminProblemGroupDelete)

	var ct models.DjangoContentType
	require.NoError(t, db.DB.First(&ct).Error)
	ann := fx.users["ann"].ID
	only := func(codename string) {
		t.Helper()
		require.NoError(t, db.DB.Where("user_id = ?", ann).Delete(&models.AuthUserPermission{}).Error)
		if codename != "" {
			p := models.AuthPermission{Name: codename, Codename: codename, ContentTypeID: ct.ID}
			require.NoError(t, db.DB.Where("codename = ?", codename).FirstOrCreate(&p).Error)
			require.NoError(t, db.DB.Create(&models.AuthUserPermission{UserID: ann, PermissionID: p.ID}).Error)
		}
		auth.BumpPermVersion()
	}
	fx.login("ann")

	named := gin.H{"name": "new", "full_name": "New"}
	for _, c := range []struct {
		path, object, model string
		create              gin.H
	}{
		{"language", "language", "judge_language", gin.H{"key": "NEW", "name": "New", "common_name": "New", "ace": "x", "pygments": "x", "extension": "x"}},
		{"license", "license", "judge_license", gin.H{"key": "new", "name": "New", "link": "https://example.com"}},
		{"problem-type", "problemtype", "judge_problemtype", named},
		{"problem-group", "problemgroup", "judge_problemgroup", named},
	} {
		t.Run(c.path, func(t *testing.T) {
			count := func() (n int64) { require.NoError(t, db.DB.Table(c.model).Count(&n).Error); return }
			before := count()
			// The other two permissions of the object do not help.
			for _, perm := range []string{"", "change_", "delete_"} {
				if perm != "" {
					perm += c.object
				}
				only(perm)
				fx.do(http.MethodPost, "/"+c.path+"s", c.create, http.StatusForbidden)
			}
			require.Equal(t, before, count())
			only("add_" + c.object)
			fx.do(http.MethodPost, "/"+c.path+"s", c.create, http.StatusCreated)
			require.Equal(t, before+1, count())

			var id uint
			require.NoError(t, db.DB.Table(c.model).Select("MAX(id)").Scan(&id).Error)
			one := fmt.Sprintf("/%s/%d", c.path, id)
			field := "full_name"
			if c.create["full_name"] == nil {
				field = "name"
			}
			value := func() (v string) {
				require.NoError(t, db.DB.Table(c.model).Where("id = ?", id).Pluck(field, &v).Error)
				return
			}
			fx.do(http.MethodPatch, one, gin.H{field: "Changed"}, http.StatusForbidden)
			fx.do(http.MethodDelete, one, nil, http.StatusForbidden)
			require.Equal(t, "New", value())
			only("change_" + c.object)
			fx.do(http.MethodPatch, one, gin.H{field: "Changed"}, http.StatusOK)
			require.Equal(t, "Changed", value())
			fx.do(http.MethodDelete, one, nil, http.StatusForbidden)
			require.Equal(t, before+1, count())
			only("delete_" + c.object)
			fx.do(http.MethodPatch, one, gin.H{field: "Again"}, http.StatusForbidden)
			fx.do(http.MethodDelete, one, nil, http.StatusOK)
			require.Equal(t, before, count())
		})
	}
}

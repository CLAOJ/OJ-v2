package user

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type UserServiceTestSuite struct {
	suite.Suite
	database *gorm.DB
	service  *UserService
}

func (s *UserServiceTestSuite) SetupTest() {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	s.Require().NoError(err)

	s.database = database
	db.DB = database

	// Migrate schema
	s.Require().NoError(database.AutoMigrate(models.OrganizationTables...))
	err = database.AutoMigrate(
		&models.OrganizationRequest{},
		&models.AuthUser{},
		&models.Profile{},
		&models.Organization{},
		&models.ProfileOrganization{},
		&models.AuthGroup{},
		&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{},
		&models.DjangoContentType{}, &models.AuthPermission{},
		&models.UserRestriction{},
		&models.UserRestrictionBaseline{},
		&models.Notification{},
	)
	s.Require().NoError(err)

	s.service = NewUserService()
}

func (s *UserServiceTestSuite) createTestUser(username string, isActive bool) (models.AuthUser, models.Profile) {
	user := models.AuthUser{
		Username:   username,
		Email:      username + "@example.com",
		Password:   "hashedpassword",
		IsActive:   isActive,
		IsStaff:    false,
		DateJoined: time.Now(),
	}
	err := s.database.Create(&user).Error
	s.Require().NoError(err)

	// Seed the profile with an explicit primary key that differs from the
	// auth_user id: judge_profile.id and auth_user.id are separate id
	// spaces, and the service keys requests by judge_profile.id. This
	// catches any code path that conflates the two.
	profile := models.Profile{
		ID:         user.ID + 1000,
		UserID:     user.ID,
		Timezone:   "UTC",
		LastAccess: time.Now(),
	}
	err = s.database.Create(&profile).Error
	s.Require().NoError(err)
	s.Require().NotEqual(user.ID, profile.ID)

	return user, profile
}

func (s *UserServiceTestSuite) createTestOrganization(name string) models.Organization {
	org := models.Organization{
		Name:   name,
		Slug:   name,
		IsOpen: true,
	}
	err := s.database.Create(&org).Error
	s.Require().NoError(err)
	return org
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

func (s *UserServiceTestSuite) TestBanUser() {
	user, profile := s.createTestUser("testuser", true)

	req := BanUserRequest{
		UserID: profile.ID,
		Reason: "Spam behavior",
	}

	err := s.service.BanUser(req)
	s.NoError(err)

	// Verify user is banned
	var banned models.Profile
	err = s.database.Where("user_id = ?", user.ID).First(&banned).Error
	s.NoError(err)
	s.True(banned.IsUnlisted)
	s.True(banned.Mute)
	s.NotNil(banned.BanReason)
	s.Equal("Spam behavior", *banned.BanReason)
}

// A ban must actually stop the account: deactivate it (the login gate) and
// drop the non-expiring API token (audit finding admin/user-ban/does-not-deactivate-account).
func (s *UserServiceTestSuite) TestBanUser_DeactivatesAndDropsAPIToken() {
	user, profile := s.createTestUser("tokenuser", true)
	tok := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	s.Require().NoError(s.database.Model(&profile).Update("api_token", tok).Error)

	s.Require().NoError(s.service.BanUser(BanUserRequest{UserID: profile.ID, Reason: "abuse"}))

	var u models.AuthUser
	s.Require().NoError(s.database.First(&u, user.ID).Error)
	s.False(u.IsActive)
	var p models.Profile
	s.Require().NoError(s.database.First(&p, profile.ID).Error)
	s.Nil(p.ApiToken)
}

func (s *UserServiceTestSuite) TestBanUser_InvalidUserID() {
	req := BanUserRequest{
		UserID: 0,
		Reason: "Test",
	}
	err := s.service.BanUser(req)
	s.ErrorIs(err, ErrInvalidUserID)
}

func (s *UserServiceTestSuite) TestBanUser_InvalidReason() {
	_, profile := s.createTestUser("testuser", true)

	req := BanUserRequest{
		UserID: profile.ID,
		Reason: "",
	}
	err := s.service.BanUser(req)
	s.ErrorIs(err, ErrInvalidReason)
}

func (s *UserServiceTestSuite) TestBanUser_UserNotFound() {
	req := BanUserRequest{
		UserID: 99999,
		Reason: "Test reason",
	}
	err := s.service.BanUser(req)
	s.ErrorIs(err, ErrUserNotFound)
}

func (s *UserServiceTestSuite) TestUnbanUser() {
	user, profile := s.createTestUser("banneduser", true)
	// First ban the user
	profile.IsUnlisted = true
	profile.Mute = true
	reason := "Previous violation"
	profile.BanReason = &reason
	s.database.Save(&profile)

	req := UnbanUserRequest{UserID: profile.ID}
	err := s.service.UnbanUser(req)
	s.NoError(err)

	// Verify user is unbanned
	var updated models.Profile
	err = s.database.Where("user_id = ?", user.ID).First(&updated).Error
	s.NoError(err)
	s.False(updated.IsUnlisted)
	s.False(updated.Mute)
	s.Nil(updated.BanReason)
}

func (s *UserServiceTestSuite) TestUnbanUser_InvalidUserID() {
	req := UnbanUserRequest{UserID: 0}
	err := s.service.UnbanUser(req)
	s.ErrorIs(err, ErrInvalidUserID)
}

func (s *UserServiceTestSuite) TestUnbanUser_UserNotFound() {
	req := UnbanUserRequest{UserID: 99999}
	err := s.service.UnbanUser(req)
	s.ErrorIs(err, ErrUserNotFound)
}

func (s *UserServiceTestSuite) TestGetUser() {
	user, testProfile := s.createTestUser("testuser", true)

	req := GetUserRequest{UserID: testProfile.ID}
	profile, err := s.service.GetUser(req)
	s.NoError(err)
	s.NotNil(profile)
	s.Equal("testuser", profile.Username)
	s.Equal(user.Email, profile.Email)
	s.True(profile.IsActive)
}

func (s *UserServiceTestSuite) TestGetUser_InvalidUserID() {
	req := GetUserRequest{UserID: 0}
	profile, err := s.service.GetUser(req)
	s.ErrorIs(err, ErrInvalidUserID)
	s.Nil(profile)
}

func (s *UserServiceTestSuite) TestGetUser_UserNotFound() {
	req := GetUserRequest{UserID: 99999}
	profile, err := s.service.GetUser(req)
	s.ErrorIs(err, ErrUserNotFound)
	s.Nil(profile)
}

func (s *UserServiceTestSuite) TestUpdateUser() {
	user, testProfile := s.createTestUser("testuser", true)
	org := s.createTestOrganization("TestOrg")

	newDisplayName := "New Display Name"
	isActive := false

	req := UpdateUserRequest{
		UserID:             testProfile.ID,
		DisplayName:        &newDisplayName,
		IsActive:           &isActive,
		AddOrganizationIDs: []uint{org.ID},
	}

	err := s.service.UpdateUser(req)
	s.NoError(err)

	// Verify updates
	var profile models.Profile
	err = s.database.Preload("User").Preload("Organizations").Where("user_id = ?", user.ID).First(&profile).Error
	s.NoError(err)
	s.Equal("New Display Name", profile.UsernameDisplayOverride)
	s.False(profile.User.IsActive)
	s.Len(profile.Organizations, 1)
}

func (s *UserServiceTestSuite) TestUpdateUser_InvalidUserID() {
	req := UpdateUserRequest{UserID: 0}
	err := s.service.UpdateUser(req)
	s.ErrorIs(err, ErrInvalidUserID)
}

func (s *UserServiceTestSuite) TestUpdateUser_UserNotFound() {
	req := UpdateUserRequest{UserID: 99999}
	err := s.service.UpdateUser(req)
	s.ErrorIs(err, ErrUserNotFound)
}

func (s *UserServiceTestSuite) TestDeleteUser() {
	user, testProfile := s.createTestUser("todelete", true)

	req := DeleteUserRequest{UserID: testProfile.ID}
	err := s.service.DeleteUser(req)
	s.NoError(err)

	// Verify soft delete (user deactivated and unlisted)
	var profile models.Profile
	err = s.database.Where("user_id = ?", user.ID).First(&profile).Error
	s.NoError(err)
	s.True(profile.IsUnlisted)

	// Verify user is deactivated
	var updatedUser models.AuthUser
	err = s.database.First(&updatedUser, user.ID).Error
	s.NoError(err)
	s.False(updatedUser.IsActive)
}

func (s *UserServiceTestSuite) TestDeleteUser_InvalidUserID() {
	req := DeleteUserRequest{UserID: 0}
	err := s.service.DeleteUser(req)
	s.ErrorIs(err, ErrInvalidUserID)
}

func (s *UserServiceTestSuite) TestDeleteUser_UserNotFound() {
	req := DeleteUserRequest{UserID: 99999}
	err := s.service.DeleteUser(req)
	s.ErrorIs(err, ErrUserNotFound)
}

func (s *UserServiceTestSuite) TestListUsers() {
	// Create test users
	for i := 0; i < 5; i++ {
		s.createTestUser("user"+string(rune('0'+i)), true)
	}

	req := ListUsersRequest{Page: 1, PageSize: 10}
	resp, err := s.service.ListUsers(req)
	s.NoError(err)
	s.NotNil(resp)
	s.Equal(int64(5), resp.Total)
	s.Len(resp.Users, 5)

	// Test pagination
	req = ListUsersRequest{Page: 1, PageSize: 3}
	resp, err = s.service.ListUsers(req)
	s.NoError(err)
	s.Len(resp.Users, 3)
}

func (s *UserServiceTestSuite) TestListUsers_PaginationDefaults() {
	req := ListUsersRequest{}
	resp, err := s.service.ListUsers(req)
	s.NoError(err)
	s.Equal(1, resp.Page)
	s.Equal(20, resp.PageSize)
}

func (s *UserServiceTestSuite) TestListUsers_MaxPageSize() {
	req := ListUsersRequest{PageSize: 200}
	resp, err := s.service.ListUsers(req)
	s.NoError(err)
	s.Equal(100, resp.PageSize)
}

func (s *UserServiceTestSuite) TestListUsers_Search() {
	s.createTestUser("alice_wonder", true)
	s.createTestUser("bob_builder", true)
	s.createTestUser("carol_singer", true)

	req := ListUsersRequest{Page: 1, PageSize: 10, Search: "bob"}
	resp, err := s.service.ListUsers(req)
	s.NoError(err)
	s.NotNil(resp)
	s.Equal(int64(1), resp.Total)
	s.Require().Len(resp.Users, 1)
	s.Equal("bob_builder", resp.Users[0].Username)
}

func (s *UserServiceTestSuite) TestUpdateUser_UsernameUniquenessIsAtomic() {
	_, _ = s.createTestUser("alice", true)
	_, bobProfile := s.createTestUser("bob", true)

	taken := "alice"
	tz := "Europe/Paris"
	err := s.service.UpdateUser(UpdateUserRequest{UserID: bobProfile.ID, Username: &taken, Timezone: &tz})
	s.ErrorIs(err, ErrUsernameTaken)

	var unchanged models.Profile
	s.Require().NoError(s.database.First(&unchanged, bobProfile.ID).Error)
	s.Equal("UTC", unchanged.Timezone, "a rejected rename must not apply the rest of the patch")

	free := "bobby"
	first := "Bob"
	s.Require().NoError(s.service.UpdateUser(UpdateUserRequest{
		UserID: bobProfile.ID, Username: &free, FirstName: &first, Timezone: &tz,
	}))
	var u models.AuthUser
	s.Require().NoError(s.database.First(&u, bobProfile.UserID).Error)
	s.Equal("bobby", u.Username)
	s.Equal("Bob", u.FirstName)
	s.Require().NoError(s.database.First(&unchanged, bobProfile.ID).Error)
	s.Equal("Europe/Paris", unchanged.Timezone)
}

func (s *UserServiceTestSuite) TestListUsers_FiltersSortAndGroups() {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	zed, zedProfile := s.createTestUser("zed", true)
	amy, amyProfile := s.createTestUser("amy", true)
	old, _ := s.createTestUser("old", true)

	setUser := func(id uint, values map[string]interface{}) {
		s.Require().NoError(s.database.Model(&models.AuthUser{}).Where("id = ?", id).Updates(values).Error)
	}
	setProfile := func(id uint, values map[string]interface{}) {
		s.Require().NoError(s.database.Model(&models.Profile{}).Where("id = ?", id).Updates(values).Error)
	}
	setUser(zed.ID, map[string]interface{}{"date_joined": base, "is_staff": true}) // opens nothing
	setUser(amy.ID, map[string]interface{}{"date_joined": base.Add(time.Hour)})
	setUser(old.ID, map[string]interface{}{"date_joined": base.Add(-time.Hour), "is_active": false})
	setProfile(amyProfile.ID, map[string]interface{}{"points": 50})
	setProfile(zedProfile.ID, map[string]interface{}{"points": 10})

	vip := models.AuthGroup{Name: "vip"}
	s.Require().NoError(s.database.Create(&vip).Error)
	s.Require().NoError(s.database.Create(&models.AuthUserGroup{UserID: amy.ID, GroupID: vip.ID}).Error)
	ct := models.DjangoContentType{AppLabel: "judge", Model: "x"}
	s.Require().NoError(s.database.Create(&ct).Error)
	for _, codename := range []string{"view_ticket", "suggest_new_problem"} { // only the first opens a page
		perm := models.AuthPermission{Name: codename, Codename: codename, ContentTypeID: ct.ID}
		s.Require().NoError(s.database.Create(&perm).Error)
		if codename == "view_ticket" {
			s.Require().NoError(s.database.Create(&models.AuthGroupPermission{GroupID: vip.ID, PermissionID: perm.ID}).Error)
		} else {
			s.Require().NoError(s.database.Create(&models.AuthUserPermission{UserID: old.ID, PermissionID: perm.ID}).Error)
		}
	}

	yes := true
	resp, err := s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, Staff: &yes})
	s.Require().NoError(err)
	s.Equal(int64(1), resp.Total)
	s.Require().Len(resp.Users, 1)
	s.Equal("amy", resp.Users[0].Username)
	s.True(resp.Users[0].IsStaff)
	s.Equal([]GroupRef{{ID: vip.ID, Name: "vip"}}, resp.Users[0].Groups)

	no := false
	resp, err = s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, Staff: &no})
	s.Require().NoError(err)
	s.Require().Len(resp.Users, 2)
	s.False(resp.Users[0].IsStaff || resp.Users[1].IsStaff)

	resp, err = s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, Active: &no})
	s.Require().NoError(err)
	s.Require().Len(resp.Users, 1)
	s.Equal("old", resp.Users[0].Username)

	resp, err = s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, GroupID: vip.ID})
	s.Require().NoError(err)
	s.Require().Len(resp.Users, 1)
	s.Equal("amy", resp.Users[0].Username)

	resp, err = s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, Sort: "username", Order: "asc"})
	s.Require().NoError(err)
	s.Require().Len(resp.Users, 3)
	s.Equal([]string{"amy", "old", "zed"}, []string{resp.Users[0].Username, resp.Users[1].Username, resp.Users[2].Username})

	resp, err = s.service.ListUsers(ListUsersRequest{Page: 1, PageSize: 10, Sort: "points", Order: "desc"})
	s.Require().NoError(err)
	s.Require().Len(resp.Users, 3)
	s.Equal("amy", resp.Users[0].Username)
	s.Equal("zed", resp.Users[1].Username)
	for _, u := range resp.Users {
		s.NotNil(u.Groups, "every row carries a groups array")
	}
}

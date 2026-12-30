// Package organization provides organization management services.
package organization

import (
	"errors"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/CLAOJ/claoj/service/relations"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OrganizationProfile represents an organization with related data.
type OrganizationProfile struct {
	ID                uint
	Name              string
	Slug              string
	ShortName         string
	About             string
	IsOpen            bool
	IsUnlisted        bool
	Slots             *int
	AccessCode        *string
	LogoOverrideImage string
	CreationDate      time.Time
	MemberCount       int
	PerformancePoints float64
	Admins            []relations.UserRef
	AdminIDs          []uint
}

// CreateOrganizationRequest holds the parameters for creating an organization.
type CreateOrganizationRequest struct {
	Name              string
	Slug              string
	ShortName         string
	About             string
	IsOpen            bool
	IsUnlisted        bool
	Slots             *int
	AccessCode        *string
	LogoOverrideImage string
	AdminIDs          []uint
}

// UpdateOrganizationRequest holds the parameters for updating an organization.
type UpdateOrganizationRequest struct {
	OrganizationID    uint
	Name              *string
	Slug              *string
	ShortName         *string
	About             *string
	IsOpen            *bool
	IsUnlisted        *bool
	Slots             *int
	ClearSlots        bool
	AccessCode        *string
	LogoOverrideImage *string
	AdminIDs          *[]uint
}

// DeleteOrganizationRequest holds the parameters for deleting an organization.
type DeleteOrganizationRequest struct {
	OrganizationID uint
}

// GetOrganizationRequest holds the parameters for getting an organization.
type GetOrganizationRequest struct {
	OrganizationID uint
}

// ListOrganizationsRequest holds the parameters for listing organizations.
type ListOrganizationsRequest struct {
	Page     int
	PageSize int
	Search   string // name, short name or slug contains (literal)
	// Scope narrows the rows (admin: only organizations the caller administers).
	Scope func(*gorm.DB) *gorm.DB
}

// ListOrganizationsResponse holds the response for listing organizations.
type ListOrganizationsResponse struct {
	Organizations []OrganizationProfile
	Total         int64
	Page          int
	PageSize      int
}

// OrganizationService provides organization management operations.
type OrganizationService struct{}

// NewOrganizationService creates a new OrganizationService instance.
func NewOrganizationService() *OrganizationService {
	return &OrganizationService{}
}

// ListOrganizations retrieves a paginated list of organizations.
func (s *OrganizationService) ListOrganizations(req ListOrganizationsRequest) (*ListOrganizationsResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	filter := func(q *gorm.DB) *gorm.DB {
		if req.Scope != nil {
			q = req.Scope(q)
		}
		if req.Search != "" {
			p := db.ContainsPattern(req.Search)
			q = q.Where("(name LIKE ? ESCAPE '!' OR short_name LIKE ? ESCAPE '!' OR slug LIKE ? ESCAPE '!')", p, p, p)
		}
		return q
	}

	var total int64
	if err := filter(db.DB.Model(&models.Organization{})).Count(&total).Error; err != nil {
		return nil, err
	}

	var organizations []models.Organization
	if err := filter(db.DB.Model(&models.Organization{})).Order("name ASC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Find(&organizations).Error; err != nil {
		return nil, err
	}

	result := make([]OrganizationProfile, len(organizations))
	for i, o := range organizations {
		result[i] = organizationToProfile(o)
	}

	return &ListOrganizationsResponse{
		Organizations: result,
		Total:         total,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}, nil
}

// GetOrganization retrieves an organization by ID with full details.
// Members are not preloaded: the admin form needs only member_count, which
// Django maintains on the row, so loading every member would be wasted.
func (s *OrganizationService) GetOrganization(req GetOrganizationRequest) (*OrganizationProfile, error) {
	var org models.Organization
	if err := db.DB.Preload("Admins.User").First(&org, req.OrganizationID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrOrganizationNotFound
		}
		return nil, err
	}

	profile := organizationToProfile(org)
	return &profile, nil
}

// CreateOrganization creates a new organization.
func (s *OrganizationService) CreateOrganization(req CreateOrganizationRequest) (*OrganizationProfile, error) {
	var org *models.Organization
	if err := db.DB.Transaction(func(tx *gorm.DB) (err error) {
		org, err = CreateIn(tx, req)
		return err
	}); err != nil {
		return nil, err
	}
	return s.GetOrganization(GetOrganizationRequest{OrganizationID: org.ID})
}

// CreateIn creates the organization in the caller's transaction.
func CreateIn(tx *gorm.DB, req CreateOrganizationRequest) (*models.Organization, error) {
	org := models.Organization{
		Name:              sanitization.SanitizeTitle(req.Name),
		Slug:              req.Slug,
		ShortName:         sanitization.SanitizeTitle(req.ShortName),
		About:             sanitization.SanitizeBlogContent(req.About),
		IsOpen:            req.IsOpen,
		IsUnlisted:        req.IsUnlisted,
		Slots:             req.Slots,
		AccessCode:        req.AccessCode,
		LogoOverrideImage: req.LogoOverrideImage,
		CreationDate:      time.Now(),
	}

	if err := tx.Omit("Admins", "Members").Create(&org).Error; err != nil {
		return nil, err
	}
	// is_unlisted has a DB default of 1, so GORM substitutes true for the
	// zero value on Create; persist the requested value explicitly.
	if err := tx.Model(&org).Update("is_unlisted", req.IsUnlisted).Error; err != nil {
		return nil, err
	}
	if len(req.AdminIDs) > 0 {
		if err := setAdmins(tx, &org, &req.AdminIDs); err != nil {
			return nil, err
		}
	}
	return &org, nil
}

// setAdmins replaces the administrators, who become members too. nil changes nothing.
func setAdmins(tx *gorm.DB, org *models.Organization, ids *[]uint) error {
	if ids == nil {
		return nil
	}
	if _, err := models.LockOrganization(tx, org.ID); err != nil {
		return err
	}
	before, err := models.OtherAdmins(tx, org.ID, 0)
	if err != nil {
		return err
	}
	if err := relations.Sync[models.Profile](tx, org, "Admins", ids, nil, nil); err != nil {
		return err
	}
	after, err := models.OtherAdmins(tx, org.ID, 0)
	if err != nil {
		return err
	}
	if before > 0 && after == 0 {
		return models.ErrLastAdmin
	}
	for _, id := range *ids {
		if err := AddMember(tx, org.ID, id); err != nil {
			return err
		}
	}
	return errors.Join(
		tx.Where("organization_id = ? AND profile_id IN ?", org.ID, *ids).Delete(&models.OrganizationDeputy{}).Error,
		tx.Where("organization_id = ? AND profile_id IN ?", org.ID, *ids).Delete(&models.OrganizationPostBan{}).Error)
}

// UpdateOrganization updates an existing organization.
func (s *OrganizationService) UpdateOrganization(req UpdateOrganizationRequest) (*OrganizationProfile, error) {
	var org models.Organization
	if err := db.DB.First(&org, req.OrganizationID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrOrganizationNotFound
		}
		return nil, err
	}

	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&org, req.OrganizationID).Error; err != nil {
			return err
		}
		if err := CheckLocked(tx, org, req.IsOpen, req.IsUnlisted); err != nil {
			return err
		}
		updates := make(map[string]interface{})
		if req.Name != nil {
			updates["name"] = sanitization.SanitizeTitle(*req.Name)
		}
		if req.Slug != nil {
			updates["slug"] = *req.Slug
		}
		if req.ShortName != nil {
			updates["short_name"] = sanitization.SanitizeTitle(*req.ShortName)
		}
		if req.About != nil {
			updates["about"] = sanitization.SanitizeBlogContent(*req.About)
		}
		if req.IsOpen != nil {
			updates["is_open"] = *req.IsOpen
		}
		if req.IsUnlisted != nil {
			updates["is_unlisted"] = *req.IsUnlisted
		}
		if req.Slots != nil {
			updates["slots"] = *req.Slots
		} else if req.ClearSlots {
			updates["slots"] = nil
		}
		if req.AccessCode != nil {
			updates["access_code"] = *req.AccessCode
		}
		if req.LogoOverrideImage != nil {
			updates["logo_override_image"] = *req.LogoOverrideImage
		}

		if len(updates) > 0 {
			if err := tx.Model(&org).Updates(updates).Error; err != nil {
				return err
			}
		}

		return setAdmins(tx, &org, req.AdminIDs)
	})
	if err != nil {
		return nil, err
	}

	return s.GetOrganization(GetOrganizationRequest{OrganizationID: org.ID})
}

// DeleteOrganization performs a soft delete by marking the organization as closed and unlisted.
func (s *OrganizationService) DeleteOrganization(req DeleteOrganizationRequest) error {
	var org models.Organization
	if err := db.DB.First(&org, req.OrganizationID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrOrganizationNotFound
		}
		return err
	}

	// Soft delete: mark as not open and unlisted, also for when it is private no longer.
	return errors.Join(db.DB.Model(&org).Updates(map[string]interface{}{
		"is_open":     false,
		"is_unlisted": true,
	}).Error,
		db.DB.Model(&models.OrganizationSetting{}).Where("organization_id = ?", org.ID).
			Updates(map[string]any{"kept_open": false, "kept_unlisted": true}).Error)
}

func organizationToProfile(o models.Organization) OrganizationProfile {
	adminIDs := getProfileIDs(o.Admins)

	return OrganizationProfile{
		ID:                o.ID,
		Name:              o.Name,
		Slug:              o.Slug,
		ShortName:         o.ShortName,
		About:             o.About,
		IsOpen:            o.IsOpen,
		IsUnlisted:        o.IsUnlisted,
		Slots:             o.Slots,
		AccessCode:        o.AccessCode,
		LogoOverrideImage: o.LogoOverrideImage,
		CreationDate:      o.CreationDate,
		MemberCount:       o.MemberCount,
		PerformancePoints: o.PerformancePoints,
		Admins:            relations.UserRefs(o.Admins),
		AdminIDs:          adminIDs,
	}
}

func getProfileIDs(profiles []models.Profile) []uint {
	ids := make([]uint, len(profiles))
	for i, p := range profiles {
		ids[i] = p.ID
	}
	return ids
}

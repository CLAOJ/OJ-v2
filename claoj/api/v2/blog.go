package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/blogpost"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// blogMinProblemCount mirrors v1 settings.CLAOJ_BLOG_MIN_PROBLEM_COUNT: a
// personal post needs this many solved problems (superusers are exempt).
const blogMinProblemCount = 10

// BlogList – GET /api/v2/blogs
// Optional filters: ?organization=<id>, ?author=<username|profile id>.
func BlogList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	orgID := c.Query("organization")
	author := c.Query("author")

	var posts []models.BlogPost
	query := db.DB.Model(&models.BlogPost{}).Preload("Authors.User").
		Where("visible = ? AND publish_on <= ?", true, time.Now())

	if author != "" {
		// v1 UserBlogPage: one author's personal (non-organization) posts.
		profileID, ok := resolveAuthorProfileID(author)
		if !ok {
			c.JSON(http.StatusNotFound, apiUserError("user not found"))
			return
		}
		query = query.Joins("JOIN judge_blogpost_authors jba ON jba.blogpost_id = judge_blogpost.id").
			Where("jba.profile_id = ?", profileID).
			Where("organization_id IS NULL")
	}

	if orgID != "" {
		// v1 BlogPost.can_see: organization posts are for members.
		oid, err := strconv.ParseUint(orgID, 10, 64)
		if err != nil || !canSeeOrgPosts(c, uint(oid)) {
			c.JSON(http.StatusOK, apiListWithTotal([]any{}, 0))
			return
		}
		query = query.Where("organization_id = ?", orgID)
	} else if author == "" {
		query = query.Where("organization_id IS NULL AND global_post = ?", true)
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	if err := query.Order("sticky DESC, publish_on DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Author struct {
		Username  string `json:"username"`
		Rating    *int   `json:"rating"`
		AvatarURL string `json:"avatar_url"`
	}
	type Item struct {
		ID        uint      `json:"id"`
		Title     string    `json:"title"`
		Slug      string    `json:"slug"`
		Authors   []Author  `json:"authors"`
		PublishOn time.Time `json:"publish_on"`
		Summary   string    `json:"summary"`
		// v1 blog-post.html: summary|default(content), so the body is sent only
		// for posts without a summary.
		Content  string `json:"content,omitempty"`
		Score    int    `json:"score"`
		Sticky   bool   `json:"sticky"`
		Comments int    `json:"comment_count"`
	}

	// Visible comment counts, one grouped query (v1 page key b:<id>).
	pages := make([]string, len(posts))
	for i, p := range posts {
		pages[i] = "b:" + strconv.Itoa(int(p.ID))
	}
	var counts []struct {
		Page string
		N    int
	}
	if len(pages) > 0 {
		db.DB.Model(&models.Comment{}).Select("page, COUNT(*) AS n").
			Where("page IN ? AND hidden = ?", pages, false).Group("page").Scan(&counts)
	}
	commentCount := map[string]int{}
	for _, r := range counts {
		commentCount[r.Page] = r.N
	}

	// One query for every post's author avatars (uploaded avatar or Gravatar).
	authorIDs := []uint{}
	for _, p := range posts {
		for _, a := range p.Authors {
			authorIDs = append(authorIDs, a.ID)
		}
	}
	avatars := avatarOverrides(authorIDs)

	items := make([]Item, len(posts))
	for i, p := range posts {
		authors := make([]Author, len(p.Authors))
		for j, a := range p.Authors {
			authors[j] = Author{a.User.Username, a.Rating, avatarURLFrom(&a, avatars)}
		}
		items[i] = Item{
			ID: p.ID, Title: p.Title, Slug: p.Slug, Authors: authors, PublishOn: p.PublishOn,
			Summary: p.Summary, Score: p.Score, Sticky: p.Sticky, Comments: commentCount[pages[i]],
		}
		if p.Summary == "" {
			items[i].Content = p.Content
		}
	}
	c.JSON(http.StatusOK, apiListWithTotal(items, total))
}

// resolveAuthorProfileID maps a blog author filter - an auth_user username or
// a judge_profile.id - to the profile id. ok=false means no such profile.
func resolveAuthorProfileID(author string) (uint, bool) {
	var profile models.Profile
	if err := db.DB.Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("au.username = ?", author).First(&profile).Error; err == nil {
		return profile.ID, true
	}
	id, err := strconv.ParseUint(author, 10, 64)
	if err != nil {
		return 0, false
	}
	var count int64
	db.DB.Model(&models.Profile{}).Where("id = ?", id).Count(&count)
	return uint(id), count > 0
}

// BlogDetail – GET /api/v2/blog/:id
func BlogDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	var post models.BlogPost
	if err := db.DB.Preload("Authors.User").
		Preload("Organization").
		First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("blog post not found"))
		return
	}

	// Check visibility manually for detail if not published or if unauthenticated
	// Guests get the same 404 as a missing id (resolveUserProfile would have
	// answered them 500), so unpublished post ids cannot be probed.
	if !post.Visible || post.PublishOn.After(time.Now()) {
		pid, _ := auth.CurrentProfileID(c)
		if !canEditBlog(c, &post, pid) {
			c.JSON(http.StatusNotFound, apiUserError("blog post not found"))
			return
		}
	}

	// v1 BlogPost.can_see: a published organization post is for members and
	// the post's editors only.
	if post.OrganizationID != nil && !canSeeOrgPosts(c, *post.OrganizationID) {
		pid, ok := auth.CurrentProfileID(c)
		if !ok || !canEditBlog(c, &post, pid) {
			c.JSON(http.StatusNotFound, apiUserError("blog post not found"))
			return
		}
	}

	// Serialize authors as clean DTOs instead of leaking full GORM models
	type AuthorDTO struct {
		Username  string `json:"username"`
		Rating    *int   `json:"rating"`
		AvatarURL string `json:"avatar_url"`
	}
	authorDTOs := make([]AuthorDTO, len(post.Authors))
	for i, a := range post.Authors {
		authorDTOs[i] = AuthorDTO{a.User.Username, a.Rating, getAvatarURL(&a)}
	}

	// can_edit drives the "edit post" link on the post page; it is the same
	// gate PublicBlogPostUpdate applies (author, org admin, or staff).
	canEdit := false
	if profileID, ok := auth.CurrentProfileID(c); ok && profileID > 0 {
		canEdit = canEditBlog(c, &post, profileID)
	}

	// Who moderates posts may read this one, but not learn of a private organization.
	organizationID := post.OrganizationID
	organizationName := ""
	if post.Organization != nil {
		knows, err := viewerKnows(c, post.Organization.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if knows == knowsAll {
			organizationName = post.Organization.Name
		} else {
			organizationID = nil
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                post.ID,
		"title":             post.Title,
		"slug":              post.Slug,
		"content":           post.Content,
		"publish_on":        post.PublishOn,
		"summary":           post.Summary,
		"og_image":          post.OgImage,
		"score":             post.Score,
		"sticky":            post.Sticky,
		"visible":           post.Visible,
		"organization_id":   organizationID,
		"organization_name": organizationName,
		"can_edit":          canEdit,
		"authors":           authorDTOs,
	})
}

// ============================================================
// PUBLIC BLOG AUTHORING (v1 /post/new, /post/<id>/edit)
// ============================================================

// PublicBlogPostCreateRequest is the v1 BlogPostForm: title, publish_on,
// visible, content. The organization is chosen on the form when the author
// will post as one of their organizations.
type PublicBlogPostCreateRequest struct {
	Title          string     `json:"title" binding:"required,max=100"`
	Content        string     `json:"content" binding:"required"`
	PublishOn      *time.Time `json:"publish_on"`
	Visible        *bool      `json:"visible"`
	OrganizationID *uint      `json:"organization_id"`
}

// PublicBlogPostCreate – POST /api/v2/blogs
// v1 BlogPostCreate gate: a personal post needs blogMinProblemCount solved
// problems (or a superuser); posting as an organization needs its admin
// instead (v1's organization create view skips the problem-count check).
func PublicBlogPostCreate(c *gin.Context) {
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var req PublicBlogPostCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}

	if req.OrganizationID != nil {
		if !organizationExists(c, *req.OrganizationID) || !checkMayPost(c, *req.OrganizationID, profile.ID) {
			return
		}
	} else if profile.ProblemCount < blogMinProblemCount && !auth.GetAccess(c).IsSuperuser {
		c.JSON(http.StatusForbidden, apiUserError("you need to solve at least "+
			strconv.Itoa(blogMinProblemCount)+" problems to create a blog post"))
		return
	}

	publishOn := time.Now()
	if req.PublishOn != nil {
		publishOn = *req.PublishOn
	}
	visible := false
	if req.Visible != nil {
		visible = *req.Visible
	}

	// v1 derives the initial slug from the title (letters and digits only) and
	// does not carry the form's publish_on; an empty derivation falls back to
	// "post".
	post, err := getBlogPostService().CreateBlogPost(blogpost.CreateBlogPostRequest{
		Title:          req.Title,
		Slug:           uniqueBlogSlug(req.Title),
		Content:        req.Content,
		PublishOn:      publishOn,
		Visible:        visible,
		AuthorIDs:      []uint{profile.ID},
		OrganizationID: req.OrganizationID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "blog post created",
		"blog_post": gin.H{"id": post.ID, "slug": post.Slug},
	})
}

// PublicBlogPostUpdateRequest is the editable part of a post.
type PublicBlogPostUpdateRequest struct {
	Title     *string    `json:"title" binding:"omitempty,max=100"`
	Content   *string    `json:"content"`
	PublishOn *time.Time `json:"publish_on"`
	Visible   *bool      `json:"visible"`
	// Raw so an explicit null (detach from the organization) differs from an
	// omitted key (leave it unchanged).
	OrganizationID json.RawMessage `json:"organization_id"`
}

// PublicBlogPostUpdate – PATCH /api/v2/blog/:id
// Authors edit their own posts; an organization's admins (and holders of
// judge.edit_all_post) may edit its posts.
func PublicBlogPostUpdate(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	var post models.BlogPost
	if err := db.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("blog post not found"))
		return
	}
	staffEdit := auth.HasPerm(c, "judge.edit_all_post")
	if !canEditBlog(c, &post, profile.ID) {
		c.JSON(http.StatusForbidden, apiUserError("you cannot edit this blog post"))
		return
	}

	var req PublicBlogPostUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}

	organizationID, clearOrganization, validOrg := parseOrgID(req.OrganizationID)
	if !validOrg {
		c.JSON(http.StatusBadRequest, apiUserError("invalid organization_id"))
		return
	}
	// An echoed value is not a change: an author who is not the organization's
	// admin may resubmit the form without tripping the gate.
	changingOrg := clearOrganization || (organizationID != nil &&
		(post.OrganizationID == nil || *post.OrganizationID != *organizationID))
	if changingOrg && !staffEdit {
		// Who runs the organization edits its posts, but does not take them elsewhere.
		if post.OrganizationID != nil && !isBlogAuthor(post.ID, profile.ID) {
			c.JSON(http.StatusForbidden, apiUserError("only the author can move a post out of the organization"))
			return
		}
		if organizationID != nil {
			if !organizationExists(c, *organizationID) || !checkMayPost(c, *organizationID, profile.ID) {
				return
			}
		} else if profile.ProblemCount < blogMinProblemCount {
			// Or the organization would be a way around the rule for personal posts.
			c.JSON(http.StatusForbidden, apiUserError("you need to solve at least "+
				strconv.Itoa(blogMinProblemCount)+" problems to create a blog post"))
			return
		}
	}

	updated, err := getBlogPostService().UpdateBlogPost(blogpost.UpdateBlogPostRequest{
		BlogPostID:        post.ID,
		Title:             req.Title,
		Content:           req.Content,
		PublishOn:         req.PublishOn,
		Visible:           req.Visible,
		OrganizationID:    organizationID,
		ClearOrganization: clearOrganization,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "blog post updated",
		"blog_post": gin.H{"id": updated.ID, "slug": updated.Slug},
	})
}

// uniqueBlogSlug derives v1's title-based slug ("letters and digits only")
// and appends -2, -3, … when that slug is already taken.
func uniqueBlogSlug(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	base := b.String()
	if base == "" {
		base = "post"
	}
	slug := base
	for i := 2; ; i++ {
		var count int64
		db.DB.Model(&models.BlogPost{}).Where("slug = ?", slug).Count(&count)
		if count == 0 {
			return slug
		}
		slug = base + "-" + strconv.Itoa(i)
	}
}

// BlogVoteHandler – POST /api/v2/blog/:id/vote
func BlogVoteHandler(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	_, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}

	if profile.Mute {
		c.JSON(http.StatusForbidden, apiUserError("you are muted and cannot vote"))
		return
	}

	if profile.ProblemCount == 0 {
		c.JSON(http.StatusBadRequest, apiUserError("you must solve at least one problem to vote"))
		return
	}

	var reqBody struct {
		Delta int `json:"delta" binding:"required"` // 1 or -1
	}
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if reqBody.Delta != 1 && reqBody.Delta != -1 {
		c.JSON(http.StatusBadRequest, apiUserError("invalid delta"))
		return
	}

	var postID uint
	if err := parseUint(id, &postID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid id"))
		return
	}
	authors, err := contribution.VoteOnPost(db.DB, postID, profile.ID, reqBody.Delta)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiClientError(err))
		return
	}
	contribution.Refresh(db.DB, authors...)

	c.JSON(http.StatusOK, gin.H{"message": "vote recorded"})
}

// canSeeOrgPosts: the viewer belongs to the organization, or has
// judge.edit_all_post (v1 BlogPost.can_see / is_editable_by).
func canSeeOrgPosts(c *gin.Context, orgID uint) bool {
	if auth.HasPerm(c, "judge.edit_all_post") {
		return true
	}
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		return false
	}
	var n int64
	db.DB.Table("judge_profile_organizations").
		Where("profile_id = ? AND organization_id = ?", profileID, orgID).Count(&n)
	return n > 0
}

func isBlogAuthor(postID, profileID uint) bool {
	var n int64
	db.DB.Table("judge_blogpost_authors").
		Where("blogpost_id = ? AND profile_id = ?", postID, profileID).Count(&n)
	return n > 0
}

// organizationExists answers 400 for an organization that does not exist, as far as the
// viewer may know.
func organizationExists(c *gin.Context, orgID uint) bool {
	var n int64
	if err := db.DB.Model(&models.Organization{}).Scopes(models.NotDissolved).Where("judge_organization.id = ?", orgID).Count(&n).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return false
	}
	if n > 0 {
		knows, err := viewerKnows(c, orgID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return false
		}
		if knows == knowsAll {
			return true
		}
	}
	c.JSON(http.StatusBadRequest, apiUserError("organization not found"))
	return false
}

func runsOrg(orgID, profileID uint) bool {
	role, err := models.OrganizationRoleOf(db.DB, orgID, profileID)
	return err == nil && models.RunsOrganization(role)
}

// canEditBlog: edit_all_post holders and the post's authors. The posts of an
// organization are edited by who runs it, and by their authors while they may post.
func canEditBlog(c *gin.Context, post *models.BlogPost, profileID uint) bool {
	if auth.HasPerm(c, "judge.edit_all_post") {
		return true
	}
	if profileID == 0 {
		return false
	}
	if post.OrganizationID == nil {
		return isBlogAuthor(post.ID, profileID)
	}
	role, err := models.OrganizationRoleOf(db.DB, *post.OrganizationID, profileID)
	if err != nil || role == "" {
		return false
	}
	if models.RunsOrganization(role) {
		return true
	}
	may, _, err := mayPost(c, *post.OrganizationID, profileID, role)
	return err == nil && may && isBlogAuthor(post.ID, profileID)
}

// OrganizationPostDelete - DELETE /api/blog/:id
// Takes a post of an organization off its pages, as the admin area does.
func OrganizationPostDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	user, profile, ok := resolveUserProfile(c)
	if !ok {
		return
	}
	var post models.BlogPost
	if err := db.DB.First(&post, id).Error; err != nil || post.OrganizationID == nil || !canEditBlog(c, &post, profile.ID) {
		c.JSON(http.StatusNotFound, apiUserError("blog post not found"))
		return
	}
	if err := getBlogPostService().DeleteBlogPost(blogpost.DeleteBlogPostRequest{BlogPostID: post.ID}); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	auditOrganization(c, user, "REMOVE", *post.OrganizationID, gin.H{"post": post.ID, "title": post.Title})
	c.JSON(http.StatusOK, gin.H{"message": "blog post deleted"})
}

// escapeXML escapes special XML characters using Go's built-in function
func escapeXML(s string) string {
	// Build escaped string manually since xml.EscapeText needs a writer
	result := ""
	for _, r := range s {
		switch r {
		case '&':
			result += "&amp;"
		case '<':
			result += "&lt;"
		case '>':
			result += "&gt;"
		case '"':
			result += "&quot;"
		case '\'':
			result += "&apos;"
		default:
			result += string(r)
		}
	}
	return result
}

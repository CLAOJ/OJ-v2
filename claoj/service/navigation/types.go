// Package navigation provides navigation bar management services.
package navigation

// NavigationEntry represents a navigation bar entry.
type NavigationEntry struct {
	ID          uint
	Key         string
	Label       string
	Path        string
	Regex       string
	ParentID    *uint
	ParentLabel string
	Order       int
	Labels      map[string]string // translations by language
	Lft         int
	Rght        int
	TreeID      int
	Level       int
}

// PublicNavigationItem is one node of the public navbar tree.
type PublicNavigationItem struct {
	Key      string
	Label    string
	Path     string
	Regex    string
	Labels   map[string]string
	Children []PublicNavigationItem
}

// ListNavigationRequest holds parameters for listing navigation entries.
type ListNavigationRequest struct {
	Page     int
	PageSize int
	TreeID   *int // Optional filter by tree ID
	// Search is a case-insensitive substring matched against key and label.
	// Empty means no filter.
	Search string
}

// ListNavigationResponse holds the response for listing navigation entries.
type ListNavigationResponse struct {
	Entries  []NavigationEntry
	Total    int64
	Page     int
	PageSize int
}

// GetNavigationRequest holds parameters for getting a navigation entry.
type GetNavigationRequest struct {
	NavID uint
}

// CreateNavigationRequest holds parameters for creating a navigation entry.
type CreateNavigationRequest struct {
	Key      string
	Label    string
	Path     string
	Regex    string
	ParentID *uint
	Order    *int // nil: after the others
	Labels   map[string]string
}

// UpdateNavigationRequest holds parameters for updating a navigation entry.
// SetParent distinguishes "leave the parent alone" from "move to root" (nil).
type UpdateNavigationRequest struct {
	NavID     uint
	Label     *string
	Path      *string
	Regex     *string
	ParentID  *uint
	SetParent bool
	Order     *int
	Labels    map[string]string // only the languages in it are changed
}

// DeleteNavigationRequest holds parameters for deleting a navigation entry.
type DeleteNavigationRequest struct {
	NavID uint
}

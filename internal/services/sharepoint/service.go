package sharepoint

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/jaredpalmer/mogcli/internal/graph"
)

// Scopes required for SharePoint operations
var (
	listSitesScopes      = []string{"Sites.Read.All"}
	getSiteScopes        = []string{"Sites.Read.All"}
	searchSitesScopes    = []string{"Sites.Read.All"}
	listListsScopes      = []string{"Sites.Read.All"}
	getListScopes        = []string{"Sites.Read.All"}
	listListItemsScopes  = []string{"Sites.Read.All"}
	listDriveItemsScopes = []string{"Files.Read.All", "Sites.Read.All"}
	getDriveItemScopes   = []string{"Files.Read.All", "Sites.Read.All"}
)

// Service provides SharePoint site and list operations via Microsoft Graph.
type Service struct {
	client      *graph.Client
	appOnlyUser string
}

// New creates a SharePoint service.
func New(client *graph.Client, appOnlyUser string) *Service {
	return &Service{client: client, appOnlyUser: strings.TrimSpace(appOnlyUser)}
}

// ============ SITES ============

// ListSites returns sites the user has access to.
func (s *Service) ListSites(ctx context.Context, max int, page string) ([]map[string]any, string, error) {
	if strings.TrimSpace(page) != "" {
		return s.client.Paginate(ctx, strings.TrimSpace(page), nil, listSitesScopes, max)
	}

	endpoint := "/sites"
	query := url.Values{}
	if max > 0 {
		query.Set("$top", fmt.Sprintf("%d", max))
	}
	// Default to sites the user can access
	query.Set("$search", "*")

	return s.client.Paginate(ctx, endpoint, query, listSitesScopes, max)
}

// GetSite returns a site by ID (format: {hostname},{spsite-id},{spweb-id}) or site collection URL.
func (s *Service) GetSite(ctx context.Context, siteID string) (map[string]any, error) {
	var endpoint string
	if strings.HasPrefix(siteID, "https://") {
		// Site URL provided - use lookup
		endpoint = "/sites/" + url.PathEscape(siteID)
	} else {
		// Site ID provided
		endpoint = "/sites/" + url.PathEscape(siteID)
	}

	var payload map[string]any
	err := s.client.DoJSON(ctx, http.MethodGet, endpoint, nil, nil, getSiteScopes, &payload)
	return payload, err
}

// GetSiteByPath returns a site by server-relative URL within a hostname.
// hostname: contoso.sharepoint.com
// serverRelativePath: /sites/team
func (s *Service) GetSiteByPath(ctx context.Context, hostname, serverRelativePath string) (map[string]any, error) {
	endpoint := fmt.Sprintf("/sites/%s:%s", url.PathEscape(hostname), url.PathEscape(serverRelativePath))

	var payload map[string]any
	err := s.client.DoJSON(ctx, http.MethodGet, endpoint, nil, nil, getSiteScopes, &payload)
	return payload, err
}

// SearchSites searches for sites by keyword.
func (s *Service) SearchSites(ctx context.Context, query string, max int) ([]map[string]any, error) {
	endpoint := "/sites"
	q := url.Values{}
	q.Set("$search", fmt.Sprintf("\"%s\"", query))
	if max > 0 {
		q.Set("$top", fmt.Sprintf("%d", max))
	}

	items, _, err := s.client.Paginate(ctx, endpoint, q, searchSitesScopes, max)
	return items, err
}

// GetRootSite returns the root SharePoint site for the tenant.
func (s *Service) GetRootSite(ctx context.Context) (map[string]any, error) {
	var payload map[string]any
	err := s.client.DoJSON(ctx, http.MethodGet, "/sites/root", nil, nil, getSiteScopes, &payload)
	return payload, err
}

// ============ LISTS ============

// ListLists returns lists in a site.
func (s *Service) ListLists(ctx context.Context, siteID string, max int, page string) ([]map[string]any, string, error) {
	if strings.TrimSpace(page) != "" {
		return s.client.Paginate(ctx, strings.TrimSpace(page), nil, listListsScopes, max)
	}

	endpoint := fmt.Sprintf("/sites/%s/lists", url.PathEscape(siteID))
	query := url.Values{}
	if max > 0 {
		query.Set("$top", fmt.Sprintf("%d", max))
	}

	return s.client.Paginate(ctx, endpoint, query, listListsScopes, max)
}

// GetList returns a list by ID within a site.
func (s *Service) GetList(ctx context.Context, siteID, listID string) (map[string]any, error) {
	endpoint := fmt.Sprintf("/sites/%s/lists/%s", url.PathEscape(siteID), url.PathEscape(listID))

	var payload map[string]any
	err := s.client.DoJSON(ctx, http.MethodGet, endpoint, nil, nil, getListScopes, &payload)
	return payload, err
}

// ListListItems returns items in a list.
func (s *Service) ListListItems(ctx context.Context, siteID, listID string, max int, page string) ([]map[string]any, string, error) {
	if strings.TrimSpace(page) != "" {
		return s.client.Paginate(ctx, strings.TrimSpace(page), nil, listListItemsScopes, max)
	}

	endpoint := fmt.Sprintf("/sites/%s/lists/%s/items", url.PathEscape(siteID), url.PathEscape(listID))
	query := url.Values{}
	if max > 0 {
		query.Set("$top", fmt.Sprintf("%d", max))
	}
	// Expand fields by default
	query.Set("$expand", "fields")

	return s.client.Paginate(ctx, endpoint, query, listListItemsScopes, max)
}

// ============ DRIVE (FILES) ============

// ListDriveItems returns items in the site's default drive.
func (s *Service) ListDriveItems(ctx context.Context, siteID, itemPath string, max int, page string) ([]map[string]any, string, error) {
	if strings.TrimSpace(page) != "" {
		return s.client.Paginate(ctx, strings.TrimSpace(page), nil, listDriveItemsScopes, max)
	}

	var endpoint string
	if cleaned := normalizeDrivePath(itemPath); cleaned == "/" {
		endpoint = fmt.Sprintf("/sites/%s/drive/root/children", url.PathEscape(siteID))
	} else {
		endpoint = fmt.Sprintf("/sites/%s/drive/root:%s:/children", url.PathEscape(siteID), cleaned)
	}

	query := url.Values{}
	if max > 0 {
		query.Set("$top", fmt.Sprintf("%d", max))
	}

	return s.client.Paginate(ctx, endpoint, query, listDriveItemsScopes, max)
}

// GetDriveItem returns a drive item's content by path.
func (s *Service) GetDriveItem(ctx context.Context, siteID, itemPath string) ([]byte, error) {
	endpoint := fmt.Sprintf("/sites/%s/drive/root:%s:/content", url.PathEscape(siteID), normalizeDrivePath(itemPath))

	_, body, err := s.client.Do(ctx, http.MethodGet, endpoint, nil, nil, getDriveItemScopes, nil)
	if err != nil {
		return nil, err
	}

	return body, nil
}

// GetDriveItemByID returns a drive item's content by ID.
func (s *Service) GetDriveItemByID(ctx context.Context, siteID, itemID string) ([]byte, error) {
	endpoint := fmt.Sprintf("/sites/%s/drive/items/%s/content", url.PathEscape(siteID), url.PathEscape(itemID))

	_, body, err := s.client.Do(ctx, http.MethodGet, endpoint, nil, nil, getDriveItemScopes, nil)
	if err != nil {
		return nil, err
	}

	return body, nil
}

// StatDriveItem returns metadata for a drive item by path.
func (s *Service) StatDriveItem(ctx context.Context, siteID, itemPath string) (map[string]any, error) {
	endpoint := fmt.Sprintf("/sites/%s/drive/root:%s", url.PathEscape(siteID), normalizeDrivePath(itemPath))

	var payload map[string]any
	err := s.client.DoJSON(ctx, http.MethodGet, endpoint, nil, nil, getDriveItemScopes, &payload)
	return payload, err
}

// ============ HELPERS ============

func normalizeDrivePath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" || trimmed == "/" {
		return "/"
	}

	trimmed = strings.TrimPrefix(trimmed, "~/")
	trimmed = strings.TrimPrefix(trimmed, "./")
	trimmed = strings.TrimPrefix(trimmed, "/")

	segments := strings.Split(trimmed, "/")
	escaped := make([]string, 0, len(segments))
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}
		escaped = append(escaped, url.PathEscape(segment))
	}

	if len(escaped) == 0 {
		return "/"
	}

	return "/" + filepath.ToSlash(strings.Join(escaped, "/"))
}

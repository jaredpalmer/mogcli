package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jaredpalmer/mogcli/internal/config"
	"github.com/jaredpalmer/mogcli/internal/outfmt"
	"github.com/jaredpalmer/mogcli/internal/services/sharepoint"
)

// SharePointCmd is the parent command for SharePoint operations.
type SharePointCmd struct {
	Sites  SharePointSitesCmd  `cmd:"" help:"Manage SharePoint sites"`
	Lists  SharePointListsCmd  `cmd:"" help:"Manage SharePoint lists and libraries"`
	Drive  SharePointDriveCmd  `cmd:"" help:"Manage files in site drives"`
	Search SharePointSearchCmd `cmd:"" help:"Search for sites"`
}

// ============ SITES COMMANDS ============

// SharePointSitesCmd groups site-related commands.
type SharePointSitesCmd struct {
	List   SharePointSitesListCmd   `cmd:"" help:"List accessible sites"`
	Get    SharePointSitesGetCmd    `cmd:"" help:"Get site by ID"`
	Root   SharePointSitesRootCmd   `cmd:"" help:"Get root site"`
	ByPath SharePointSitesByPathCmd `cmd:"" help:"Get site by hostname and path"`
}

// SharePointSitesListCmd lists sites the user has access to.
type SharePointSitesListCmd struct {
	Max  int    `name:"max" default:"20" help:"Maximum sites to list"`
	Page string `name:"page" aliases:"next-token" help:"Resume from next page token"`
}

func (c *SharePointSitesListCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointSitesList)
	if err != nil {
		return err
	}
	page, err := normalizePageToken(c.Page)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	items, next, err := svc.ListSites(ctx, c.Max, page)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"sites": items, "next": next})
	}

	printItemTable(ctx, items, []string{"name", "webUrl", "id", "createdDateTime"})
	printNextPageHint(uiFromContext(ctx), next)
	return nil
}

// SharePointSitesGetCmd gets a site by ID.
type SharePointSitesGetCmd struct {
	ID string `arg:"" required:"" help:"Site ID (format: {hostname},{site-id},{web-id}) or URL"`
}

func (c *SharePointSitesGetCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointSitesGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	item, err := svc.GetSite(ctx, c.ID)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, item)
	}

	printSingleMap(ctx, item)
	return nil
}

// SharePointSitesRootCmd gets the root site.
type SharePointSitesRootCmd struct{}

func (c *SharePointSitesRootCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointSitesGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	item, err := svc.GetRootSite(ctx)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, item)
	}

	printSingleMap(ctx, item)
	return nil
}

// SharePointSitesByPathCmd gets a site by hostname and server-relative path.
type SharePointSitesByPathCmd struct {
	Hostname string `arg:"" required:"" help:"SharePoint hostname (e.g., contoso.sharepoint.com)"`
	Path     string `arg:"" required:"" help:"Server-relative path (e.g., /sites/team)"`
}

func (c *SharePointSitesByPathCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointSitesGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	item, err := svc.GetSiteByPath(ctx, c.Hostname, c.Path)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, item)
	}

	printSingleMap(ctx, item)
	return nil
}

// ============ SEARCH COMMANDS ============

// SharePointSearchCmd searches for sites.
type SharePointSearchCmd struct {
	Query string `arg:"" required:"" help:"Search query"`
	Max   int    `name:"max" default:"20" help:"Maximum results"`
}

func (c *SharePointSearchCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointSitesList)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	items, err := svc.SearchSites(ctx, c.Query, c.Max)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"sites": items})
	}

	printItemTable(ctx, items, []string{"name", "webUrl", "id"})
	return nil
}

// ============ LISTS COMMANDS ============

// SharePointListsCmd groups list-related commands.
type SharePointListsCmd struct {
	List  SharePointListsListCmd  `cmd:"" help:"List lists in a site"`
	Get   SharePointListsGetCmd   `cmd:"" help:"Get list details"`
	Items SharePointListsItemsCmd `cmd:"" help:"Manage list items"`
}

// SharePointListsListCmd lists lists in a site.
type SharePointListsListCmd struct {
	Site string `arg:"" required:"" help:"Site ID"`
	Max  int    `name:"max" default:"20" help:"Maximum lists to return"`
	Page string `name:"page" aliases:"next-token" help:"Resume from next page token"`
}

func (c *SharePointListsListCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointListsList)
	if err != nil {
		return err
	}
	page, err := normalizePageToken(c.Page)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	items, next, err := svc.ListLists(ctx, c.Site, c.Max, page)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"lists": items, "next": next})
	}

	printItemTable(ctx, items, []string{"name", "displayName", "id", "list/template"})
	printNextPageHint(uiFromContext(ctx), next)
	return nil
}

// SharePointListsGetCmd gets list details.
type SharePointListsGetCmd struct {
	Site string `arg:"" required:"" help:"Site ID"`
	List string `arg:"" required:"" help:"List ID"`
}

func (c *SharePointListsGetCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointListsGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	item, err := svc.GetList(ctx, c.Site, c.List)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, item)
	}

	printSingleMap(ctx, item)
	return nil
}

// SharePointListsItemsCmd groups list item commands.
type SharePointListsItemsCmd struct {
	List SharePointListsItemsListCmd `cmd:"" help:"List items in a list"`
}

// SharePointListsItemsListCmd lists items in a list.
type SharePointListsItemsListCmd struct {
	Site string `arg:"" required:"" help:"Site ID"`
	List string `arg:"" required:"" help:"List ID"`
	Max  int    `name:"max" default:"20" help:"Maximum items to return"`
	Page string `name:"page" aliases:"next-token" help:"Resume from next page token"`
}

func (c *SharePointListsItemsListCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointListsList)
	if err != nil {
		return err
	}
	page, err := normalizePageToken(c.Page)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	items, next, err := svc.ListListItems(ctx, c.Site, c.List, c.Max, page)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"items": items, "next": next})
	}

	printItemTable(ctx, items, []string{"id", "createdDateTime", "webUrl"})
	printNextPageHint(uiFromContext(ctx), next)
	return nil
}

// ============ DRIVE (FILES) COMMANDS ============

// SharePointDriveCmd groups drive/file-related commands.
type SharePointDriveCmd struct {
	Ls   SharePointDriveLsCmd   `cmd:"" help:"List drive items"`
	Get  SharePointDriveGetCmd  `cmd:"" help:"Get file content"`
	Stat SharePointDriveStatCmd `cmd:"" help:"Get item metadata"`
}

// SharePointDriveLsCmd lists items in a site's drive.
type SharePointDriveLsCmd struct {
	Site string `arg:"" required:"" help:"Site ID"`
	Path string `name:"path" default:"/" help:"Path within drive"`
	Max  int    `name:"max" default:"20" help:"Maximum items to return"`
	Page string `name:"page" aliases:"next-token" help:"Resume from next page token"`
}

func (c *SharePointDriveLsCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointDriveList)
	if err != nil {
		return err
	}
	page, err := normalizePageToken(c.Page)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	items, next, err := svc.ListDriveItems(ctx, c.Site, c.Path, c.Max, page)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"items": items, "next": next})
	}

	printItemTable(ctx, items, []string{"name", "size", "lastModifiedDateTime", "id"})
	printNextPageHint(uiFromContext(ctx), next)
	return nil
}

// SharePointDriveGetCmd downloads a file from a site's drive.
type SharePointDriveGetCmd struct {
	Site   string `arg:"" required:"" help:"Site ID"`
	Path   string `arg:"" required:"" help:"File path within drive"`
	Out    string `name:"out" help:"Output file path (default: stdout or downloads dir)"`
	ItemID string `name:"item-id" help:"Item ID (alternative to path)"`
}

func (c *SharePointDriveGetCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointDriveGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")

	var content []byte
	if c.ItemID != "" {
		content, err = svc.GetDriveItemByID(ctx, c.Site, c.ItemID)
	} else {
		content, err = svc.GetDriveItem(ctx, c.Site, c.Path)
	}
	if err != nil {
		return err
	}

	// Determine output destination
	outPath := c.Out
	if outPath == "" {
		// Default to onedrive-downloads directory (reuse OneDrive convention)
		var err error
		outPath, err = defaultSharePointDownloadPath(c.Path)
		if err != nil {
			return err
		}
	}

	if outPath == "-" {
		// Write to stdout
		_, err = os.Stdout.Write(content)
		return err
	}

	if err := os.WriteFile(outPath, content, 0644); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"downloaded": true, "path": outPath, "size": len(content)})
	}

	fmt.Fprintf(os.Stdout, "Downloaded to %s (%d bytes)\n", outPath, len(content))
	return nil
}

// SharePointDriveStatCmd gets metadata for a drive item.
type SharePointDriveStatCmd struct {
	Site string `arg:"" required:"" help:"Site ID"`
	Path string `arg:"" required:"" help:"Item path within drive"`
}

func (c *SharePointDriveStatCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capSharePointDriveGet)
	if err != nil {
		return err
	}

	svc := sharepoint.New(rt.Graph, "")
	item, err := svc.StatDriveItem(ctx, c.Site, c.Path)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, item)
	}

	printSingleMap(ctx, item)
	return nil
}

// defaultSharePointDownloadPath returns the default download path for SharePoint files.
// Reuses the OneDrive downloads directory convention.
func defaultSharePointDownloadPath(remotePath string) (string, error) {
	downloadDir, err := config.EnsureOneDriveDownloadsDir()
	if err != nil {
		return "", err
	}

	fileName := filepath.Base(strings.TrimSpace(remotePath))
	if fileName == "." || fileName == "/" || fileName == "" {
		fileName = "download.bin"
	}

	return config.SafeExpandPath(downloadDir, fileName)
}

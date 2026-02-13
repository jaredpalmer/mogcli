package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jaredpalmer/mogcli/internal/config"
	"github.com/jaredpalmer/mogcli/internal/outfmt"
	"github.com/jaredpalmer/mogcli/internal/services/onedrive"
)

type OneDriveCmd struct {
	LS    OneDriveListCmd  `cmd:"" name:"ls" help:"List files and folders"`
	Get   OneDriveGetCmd   `cmd:"" help:"Download file contents"`
	Put   OneDrivePutCmd   `cmd:"" help:"Upload file contents"`
	Mkdir OneDriveMkdirCmd `cmd:"" help:"Create folder"`
	RM    OneDriveRmCmd    `cmd:"" name:"rm" help:"Delete item"`
}

type OneDriveListCmd struct {
	Path string `name:"path" default:"/" help:"Remote path"`
	Max  int    `name:"max" default:"100" help:"Maximum items to return"`
	Page string `name:"page" aliases:"next-token" help:"Resume from next page token"`
	User string `name:"user" help:"App-only target user override (UPN or user ID)"`
}

func (c *OneDriveListCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capOneDriveLS)
	if err != nil {
		return err
	}
	targetUser, err := resolveAppOnlyTargetUser(rt.Profile, c.User)
	if err != nil {
		return err
	}
	page, err := normalizePageToken(c.Page)
	if err != nil {
		return err
	}

	svc := onedrive.New(rt.Graph, targetUser)
	items, next, err := svc.List(ctx, c.Path, c.Max, page)
	if err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"items": items, "next": next})
	}

	printItemTable(ctx, items, []string{"name", "id", "size", "lastModifiedDateTime"})
	printNextPageHint(uiFromContext(ctx), next)
	return nil
}

type OneDriveGetCmd struct {
	Path string `arg:"" required:"" help:"Remote file path"`
	Out  string `name:"out" aliases:"output" help:"Output file path"`
	User string `name:"user" help:"App-only target user override (UPN or user ID)"`
}

func (c *OneDriveGetCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capOneDriveGet)
	if err != nil {
		return err
	}
	targetUser, err := resolveAppOnlyTargetUser(rt.Profile, c.User)
	if err != nil {
		return err
	}

	svc := onedrive.New(rt.Graph, targetUser)
	content, err := svc.Get(ctx, c.Path)
	if err != nil {
		return err
	}
	expanded, err := resolveOneDriveOutPath(c.Path, c.Out)
	if err != nil {
		return err
	}
	if expanded == "" {
		return usage("output path is required")
	}

	if err := os.MkdirAll(filepath.Dir(expanded), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(expanded, content, 0o600); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"path": expanded, "bytes": len(content)})
	}

	fmt.Fprintf(os.Stdout, "Saved %d bytes to %s\n", len(content), expanded)
	return nil
}

type OneDrivePutCmd struct {
	LocalPath  string `arg:"" required:"" help:"Local file path"`
	RemotePath string `name:"path" required:"" help:"Remote destination path"`
	User       string `name:"user" help:"App-only target user override (UPN or user ID)"`
}

func (c *OneDrivePutCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capOneDrivePut)
	if err != nil {
		return err
	}
	targetUser, err := resolveAppOnlyTargetUser(rt.Profile, c.User)
	if err != nil {
		return err
	}

	localPath, err := resolveOneDrivePutLocalPath(c.LocalPath)
	if err != nil {
		return err
	}
	if localPath == "" {
		return usage("local file path is required")
	}

	content, err := os.ReadFile(localPath)
	if err != nil {
		return fmt.Errorf("read local file: %w", err)
	}

	svc := onedrive.New(rt.Graph, targetUser)
	if err := svc.Put(ctx, c.RemotePath, content); err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"uploaded": c.RemotePath, "bytes": len(content)})
	}

	fmt.Fprintf(os.Stdout, "Uploaded %s (%d bytes) -> %s\n", localPath, len(content), c.RemotePath)
	return nil
}

type OneDriveMkdirCmd struct {
	Path string `name:"path" required:"" help:"Remote folder path"`
	User string `name:"user" help:"App-only target user override (UPN or user ID)"`
}

func (c *OneDriveMkdirCmd) Run(ctx context.Context) error {
	rt, err := resolveRuntime(ctx, capOneDriveMkdir)
	if err != nil {
		return err
	}
	targetUser, err := resolveAppOnlyTargetUser(rt.Profile, c.User)
	if err != nil {
		return err
	}

	svc := onedrive.New(rt.Graph, targetUser)
	if err := svc.Mkdir(ctx, c.Path); err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"created": c.Path})
	}

	fmt.Fprintf(os.Stdout, "Created %s\n", c.Path)
	return nil
}

type OneDriveRmCmd struct {
	Path string `name:"path" required:"" help:"Remote path to delete"`
	User string `name:"user" help:"App-only target user override (UPN or user ID)"`
}

func (c *OneDriveRmCmd) Run(ctx context.Context) error {
	flags := rootFlagsFromContext(ctx)
	if flags == nil {
		flags = &RootFlags{}
	}
	if err := confirmDestructive(ctx, flags, fmt.Sprintf("delete %s", c.Path)); err != nil {
		return err
	}

	rt, err := resolveRuntime(ctx, capOneDriveRM)
	if err != nil {
		return err
	}
	targetUser, err := resolveAppOnlyTargetUser(rt.Profile, c.User)
	if err != nil {
		return err
	}

	svc := onedrive.New(rt.Graph, targetUser)
	if err := svc.Remove(ctx, c.Path); err != nil {
		return err
	}

	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(os.Stdout, map[string]any{"deleted": c.Path})
	}

	fmt.Fprintf(os.Stdout, "Deleted %s\n", c.Path)
	return nil
}

func resolveOneDrivePutLocalPath(raw string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve current directory: %w", err)
	}
	return config.SafeExpandPath(cwd, strings.TrimSpace(raw))
}

func resolveOneDriveOutPath(remotePath string, outArg string) (string, error) {
	outPath := strings.TrimSpace(outArg)
	if outPath == "" {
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

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve current directory: %w", err)
	}

	return config.SafeExpandPath(cwd, outPath)
}

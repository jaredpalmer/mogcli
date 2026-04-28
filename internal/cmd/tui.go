package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/jaredpalmer/mogcli/internal/auth"
	"github.com/jaredpalmer/mogcli/internal/config"
	"github.com/jaredpalmer/mogcli/internal/errfmt"
	"github.com/jaredpalmer/mogcli/internal/graph"
	"github.com/jaredpalmer/mogcli/internal/profile"
	"github.com/jaredpalmer/mogcli/internal/tui"
)

// TUICmd launches the interactive TUI.
type TUICmd struct{}

// Run starts the TUI application.
func (c *TUICmd) Run(ctx context.Context) error {
	flags := rootFlagsFromContext(ctx)
	profileOverride := ""
	if flags != nil {
		profileOverride = flags.Profile
	}

	store := profile.NewStore()
	activeProfile, err := store.Resolve(profileOverride)
	if err != nil {
		return fmt.Errorf("resolve active profile: %w", err)
	}

	// Initialize auth manager
	authManager := auth.NewManager()

	// Initialize graph client
	graphClient := graph.NewClient(func(ctx context.Context, scopes []string) (string, error) {
		switch normalizeAuthMode(activeProfile.AuthMode) {
		case profile.AuthModeAppOnly:
			if !strings.EqualFold(activeProfile.Audience, profile.AudienceEnterprise) {
				return "", errfmt.NewUserFacingError(appOnlyEnterpriseOnlyMessage, nil)
			}
			return authManager.AcquireAppOnlyToken(ctx, activeProfile.Name, activeProfile.ClientID, activeProfile.Authority)
		default:
			return authManager.AcquireDelegatedToken(
				ctx,
				activeProfile.Name,
				activeProfile.ClientID,
				activeProfile.Authority,
				scopes,
				activeProfile.AccountID,
				activeProfile.TenantID,
			)
		}
	})

	// Run the TUI
	if err := tui.Run(activeProfile, authManager, graphClient); err != nil {
		return err
	}

	return nil
}

// ensure ProfileRecord alias exists for TUI
func init() {
	// This ensures config.ProfileRecord is used correctly
	_ = config.ProfileRecord{}
}

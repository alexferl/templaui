package form

import style "github.com/alexferl/templaui/internal/style"

// Color represents form control color modifiers for validation states and styling.
type Color = style.Color

const (
	IsBlack   Color = style.IsBlack   // Black form control styling
	IsDark    Color = style.IsDark    // Dark form control styling
	IsDanger  Color = style.IsDanger  // Danger/error state (red) - validation failures
	IsInfo    Color = style.IsInfo    // Info state (blue) - informational feedback
	IsLight   Color = style.IsLight   // Light form control styling
	IsLink    Color = style.IsLink    // Link-style form control coloring
	IsPrimary Color = style.IsPrimary // Primary brand color styling
	IsSuccess Color = style.IsSuccess // Success state (green) - validation success
	IsText    Color = style.IsText    // Text-only form control styling
	IsWarning Color = style.IsWarning // Warning state (yellow) - validation warnings
	IsWhite   Color = style.IsWhite   // White form control styling
)

// Size represents form control size modifiers for consistent scaling.
type Size = style.Size

const (
	IsSmall  Size = style.IsSmall  // Small form control size
	IsNormal Size = style.IsNormal // Normal form control size (default)
	IsMedium Size = style.IsMedium // Medium form control size
	IsLarge  Size = style.IsLarge  // Large form control size
)

// IconPosition represents icon positioning within form controls.
type IconPosition string

const (
	IsLeft  IconPosition = "is-left"  // Position icon on the left side of form control
	IsRight IconPosition = "is-right" // Position icon on the right side of form control
)

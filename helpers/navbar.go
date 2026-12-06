package helpers

// NavbarFixed represents body-level padding helpers for fixed navbars.
//
// Use these constants on the body element (via DocumentProps.BodyClass)
// when the navbar is fixed to the viewport, so that page content is not
// hidden underneath it. The helper must match the navbar's fixed mode.
type NavbarFixed string

const (
	HasNavbarFixedTop           NavbarFixed = "has-navbar-fixed-top"            // Offset content for a top-fixed navbar
	HasNavbarFixedTopDesktop    NavbarFixed = "has-navbar-fixed-top-desktop"    // Offset content from desktop up
	HasNavbarFixedTopTouch      NavbarFixed = "has-navbar-fixed-top-touch"      // Offset content on touch devices
	HasNavbarFixedBottom        NavbarFixed = "has-navbar-fixed-bottom"         // Offset content for a bottom-fixed navbar
	HasNavbarFixedBottomDesktop NavbarFixed = "has-navbar-fixed-bottom-desktop" // Offset content from desktop up
	HasNavbarFixedBottomTouch   NavbarFixed = "has-navbar-fixed-bottom-touch"   // Offset content on touch devices

	// Spaced variants also account for the navbar's extra vertical padding,
	// for navbars built with NavbarProps.IsSpaced.
	HasSpacedNavbarFixedTop    NavbarFixed = "has-spaced-navbar-fixed-top"    // Offset content for a spaced, top-fixed navbar
	HasSpacedNavbarFixedBottom NavbarFixed = "has-spaced-navbar-fixed-bottom" // Offset content for a spaced, bottom-fixed navbar
)

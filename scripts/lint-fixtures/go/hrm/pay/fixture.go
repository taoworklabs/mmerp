//go:build lintfixture

// Package pay plants an import the payroll layering forbids: the engine knows no country.
package pay

import _ "github.com/taoworklabs/mmerp/internal/modules/hrm/localisation/vn" // depguard

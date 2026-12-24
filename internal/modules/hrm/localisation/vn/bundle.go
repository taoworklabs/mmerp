// Package vn is Vietnam: its policy bundle, and in Go what policy data cannot say yet: pay for
// the days worked, overtime, unused leave and the allowances on leaving.
package vn

import (
	_ "embed"
	"strings"
	"sync"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

//go:embed bundle.json
var bundleFile []byte

// Extension is the part of Vietnam written in Go.
var Extension = pay.Extension{Provides: []pay.Capability{pay.AnnualReconciliation, pay.StatutoryReporting, pay.Leave, pay.TerminationBenefits}}

// Bundle is the policy shipped with this version.
var Bundle = sync.OnceValues(func() (pay.Bundle, error) { return pay.Parse(bundleFile, Extension) })

//go:embed released/2026-12.4.json
var seededFile []byte

// Seeded is the bundle that says what the legal parameters did before there were bundles: values a
// customer set then were set over these, one rate of the employer's for two funds among them.
var Seeded = sync.OnceValues(func() (pay.Bundle, error) { return pay.Parse(seededFile, Extension) })

// Region is the jurisdiction of a minimum wage region (1-4).
func Region(region string) string { return "vn.r" + region }

// LegalKey is the name the legal parameters API gives a param, where a region is part of it.
func LegalKey(id, jurisdiction string) string {
	key := strings.TrimPrefix(id, "vn.")
	if region, ok := strings.CutPrefix(jurisdiction, "vn.r"); ok {
		return key + "_region_" + region
	}
	return key
}

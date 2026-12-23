// Package vn is Vietnam: its policy bundle, and in Go what policy data cannot say yet: pay for
// the days worked, overtime, unused leave and the allowances on leaving.
package vn

import (
	_ "embed"
	"slices"
	"sync"

	"github.com/shopspring/decimal"

	"github.com/taoworklabs/mmerp/internal/modules/hrm/pay"
)

//go:embed bundle.json
var bundleFile []byte

// Extension is the part of Vietnam written in Go.
var Extension = pay.Extension{Provides: []pay.Capability{pay.AnnualReconciliation, pay.StatutoryReporting, pay.Leave, pay.TerminationBenefits}}

// Bundle is the policy shipped with this version.
var Bundle = sync.OnceValues(func() (pay.Bundle, error) { return pay.Parse(bundleFile, Extension) })

// elementsFrom is when the bundle's elements begin. Each has one version so far.
const elementsFrom = "2026-01-01"

// Policy resolves the bundle for a minimum wage region (1-4), with the tenant's parameters in
// place of the bundle's: values by stored key, already the versions in force for the period.
func Policy(values map[string]decimal.Decimal, brackets []pay.Bracket, region string) (*pay.Policy, error) {
	b, err := Bundle()
	if err != nil {
		return nil, err
	}
	params := []pay.Param{{ID: "vn.pit_brackets", Kind: pay.Brackets, From: elementsFrom, Brackets: brackets}}
	for _, p := range b.Params {
		if p.Kind == pay.Brackets || slices.ContainsFunc(params, func(q pay.Param) bool { return q.ID == p.ID && q.Jurisdiction == p.Jurisdiction }) {
			continue
		}
		v, ok := values[StoredKey(p)]
		if !ok {
			return nil, &pay.Unsupported{Code: pay.ParamMissing, Object: p.ID}
		}
		params = append(params, pay.Param{ID: p.ID, Kind: p.Kind, Jurisdiction: p.Jurisdiction, From: elementsFrom, Value: v.String()})
	}
	b.Params = params
	return b.Resolve(Extension, elementsFrom, elementsFrom, "vn.r"+region)
}

// StoredKey is a param's key in hrm.legal_params, where a region is part of the key.
func StoredKey(p pay.Param) string {
	key := p.ID[len("vn."):]
	if p.Jurisdiction != "" {
		return key + "_region_" + p.Jurisdiction[len("vn.r"):]
	}
	return key
}

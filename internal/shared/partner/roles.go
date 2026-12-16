package partner

import (
	"context"
	"slices"
	"strings"
)

// PartnerRole is a product's record made over a partner: a customer in Sales, a supplier in Purchasing.
type PartnerRole struct {
	Type        string `json:"type" doc:"The record's type: sales.customer, purchase.supplier"`
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	OrgUnitName string `json:"org_unit_name"`
	Active      bool   `json:"active"`
}

type PartnerRoleList struct {
	Items []PartnerRole `json:"items" nullable:"false"`
}

// RoleSource lists one product's roles over a partner, only those the actor may view; it runs one
// query whatever the number of roles.
type RoleSource func(ctx context.Context, partnerID int64) ([]PartnerRole, error)

// SetRoleSources is called once by the composition root: the products sit above partners, so
// they hand their roles in rather than partners reading their tables.
func (s *Service) SetRoleSources(src ...RoleSource) { s.roles = src }

// Roles lists the partner's roles the actor may view, by type then code; a partner the actor may
// not view does not exist.
func (s *Service) Roles(ctx context.Context, id int64) (PartnerRoleList, error) {
	out := PartnerRoleList{Items: []PartnerRole{}}
	if err := s.Visible(ctx, id); err != nil {
		return out, err
	}
	for _, src := range s.roles {
		r, err := src(ctx, id)
		if err != nil {
			return out, err
		}
		out.Items = append(out.Items, r...)
	}
	slices.SortStableFunc(out.Items, func(a, b PartnerRole) int {
		if c := strings.Compare(a.Type, b.Type); c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(a.Code), strings.ToLower(b.Code))
	})
	return out, nil
}

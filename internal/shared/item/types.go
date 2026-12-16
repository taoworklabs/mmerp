package item

import (
	"net/http"

	"github.com/taoworklabs/mmerp/internal/platform"
)

const (
	// Viewing needs the permission anywhere; managing needs it tenant-wide.
	PermView   = "item.view"
	PermManage = "item.manage"
)

var ErrCodeTaken = &platform.Error{Status: http.StatusConflict, Code: "item_code_taken"}

// ErrTrackingLocked: an item with stock moves keeps its tracking.
var ErrTrackingLocked = &platform.Error{Status: http.StatusConflict, Code: "item_tracking_locked"}

// ErrNegativeNotQuantity: only quantity-tracked items may go below zero.
var ErrNegativeNotQuantity = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "item_negative_not_quantity"}

// ErrInvalidVatRate: the item's default VAT rate is not in the catalogue.
var ErrInvalidVatRate = &platform.Error{Status: http.StatusUnprocessableEntity, Code: "invalid_vat_rate"}

// How an item is followed in stock.
const (
	TrackNone     = "none"
	TrackQuantity = "quantity"
	TrackLot      = "lot"
	TrackSerial   = "serial"
)

// ItemFields are what an edit may change; the code is set once, at creation.
type ItemFields struct {
	Name    string `json:"name" minLength:"1" maxLength:"300"`
	Unit    string `json:"unit" minLength:"1" maxLength:"30"`
	Price   int64  `json:"price" minimum:"0" doc:"Default unit price in đồng"`
	VatRate string `json:"vat_rate" maxLength:"5" doc:"A VAT rate code: see list-vat-rates"`
	Active  bool   `json:"active"`
	// Absent on create: none and false; absent on update: unchanged.
	Tracking      *string `json:"tracking,omitempty" enum:"none,quantity,lot,serial"`
	AllowNegative *bool   `json:"allow_negative,omitempty"`
}

type NewItem struct {
	Code string `json:"code,omitempty" maxLength:"50" doc:"Empty or absent: issued from the item.item code series"`
	ItemFields
}

type Item struct {
	ID            int64  `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name" minLength:"1" maxLength:"300"`
	Unit          string `json:"unit" minLength:"1" maxLength:"30"`
	Price         int64  `json:"price" minimum:"0" doc:"Default unit price in đồng"`
	VatRate       string `json:"vat_rate" maxLength:"5" doc:"A VAT rate code: see list-vat-rates"`
	Active        bool   `json:"active"`
	Tracking      string `json:"tracking" enum:"none,quantity,lot,serial"`
	AllowNegative bool   `json:"allow_negative"`
}

// ItemDetail is one item as its page reads it.
type ItemDetail struct {
	Item
	Version int32 `json:"version"`
	// edit, for who may manage the catalogue.
	AllowedActions []string `json:"allowed_actions" nullable:"false"`
}

// ItemPatch changes some of an item's fields, made on the item as read at Version; a field left
// out is unchanged. None may be cleared.
type ItemPatch struct {
	Version       int32   `json:"version" doc:"The item's version the edit was made on; another is version_conflict"`
	Name          *string `json:"name,omitempty" minLength:"1" maxLength:"300" nullable:"false"`
	Unit          *string `json:"unit,omitempty" minLength:"1" maxLength:"30" nullable:"false"`
	Price         *int64  `json:"price,omitempty" minimum:"0" nullable:"false"`
	VatRate       *string `json:"vat_rate,omitempty" maxLength:"5" nullable:"false"`
	Active        *bool   `json:"active,omitempty" nullable:"false"`
	Tracking      *string `json:"tracking,omitempty" enum:"none,quantity,lot,serial" nullable:"false"`
	AllowNegative *bool   `json:"allow_negative,omitempty" nullable:"false"`
}

// patchKeys are ItemPatch's fields, none of which may be sent as null.
var patchKeys = []string{"name", "unit", "price", "vat_rate", "active", "tracking", "allow_negative"}

type ItemFilter struct {
	Q      string `query:"q" maxLength:"100"`
	Active string `query:"active" enum:"true,false"`
	Sort   string `query:"sort" enum:"code,-code,name,-name" default:"code"`
	platform.Paging
}

type ItemList struct {
	Items []Item `json:"items" nullable:"false"`
	Total int64  `json:"total"`
}

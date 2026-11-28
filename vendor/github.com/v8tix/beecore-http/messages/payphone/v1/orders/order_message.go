// Package orders holds PayPhone's order wire-shape DTOs. Unlike this
// directory's confirm subpackage (a genuine wire contract, marshaled and
// POSTed to PayPhone's confirm API), PayPhoneOrder/PayPhoneProduct are not
// currently sent over HTTP by any consumer -- PayPhone's own JS widget
// handles the actual charge client-side. They're shared here as the
// canonical shape of "a PayPhone order" for local validation and audit-trail
// purposes, not because a real HTTP call marshals them today. They
// deliberately don't implement kawa's Req/Res markers for that reason.
package orders

// PayPhoneProduct is a single line item in PayPhoneOrder's wire-shaped
// product list.
type PayPhoneProduct struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	Tax         float64 `json:"tax,omitempty"`
	Discount    float64 `json:"discount,omitempty"`
}

// PayPhoneOrder is PayPhone's order wire shape.
type PayPhoneOrder struct {
	ClientTransactionID string            `json:"clientTransactionId"`
	Products            []PayPhoneProduct `json:"products"`
	Amount              float64           `json:"amount"`
	Tax                 float64           `json:"tax"`
	Service             float64           `json:"service"`
	Tip                 float64           `json:"tip"`
	Currency            string            `json:"currency"`
	Reference           string            `json:"reference,omitempty"`
}

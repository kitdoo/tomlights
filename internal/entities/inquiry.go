package entities

// Inquiry is a visitor's order inquiry from the site form: contact details,
// the products by SKU with free-text quantities, and the project. It is
// emailed to the shop, never stored.
type Inquiry struct {
	Name    string `normalize:"trim"`
	Email   string `normalize:"trim"`
	Phone   string `normalize:"trim"`
	Message string `normalize:"trim"`
	Items   []InquiryItem
}

// InquiryItem is one product row: the SKU and a free-text quantity
// ("20 m", "10 kom."); Quantity may be empty.
type InquiryItem struct {
	SKU      string `normalize:"trim"`
	Quantity string `normalize:"trim"`
}

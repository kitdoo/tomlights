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

// InquiryMaxQuantity bounds InquiryItem.Quantity (proto validates the same).
const InquiryMaxQuantity = 5000

// InquiryItem is one product row: the SKU and the number of pieces,
// 1–InquiryMaxQuantity.
type InquiryItem struct {
	SKU      string `normalize:"trim"`
	Quantity int32
}

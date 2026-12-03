package mongo

import "testing"

func TestCatalogOrderPutsFeaturedFirst(t *testing.T) {
	// A featured product at the last position still comes before every
	// other product, and each group keeps its sort position order.
	if catalogOrder(true, 1<<31-1) >= catalogOrder(false, 0) {
		t.Fatal("featured not first")
	}
	if catalogOrder(false, 10) >= catalogOrder(false, 20) || catalogOrder(true, 10) >= catalogOrder(true, 20) {
		t.Fatal("sort position order lost")
	}
}

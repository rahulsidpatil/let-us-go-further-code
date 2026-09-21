package catalog

import "testing"

var result int64

func fixture(size int) []Product {
	products := make([]Product, size)
	for i := range products {
		products[i] = Product{Category: []string{"books", "tools", "food"}[i%3], Cents: int64(i + 1)}
	}
	return products
}

func TestIndexMatchesDirectCalculation(t *testing.T) {
	products := fixture(200)
	index := NewIndex(products)
	for _, category := range []string{"books", "tools", "food", "missing"} {
		if got, want := index.Total(category), DirectTotal(products, category); got != want {
			t.Fatalf("Total(%q)=%d want %d", category, got, want)
		}
	}
}

func BenchmarkDirect(b *testing.B) {
	products := fixture(200)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result = DirectTotal(products, "books")
	}
}

func BenchmarkIndexed(b *testing.B) {
	index := NewIndex(fixture(200))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		result = index.Total("books")
	}
}

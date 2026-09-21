package catalog

type Product struct {
	Category string
	Cents    int64
}

func DirectTotal(products []Product, category string) int64 {
	var total int64
	for _, product := range products {
		if product.Category == category {
			total += product.Cents
		}
	}
	return total
}

type Index struct{ totals map[string]int64 }

func NewIndex(products []Product) Index {
	totals := make(map[string]int64)
	for _, product := range products {
		totals[product.Category] += product.Cents
	}
	return Index{totals: totals}
}

func (i Index) Total(category string) int64 { return i.totals[category] }

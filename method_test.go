package sendcloud_test

import (
	"testing"

	"github.com/afosto/sendcloud-go"
	"github.com/stretchr/testify/assert"
)

func TestToMethodAmountInCents(t *testing.T) {
	method := (&sendcloud.MethodResponse{
		Price:     4.35,
		Countries: []sendcloud.CountryResponse{{Iso2: "NL", Price: 4.35}},
	}).ToMethod()

	assert.Equal(t, int64(435), method.Amount)
	assert.Equal(t, int64(435), method.Countries[0].Amount)
}

func TestToMethodWeightInGrams(t *testing.T) {
	small := (&sendcloud.MethodResponse{MinWeight: "0.501", MaxWeight: "1.001"}).ToMethod()
	large := (&sendcloud.MethodResponse{MinWeight: "1.001", MaxWeight: "2.001"}).ToMethod()

	assert.Equal(t, int64(1001), small.MaxWeight)
	assert.Equal(t, int64(1001), large.MinWeight)
}

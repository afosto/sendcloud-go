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

package d2smagicattributes

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/gucio321/d2d2s/internal/datareader"
	"github.com/gucio321/d2d2s/internal/datautils"
)

func testdataString() map[string]*MagicAttribute {
	return map[string]*MagicAttribute{
		"2 * 8 != 7": {
			Name:   "{0} * {1} != {2}",
			Values: []int64{2, 8, 7},
		},
		"Adds 20-40 Poison Damage over 3 Seconds": {
			Name:   "Adds {2}-{0} Poison Damage over {1} Seconds",
			Values: []int64{40, 3, 20},
		},
	}
}

func Test_String(t *testing.T) {
	for key, value := range testdataString() {
		s := value.String()

		assert.Equal(t, key, s, fmt.Sprintf("unexpected name received: %s, expected %s", s, key))
	}
}

func testdata() map[*MagicAttributes][]byte {
	return map[*MagicAttributes][]byte{
		{
			{333, "-{0}% To Enemy Fire Resistance", []int64{20}},
			{20, "+{0}% Increased chance of blocking", []int64{60}},
		}: {
			77, 41, 40, 240, 255, 1,
		},
	}
}

func Test_Load(t *testing.T) {
	for key, value := range testdata() {
		sr := datareader.NewReader(value)
		m := &MagicAttributes{}

		if err := m.Load(sr); err != nil {
			t.Error(err)
		}

		assert.Equal(t, key, m, "unexpected magicall attributes recceived")
	}
}

func Test_Encode(t *testing.T) {
	for key, value := range testdata() {
		sw := datautils.CreateStreamWriter()

		if err := key.Encode(sw); err != nil {
			t.Error(err)
		}

		sw.Align()

		assert.Equal(t, value, sw.GetBytes(), "Unexpected data encoded")
	}
}

func TestPropertyDataIsIndependent(t *testing.T) {
	prop := GetPropertyData(0)
	if prop == nil || len(prop.Bits) != 1 {
		t.Fatal("missing strength property")
	}

	prop.Name = ""
	prop.Bits[0] = 0

	got := GetPropertyData(0)
	assert.Equal(t, "+{0} to Strength", got.Name)
	assert.Equal(t, []uint{8}, got.Bits)
	assert.Nil(t, GetPropertyData(4))
	assert.Nil(t, GetPropertyData(^uint16(0)))
}

func BenchmarkMagicAttributesRoundTrip(b *testing.B) {
	for want, input := range testdata() {
		b.Run(fmt.Sprintf("%d_bytes", len(input)), func(b *testing.B) {
			var (
				attrs  MagicAttributes
				output []byte
			)

			b.ReportAllocs()

			for b.Loop() {
				attrs = nil

				if err := attrs.Load(datareader.NewReader(input)); err != nil {
					b.Fatal(err)
				}

				sw := datautils.CreateStreamWriter()
				if err := attrs.Encode(sw); err != nil {
					b.Fatal(err)
				}

				sw.Align()
				output = sw.GetBytes()
			}

			assert.Equal(b, *want, attrs)
			assert.Equal(b, input, output)
		})
	}
}

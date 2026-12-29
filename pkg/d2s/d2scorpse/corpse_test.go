package d2scorpse

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gucio321/d2d2s/internal/datareader"
	"github.com/gucio321/d2d2s/internal/datautils"
	"github.com/gucio321/d2d2s/pkg/common"
)

// Nonzero bytes make sure the opaque part of a corpse survives encoding.
const corpseHeader = "JM\x01\x00" + "abcdefghijkl"

func TestCorpseRoundTrip(t *testing.T) {
	// A simple item with the four-byte type code "hp1 " packed at bit 76.
	const potion = "JM\x00\x00\x20\x00\x00\x00\x00\x80\x06\x17\x03\x02"

	for _, tc := range []struct {
		name     string
		data     string
		dead     bool
		itemCode string
	}{
		{"alive", "JM\x00\x00", false, ""},
		{"empty corpse", corpseHeader + "JM\x00\x00", true, ""},
		{"corpse with item", corpseHeader + "JM\x01\x00" + potion, true, "hp1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := New()
			reader := datareader.NewReader([]byte(tc.data + "!"))
			require.NoError(t, c.Load(reader))
			require.Equal(t, byte('!'), reader.GetByte(), "next section")

			if tc.dead {
				require.NotNil(t, c.Items)
				if tc.itemCode != "" {
					require.Len(t, c.Items.List, 1)
					require.Equal(t, tc.itemCode, c.Items.List[0].TypeCode)
				} else {
					require.Empty(t, c.Items.List)
				}
			} else {
				require.Nil(t, c.Items)
			}

			writer := datautils.CreateStreamWriter()
			require.NoError(t, c.Encode(writer))
			require.Equal(t, []byte(tc.data), writer.GetBytes())
		})
	}
}

func TestCorpseInvalidHeaders(t *testing.T) {
	require.ErrorIs(t, New().Load(datareader.NewReader([]byte("XX"))), common.ErrUnexpectedHeader)
	require.ErrorIs(t, New().Load(datareader.NewReader([]byte(corpseHeader+"XX"))), common.ErrUnexpectedHeader)

	err := New().Load(datareader.NewReader([]byte(corpseHeader + "JM\x01\x00XX")))
	require.ErrorContains(t, err, "error loading corpse items list")
}

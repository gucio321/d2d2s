package d2smercenary

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gucio321/d2d2s/internal/datareader"
	"github.com/gucio321/d2d2s/internal/datautils"
	"github.com/gucio321/d2d2s/pkg/common"
	"github.com/gucio321/d2d2s/pkg/d2s/d2senums"
	"github.com/gucio321/d2d2s/pkg/d2s/d2sitems"
	"github.com/gucio321/d2d2s/pkg/d2s/d2sitems/itemdata"
	"github.com/gucio321/d2d2s/pkg/d2s/d2smercenary/d2smercenarytype"
)

// The header and equipment are stored in separate parts of the save.
type mercenaryData struct {
	header []byte
	items  []byte
}

func testdata() map[*Mercenary]mercenaryData {
	spear := &d2sitems.Item{
		Identified: true,
		Version:    101,
		TypeCode:   "spr",
		Type:       itemdata.Spear,
		TypeID:     itemdata.ItemTypeIDWeapon,
		TypeName:   "Spear",
		BaseDamage: &itemdata.WeaponDamage{TwoMin: 3, TwoMax: 15},
		ID:         0x12345678,
		Level:      10,
		Quality:    d2senums.ItemQualityNormal,
	}
	spear.Location.LocationID = d2senums.LocationEquipped
	spear.Location.EquippedID = d2senums.EquippedRightHand
	spear.ExtraStats.Durability.Max = 30
	spear.ExtraStats.Durability.Current = 30

	unarmed := New()
	unarmed.ID = 1

	return map[*Mercenary]mercenaryData{
		New(): {header: make([]byte, 14), items: []byte("jf")},
		unarmed: {
			header: []byte{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			items:  []byte("jfJM\x00\x00"),
		},
		{
			Died: 1,
			ID:   0x76543210,
			Name: 0x0123,
			Type: &d2smercenarytype.MercenaryType{
				Class:      d2smercenarytype.MercDesert,
				Attribute:  d2smercenarytype.MercAttributeDefensive,
				Difficulty: d2senums.DifficultyNightmare,
			},
			Experience: 0x09abcdef,
			Items:      &d2sitems.Items{List: []*d2sitems.Item{spear}},
		}: {
			header: []byte{1, 0, 0x10, 0x32, 0x54, 0x76, 0x23, 0x01, 10, 0, 0xef, 0xcd, 0xab, 0x09},
			items: []byte("jfJM\x01\x00" +
				"JM\x10\x00\x00\x00\x65\x84\x00\x30\x07\x27\x07\x02" +
				"\x3c\x2b\x1a\x09\x85\xc0\xc3\xc3\x7f"),
		},
	}
}

func Test_Load(t *testing.T) {
	const golem = "kf\x00"

	for want, data := range testdata() {
		sr := datareader.NewReader(append(data.header, 0xff))
		m := New()
		m.LoadHeader(sr)
		assert.Equal(t, byte(0xff), sr.GetByte())
		require.NoError(t, sr.Error())

		sr = datareader.NewReader(append(data.items, golem...))
		require.NoError(t, m.LoadMercItems(sr))
		assert.Equal(t, want, m, "mercenary ID %x", want.ID)
		assert.Equal(t, []byte(golem), sr.GetBytes(len(golem)))
		require.NoError(t, sr.Error())
	}
}

func Test_Encode(t *testing.T) {
	for m, want := range testdata() {
		sw := datautils.CreateStreamWriter()
		m.EncodeHeader(sw)
		assert.Equal(t, want.header, sw.GetBytes())

		sw = datautils.CreateStreamWriter()
		m.EncodeItems(sw)
		assert.Equal(t, want.items, sw.GetBytes())
	}
}

func Test_LoadErrors(t *testing.T) {
	sr := datareader.NewReader(make([]byte, 13))
	New().LoadHeader(sr)
	assert.ErrorIs(t, sr.Error(), io.EOF)

	m := New()
	assert.ErrorIs(t, m.LoadMercItems(datareader.NewReader([]byte("kf"))), common.ErrUnexpectedHeader)

	m.ID = 1
	assert.ErrorIs(t, m.LoadMercItems(datareader.NewReader([]byte("jfkf"))), common.ErrUnexpectedHeader)

	sr = datareader.NewReader([]byte("jfJM\x01\x00kf"))
	assert.ErrorContains(t, m.LoadMercItems(sr), "unexpected item signature")
}

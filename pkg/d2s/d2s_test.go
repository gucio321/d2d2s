package d2s

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/gucio321/d2d2s/internal/testdata"
	"github.com/gucio321/d2d2s/pkg/d2s/d2sstats"
)

func Test_Load(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		charname string
	}{
		// {"empty character created by d2d2s.New()", "example.d2s", "example"},
		{"New character created by Diablo II: Lord of Destruction v1.14d", "newGameChar.d2s", "emptychar"},
	}

	for _, test := range tests {
		t.Run(test.name, func(tt *testing.T) {
			data, err := testdata.Testdata.ReadFile(test.filename)
			if err != nil {
				tt.Fatal(err)
			}

			x, err := Load(data)
			if err != nil {
				tt.Fatal(err)
			}

			assert.Equal(tt, test.charname, x.Name, "Unexpected name read")
		})
	}
}

func Test_LoadEncode(t *testing.T) {
	mxl := New()
	mxl.Stats.UserStatMap(
		map[d2sstats.StatID]int{
			d2sstats.Strength:       11,
			d2sstats.Energy:         11,
			d2sstats.Dexterity:      11,
			d2sstats.Vitality:       11,
			d2sstats.UnusedStats:    11,
			d2sstats.UnusedSkills:   8,
			d2sstats.CurrentHP:      21,
			d2sstats.MaxHP:          21,
			d2sstats.CurrentMana:    21,
			d2sstats.MaxMana:        21,
			d2sstats.CurrentStamina: 21,
			d2sstats.MaxStamina:     21,
			d2sstats.Level:          8,
			d2sstats.Experience:     32,
			d2sstats.Gold:           22,
			d2sstats.StashedGold:    25,
			88:                      48,
		},
	)
	mxl.Skills.SetSkillsCount(95)
	mxl.Items.IgnoreErrors()

	tests := []struct {
		name     string
		filename string
		base     *D2S
	}{
		//{"empty character created by d2d2s.New()", "example.d2s"},
		{"New character created by Diablo II: Lord of Destruction v1.14d", "newGameChar.d2s", New()},
		//{"MedianXL char", "maxsocket.d2s", mxl},
	}

	for _, test := range tests {
		t.Run(test.name, func(tt *testing.T) {
			data, err := testdata.Testdata.ReadFile(test.filename)
			if err != nil {
				tt.Fatal(err)
			}

			if err := test.base.Load(data); err != nil {
				tt.Fatal(err)
			}

			out, err := test.base.Encode()
			if err != nil {
				tt.Fatal(err)
			}

			assert.Equal(tt, data, out, "Unexpected character data after encoding")
		})
	}
}

func Test_New(t *testing.T) {
	x := New()
	if _, err := x.Encode(); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkCharacterSaveRoundTrip(b *testing.B) {
	input, err := testdata.Testdata.ReadFile("newGameChar.d2s")
	if err != nil {
		b.Fatal(err)
	}

	var output []byte

	b.ReportAllocs()
	b.SetBytes(int64(len(input)))

	for b.Loop() {
		save, err := Load(input)
		if err != nil {
			b.Fatal(err)
		}

		output, err = save.Encode()
		if err != nil {
			b.Fatal(err)
		}
	}

	assert.Equal(b, input, output)
}

func summaryFixture(tb testing.TB) []byte {
	tb.Helper()

	data, err := testdata.Testdata.ReadFile("newGameChar.d2s")
	if err != nil {
		tb.Fatal(err)
	}

	return data
}

func summaryFromSave(save *D2S) CharacterSummary {
	return CharacterSummary{
		Version:     save.Version,
		Name:        save.Name,
		Status:      *save.Status,
		Progression: *save.Progression,
		Class:       save.Class,
		Level:       save.Level,
		Time:        save.Time,
	}
}

func TestLoadSummary(t *testing.T) {
	data := summaryFixture(t)

	save, err := Load(data)
	if err != nil {
		t.Fatal(err)
	}

	check := func(input []byte) {
		t.Helper()

		got, err := LoadSummary(input)
		assert.NoError(t, err)
		assert.Equal(t, summaryFromSave(save), got, "summary from %d bytes", len(input))
	}

	check(data)
	check(data[:SummarySize:SummarySize])

	// Character listings do not require a valid file size or checksum.
	clear(data[fileSizePosition : checksumPosition+int32Size])
	check(data)

	save.SetName("Aster").SetLevel(78).SetClass(save.Class + 1).SetIsHardcore(true)
	save.Progression.Act = 3
	save.Time = time.Unix(1_700_000_000, 0)

	for difficulty := range *save.Difficulty {
		save.Progression.DifficultyLevel = difficulty

		edited, err := save.Encode()
		if err != nil {
			t.Fatal(err)
		}

		check(edited)
	}
}

func TestLoadSummaryInvalidHeader(t *testing.T) {
	data := summaryFixture(t)

	for n := range SummarySize {
		if _, err := LoadSummary(data[:n]); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("%d bytes: got %v, want unexpected EOF", n, err)
		}
	}

	data[0] ^= 1

	// Both loaders should wrap the same signature error.
	_, want := Load(data)
	if want == nil {
		t.Fatal("Load accepted a bad signature")
	}

	for errors.Unwrap(want) != nil {
		want = errors.Unwrap(want)
	}

	if _, err := LoadSummary(data); !errors.Is(err, want) {
		t.Fatalf("bad signature: got %v, want %v", err, want)
	}
}

// Each iteration produces one character list entry from the same full save
// in memory. File I/O and the final comparison are outside the timed loops.
func BenchmarkCharacterList(b *testing.B) {
	input := summaryFixture(b)

	save, err := Load(input)
	if err != nil {
		b.Fatal(err)
	}

	want := summaryFromSave(save)

	loadFull := func(data []byte) (CharacterSummary, error) {
		full, err := Load(data)
		if err != nil {
			return CharacterSummary{}, err
		}

		return summaryFromSave(full), nil
	}

	for _, tc := range []struct {
		name string
		load func([]byte) (CharacterSummary, error)
	}{
		{"Load", loadFull},
		{"LoadSummary", LoadSummary},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()

			var (
				got CharacterSummary
				err error
			)

			for b.Loop() {
				got, err = tc.load(input)
				if err != nil {
					b.Fatal(err)
				}
			}

			assert.Equal(b, want, got)
		})
	}
}

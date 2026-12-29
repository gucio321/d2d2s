package d2squests

import "testing"

func TestQuestsReload(t *testing.T) {
	quests := New()

	for _, acts := range *quests {
		first := acts[0].Quests
		old := first[0]
		old.Data = [2]byte{0xad, 0xf2}
		acts[act4-1].Introduced = true
		acts[act4-1].unknown1[0] = 0x68
		acts[act5-1].unknown1[0] = 0x54
		acts[act5-1].unknown2[0] = 0xab
		acts[act5-1].ActEnd = true

		data := quests.Encode()
		if err := quests.Unmarshal(&data); err != nil {
			t.Fatal(err)
		}

		if quests.Encode() != data {
			t.Fatal("quest data changed on round trip")
		}

		want := Quest{
			Data: old.Data, Completed: true, Started: true, Closed: true, JustCompleted: true,
			Body: [9]bool{true, false, true, false, true, false, true, false, false},
		}

		if *first[0] != want || first[0] != acts[0].Quests[0] {
			t.Fatalf("unexpected quest after reload: %+v", first[0])
		}

		first[0].Data[0] = 0
		if old.Data != want.Data || first[1].Data != [2]byte{} {
			t.Fatal("editing a quest changed a previous or adjacent quest")
		}
	}
}

func BenchmarkQuestsLoad(b *testing.B) {
	data := New().Encode()

	b.ReportAllocs()

	for b.Loop() {
		if err := New().Unmarshal(&data); err != nil {
			b.Fatal(err)
		}
	}
}

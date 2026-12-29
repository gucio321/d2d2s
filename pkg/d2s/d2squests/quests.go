package d2squests

import (
	"encoding/binary"
	"fmt"

	"github.com/gucio321/d2d2s/internal/datareader"
	"github.com/gucio321/d2d2s/internal/datautils"
	"github.com/gucio321/d2d2s/pkg/common"
	"github.com/gucio321/d2d2s/pkg/d2s/d2senums"
)

const (
	// NumQuestsBytes is a total number of quests data bytes
	NumQuestsBytes = 298

	expectedQuestHeaderID        = "Woo!"
	questHeaderIDLen             = 4
	questHeaderUnknownBytesCount = 6
	defaultQuestsCount           = 6
	act4QuestsCount              = 3
	act4                         = 4
	act5                         = 5
	act4UnknownBytesCount        = 3
	act5Unknown1BytesCount       = 2
	act5Unknown2BytesCount       = 7
)

// Quests represents quests status structure
type Quests map[d2senums.DifficultyType]*[d2senums.NumActs]*QuestsSet

// New creates a new quests structure
func New() *Quests {
	result := make(Quests)

	for i := d2senums.DifficultyNormal; i <= d2senums.DifficultyHell; i++ {
		var (
			acts [d2senums.NumActs]*QuestsSet
			sets [d2senums.NumActs]QuestsSet
		)

		for j := range sets {
			set := &sets[j]
			set.Act = j + 1
			acts[j] = set

			count := defaultQuestsCount

			switch set.Act {
			case act4:
				count = act4QuestsCount
				set.unknown1 = make([]byte, act4UnknownBytesCount)
			case act5:
				set.unknown1 = make([]byte, act5Unknown1BytesCount)
				set.unknown2 = make([]byte, act5Unknown2BytesCount)
			}

			set.Quests = make([]*Quest, count)
			set.resetQuests()
		}

		result[i] = &acts
	}

	return &result
}

func unknownQuestsHeaderBytes() [questHeaderUnknownBytesCount]byte {
	return [questHeaderUnknownBytesCount]byte{6, 0, 0, 0, 42, 1}
}

// Unmarshal unmarshals quests status data
func (q *Quests) Unmarshal(data *[NumQuestsBytes]byte) error {
	if string(data[:questHeaderIDLen]) != expectedQuestHeaderID {
		return fmt.Errorf("quest header: %w", common.ErrUnexpectedHeader)
	}

	sr := datareader.NewReader(data[questHeaderIDLen+questHeaderUnknownBytesCount:])

	for i := d2senums.DifficultyNormal; i <= d2senums.DifficultyHell; i++ {
		for j, set := range (*q)[i] {
			err := set.Unmarshal(sr, j+1)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// Encode encodes quests back into byte array
func (q *Quests) Encode() (result [NumQuestsBytes]byte) {
	sw := datautils.CreateStreamWriter()

	sw.PushBytes([]byte(expectedQuestHeaderID)...)

	unknown := unknownQuestsHeaderBytes()
	sw.PushBytes(unknown[:]...)

	for i := d2senums.DifficultyNormal; i <= d2senums.DifficultyHell; i++ {
		for act := 1; act <= d2senums.NumActs; act++ {
			data := (*q)[i][act-1].Encode()
			sw.PushBytes(data...)
		}
	}

	data := sw.GetBytes()
	copy(result[:], data[:NumQuestsBytes])

	return result
}

// QuestsSet represents a set of 6 (in case of act 4 - 3) quests
type QuestsSet struct {
	Introduced bool
	Quests     []*Quest
	ActEnd     bool // uncertain
	Act        int
	unknown1   []byte
	unknown2   []byte
}

// Allocate all quests in an act together. Keep the pointer slice in place
// and leave any Quest previously returned to the caller untouched.
func (q *QuestsSet) resetQuests() {
	quests := make([]Quest, len(q.Quests))
	for i := range quests {
		q.Quests[i] = &quests[i]
	}
}

// Unmarshal unmarshals quests set
func (q *QuestsSet) Unmarshal(sr *datareader.Reader, act int) (err error) {
	q.Act = act
	q.Introduced = sr.GetUint16() == 1

	if act == act5 {
		q.unknown1 = sr.GetBytes(act5Unknown1BytesCount)
	}

	q.resetQuests()

	for _, quest := range q.Quests {
		quest.Data = [2]byte{sr.GetByte(), sr.GetByte()}
		quest.Load()
	}

	q.ActEnd = sr.GetUint16() == 1

	switch act {
	case act4:
		q.unknown1 = sr.GetBytes(act4UnknownBytesCount)
	case act5:
		q.unknown2 = sr.GetBytes(act5Unknown2BytesCount)
	}

	return nil
}

// Encode encodes quests set into a byte slice
func (q *QuestsSet) Encode() []byte {
	sw := datautils.CreateStreamWriter()

	switch q.Act {
	case act4:
		if q.Introduced {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}

		for qst := range q.Quests {
			// TODO: Quest.Encode()
			sw.PushBytes(q.Quests[qst].Data[:]...)
		}

		if q.ActEnd {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}

		sw.PushBytes(q.unknown1...)
	case act5:
		if q.Introduced {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}

		sw.PushBytes(q.unknown1...)

		for qst := range q.Quests {
			// TODO: Quest.Encode()
			sw.PushBytes(q.Quests[qst].Data[:]...)
		}

		if q.ActEnd {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}

		sw.PushBytes(q.unknown2...)
	default:
		if q.Introduced {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}

		for qst := range q.Quests {
			// TODO: Quest.Encode()
			sw.PushBytes(q.Quests[qst].Data[:]...)
		}

		if q.ActEnd {
			sw.PushUint16(1)
		} else {
			sw.PushUint16(0)
		}
	}

	data := sw.GetBytes()

	return data
}

// Quest represents a single quest's state
type Quest struct {
	Data          [2]byte
	Completed     bool
	Done          bool // all requirements has been completed (need to get reward)
	Started       bool // when NPC gives you quest
	Body          [9]bool
	Closed        bool //  you have seen the swirling fire animation that closes a quest icon.
	JustCompleted bool // gets set, when completed in current game
}

// Load loads quest into Quest structure
func (q *Quest) Load() {
	flags := binary.LittleEndian.Uint16(q.Data[:])
	next := func() bool {
		bit := flags & 1
		flags >>= 1

		return bit != 0
	}

	q.Completed = next()
	q.Done = next()
	q.Started = next()

	for i := range q.Body {
		q.Body[i] = next()
	}

	q.Closed = next()
	q.JustCompleted = next()
}

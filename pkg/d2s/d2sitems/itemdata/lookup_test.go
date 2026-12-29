package itemdata

import (
	"errors"
	"testing"
)

func TestItemCodeFromStringWithError(t *testing.T) {
	check := func(name string) {
		t.Helper()

		got, err := ItemCodeFromStringWithError(name)
		if err != nil || got != ItemCodeFromString(name) {
			t.Fatalf("lookup %q returned (%v, %v)", name, got, err)
		}
	}

	check("")

	for code := ItemCode(0); code < ItemCode(len(_ItemCode_index)-1); code++ {
		check(code.String())
	}

	unknown, err := ItemCodeFromStringWithError("???")
	if !errors.Is(err, ErrItemCodeNotFound) || unknown != ItemCodeNotFound {
		t.Fatalf("unknown item returned (%v, %v)", unknown, err)
	}
}

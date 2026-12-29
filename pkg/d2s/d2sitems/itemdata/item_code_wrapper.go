package itemdata

import (
	"errors"
	"fmt"
)

// ErrItemCodeNotFound is returned, when ItemFromString couldn't found appropriate code
var ErrItemCodeNotFound = errors.New("item code doesn't exist")

// Build the inverse of the generated String method once for all item loads.
//
//nolint:gochecknoglobals // Read-only item data.
var itemCodes = func() map[string]ItemCode {
	const count = len(_ItemCode_index) - 1
	codes := make(map[string]ItemCode, count+1)
	codes[""] = ItemCodeNotFound // ItemCodeFromString accepts empty input.

	for code := ItemCode(0); code < ItemCode(count); code++ {
		codes[code.String()] = code
	}

	return codes
}()

// ItemCodeFromStringWithError returns an error instead of panicking on unknown codes.
func ItemCodeFromStringWithError(c string) (ItemCode, error) {
	code, ok := itemCodes[c]
	if !ok {
		return ItemCodeNotFound, fmt.Errorf("getting wrapped item code for %s: %w", c, ErrItemCodeNotFound)
	}

	return code, nil
}

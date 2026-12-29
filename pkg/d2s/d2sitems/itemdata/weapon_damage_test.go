package itemdata

import (
	"math"
	"testing"
)

func TestWeaponDamageIsIndependent(t *testing.T) {
	damage := HandAxe.WeaponDamage()
	if damage == nil {
		t.Fatal("missing hand axe damage")
	}

	damage.Etheral()

	want := WeaponDamage{Min: 3, Max: 6}
	if got := HandAxe.WeaponDamage(); got == nil || *got != want {
		t.Fatalf("ethereal bonus changed the base damage: %v", got)
	}

	for _, code := range []ItemCode{IdentifyBook, math.MaxUint16} {
		if code.WeaponDamage() != nil {
			t.Fatalf("unexpected damage for item %d", code)
		}
	}
}

package main

import (
	"runtime"
	"testing"
	"time"
)

func TestPetEncounterAndWindowRemoval(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("PET_MONITORS", "0,0,1200,800")

	assets := loadPetAssets(1)
	makePet := func(x float64) *pet {
		p := newPet(1, assets)
		p.x = x
		p.hwnd = createPetWindow(p.W, p.H)
		if p.hwnd == 0 {
			p.free()
			t.Fatal("could not create pet window")
		}
		pets[p.hwnd] = p
		return p
	}
	defer func() {
		for hwnd := range pets {
			pDestroyWindow.Call(hwnd)
		}
	}()
	first, second := makePet(200), makePet(326)

	now := time.Now().Add(2 * time.Second)
	if first.nearbyPet(now) != second {
		t.Fatal("nearby pet was not found")
	}
	first.startEncounter(second, now)
	if first.bubble == nil || second.bubble != nil {
		t.Fatal("expected only the first pet to speak")
	}
	first.encounter.update(now.Add(1500 * time.Millisecond))
	if second.bubble == nil {
		t.Fatal("expected the second pet to reply")
	}
	first.encounter.update(now.Add(3 * time.Second))
	if first.encounter != nil || second.encounter != nil {
		t.Fatal("conversation did not end for both pets")
	}

	now = now.Add(12 * time.Second)
	first.startEncounter(second, now)
	first.encounter.update(now.Add(100 * time.Millisecond))
	if first.x >= 200 || second.x >= 326 {
		t.Fatal("first tug did not move both pets")
	}
	a, b := first.x, second.x
	first.encounter.update(now.Add(800 * time.Millisecond))
	if first.x <= a || second.x <= b {
		t.Fatal("return tug did not move both pets back")
	}

	pDestroyWindow.Call(second.hwnd)
	if len(pets) != 1 || pets[first.hwnd] != first || first.encounter != nil {
		t.Fatal("removing one pet should end its encounter and preserve the other window")
	}
}

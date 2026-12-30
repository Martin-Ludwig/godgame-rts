package core

import "testing"

func TestStoneAtTheCampBecomesAGolem(t *testing.T) {
	w, _ := camp()
	for range 5 {
		w.born(childTime)
	}
	w.Village.Store = 12
	at := Place{5, 6}
	if s := w.Put(Stone, at); s != sayShape {
		t.Error(s)
	}
	far := Place{12, 6}
	w.Put(Stone, far) // a wall far away is left alone
	w.see(at)
	w.see(far)
	pass(w, 15)
	v := &w.Village
	if len(v.Golems) != 1 || v.Golems[0].Clay != OfStone || w.At(at).Thing != NoThing || w.At(far).Thing != StoneThing {
		t.Fatalf("%d golems, %+v, %+v", len(v.Golems), *w.At(at), *w.At(far))
	}
	for i, m := range []Matter{Ore, Stone} { // two for six people
		w.Village.Store = 12
		w.Put(m, Place{3, 4 + 4*i})
		pass(w, 15)
	}
	if len(v.Golems) != 2 || v.Golems[1].Clay != OfOre {
		t.Fatalf("%+v", v.Golems)
	}
	g := &v.Golems[0]
	g.Health = 20
	if w.Put(Ore, g.At); g.Health != 20 {
		t.Error("ore mends stone")
	}
	w.At(g.At).Thing = NoThing
	if s := w.Put(Stone, g.At); s != sayMend || g.Health != full {
		t.Errorf("%s, health %d", s, g.Health)
	}
}

func TestGolemNeedsFoodAndPeople(t *testing.T) {
	w, _ := camp()
	w.Village.Store = 12
	w.Put(Stone, Place{4, 6})
	pass(w, 20)
	if len(w.Village.Golems) != 0 {
		t.Error("one person alone keeps a golem awake")
	}
	for range 5 {
		w.born(childTime)
	}
	w.Village.Store = 0
	pass(w, 20)
	if len(w.Village.Golems) != 0 {
		t.Error("a golem out of nothing")
	}
}

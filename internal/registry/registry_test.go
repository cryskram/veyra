package registry

import "testing"

type fake struct {
	id string
}

func (f fake) ID() string { return f.id }

func TestRegisterGetListDeterministic(t *testing.T) {
	r := New[fake]()
	if err := r.Register(fake{"b"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(fake{"a"}); err != nil {
		t.Fatal(err)
	}

	if r.Len() != 2 {
		t.Fatalf("expected len 2, got %d", r.Len())
	}

	got, ok := r.Get("a")
	if !ok || got.id != "a" {
		t.Fatalf("unexpected Get result: %+v ok=%v", got, ok)
	}
	if _, ok := r.Get("zzz"); ok {
		t.Fatalf("did not expect a missing id")
	}

	list := r.List()
	if len(list) != 2 || list[0].id != "a" || list[1].id != "b" {
		t.Fatalf("expected sorted [a b], got %+v", list)
	}
}

func TestRegisterDuplicateErrors(t *testing.T) {
	r := New[fake]()
	if err := r.Register(fake{"dup"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(fake{"dup"}); err == nil {
		t.Fatalf("expected an error on duplicate registration")
	}
}

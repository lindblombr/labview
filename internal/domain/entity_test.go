package domain

import "testing"

func TestNormalizeMAC(t *testing.T) {
	got, err := NormalizeMAC("AA-BB-CC-DD-EE-FF")
	if err != nil {
		t.Fatalf("NormalizeMAC returned error: %v", err)
	}
	want := "aa:bb:cc:dd:ee:ff"
	if got != want {
		t.Fatalf("NormalizeMAC = %q, want %q", got, want)
	}
}

func TestEntityKeyUsesNormalizedMAC(t *testing.T) {
	entity := Entity{MAC: "AA-BB-CC-DD-EE-FF"}
	got, err := entity.Key()
	if err != nil {
		t.Fatalf("Key returned error: %v", err)
	}
	want := "aa:bb:cc:dd:ee:ff"
	if got != want {
		t.Fatalf("Key = %q, want %q", got, want)
	}
}

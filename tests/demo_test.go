package tests

import (
	"testing"

	"webtyp.com/access/seed"
)

// The demo the webtyp daemon draws builds with its seed data and declares everything the chassis needs.
func TestDemo_Valid(t *testing.T) {
	d, err := seed.Demo()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
}

//go:build wasm

package tests

import (
	"testing"

	"webtyp.com/access/seed"
	"webtyp.com/layout/app/demotest"
)

// Every case of the demo opens as its person and shows its screens in the browser.
func TestDemo_EveryCaseOpens(t *testing.T) {
	demotest.EveryCase(t, seed.Demo)
}

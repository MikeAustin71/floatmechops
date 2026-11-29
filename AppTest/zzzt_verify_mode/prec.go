package main

import (
	"fmt"
	"math/big"
)

func testPrec(prec uint) {
	g, ok := new(big.Float).SetPrec(prec).SetString("62.7957")
	got := g.Text('f', 8)
	fmt.Printf("prec=%-4d ok=%-5v Text('f',8)=%-14q match=%v\n", prec, ok, got, got == "62.79570000")
}

func runPrec() {
	fmt.Println("---- precision sensitivity (actual code uses 15 bits) ----")
	for _, p := range []uint{15, 20, 32, 50} {
		testPrec(p)
	}
}

package main

import (
	"fmt"
	"unsafe"
)

type Mixed struct {
	A byte
	B int32
	C byte
	D float64
	E int16
}

type PackedMixed struct {
	Data [16]byte
}

func main() {
	var mixed Mixed
	var packed PackedMixed

	fmt.Printf("Mixed: size=%d, align=%d\n", unsafe.Sizeof(mixed), unsafe.Alignof(mixed))
	fmt.Printf(
		"Mixed offsets: A=%d B=%d C=%d D=%d E=%d\n",
		unsafe.Offsetof(mixed.A),
		unsafe.Offsetof(mixed.B),
		unsafe.Offsetof(mixed.C),
		unsafe.Offsetof(mixed.D),
		unsafe.Offsetof(mixed.E),
	)

	fmt.Printf("PackedMixed: size=%d, align=%d\n", unsafe.Sizeof(packed), unsafe.Alignof(packed))

	baseAddress := uintptr(unsafe.Pointer(&packed.Data[0]))
	bAddress := baseAddress + 1
	fmt.Printf("Адрес начала PackedMixed: 0x%x\n", baseAddress)
	fmt.Printf("Адрес условного поля B: 0x%x\n", bAddress)
}

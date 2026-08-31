package main

import (
	"debug/elf"
	"debug/gosym"
	"fmt"
	"os"
	"strings"

	"golang.org/x/arch/x86/x86asm"
)

func main() {
	if len(os.Args) < 3 {
		panic("usage: go_elf_disasm <elf> <function-substring>...")
	}
	f, err := elf.Open(os.Args[1])
	if err != nil { panic(err) }
	defer f.Close()
	text := f.Section(".text")
	pcln := f.Section(".gopclntab")
	if text == nil || pcln == nil { panic("missing .text or .gopclntab") }
	textData, err := text.Data(); if err != nil { panic(err) }
	pclnData, err := pcln.Data(); if err != nil { panic(err) }
	lineTable := gosym.NewLineTable(pclnData, text.Addr)
	table, err := gosym.NewTable(nil, lineTable); if err != nil { panic(err) }
	for _, fn := range table.Funcs {
		matched := false
		for _, needle := range os.Args[2:] {
			if strings.Contains(fn.Name, needle) { matched = true; break }
		}
		if !matched { continue }
		fmt.Printf("\nFUNCTION %s start=%#x end=%#x size=%d\n", fn.Name, fn.Entry, fn.End, fn.End-fn.Entry)
		start, end := fn.Entry-text.Addr, fn.End-text.Addr
		if start >= uint64(len(textData)) || end > uint64(len(textData)) || start >= end { continue }
		code := textData[start:end]
		pc := fn.Entry
		for len(code) > 0 {
			inst, err := x86asm.Decode(code, 64)
			if err != nil || inst.Len == 0 { fmt.Printf("%#x  db %#02x\n", pc, code[0]); code=code[1:]; pc++; continue }
			fmt.Printf("%#x  %-8s %s\n", pc, inst.Op, x86asm.IntelSyntax(inst, pc, nil))
			code = code[inst.Len:]
			pc += uint64(inst.Len)
		}
	}
}

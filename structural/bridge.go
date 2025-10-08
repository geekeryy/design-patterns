package structural

import "fmt"

func Bridge() {
	epsonPrinter := &EpsonPrinter{}
	hpPrinter := &HPPrinter{}

	macComputer := &MacComputer1{IPrinter: epsonPrinter}
	windowsComputer := &WindowsComputer1{IPrinter: hpPrinter}

	macComputer.PrintFile("file.txt")
	windowsComputer.PrintFile("file.txt")

}

type WindowsComputer1 struct {
	IPrinter
}

func (w *WindowsComputer1) PrintFile(s string) {
	fmt.Println("Printing file by Windows computer")
	w.IPrinter.PrintFile(s)
}

type MacComputer1 struct {
	IPrinter
}

func (m *MacComputer1) PrintFile(s string) {
	fmt.Println("Printing file by Mac computer")
	m.IPrinter.PrintFile(s)
}

type IPrinter interface {
	PrintFile(string)
}

type EpsonPrinter struct{}

func (e *EpsonPrinter) PrintFile(s string) {
	fmt.Println("Printing by EPSON Printer", s)
}

type HPPrinter struct{}

func (h *HPPrinter) PrintFile(s string) {
	fmt.Println("Printing by HP Printer", s)
}

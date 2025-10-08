package structural

import "fmt"

func Adapter() {
	client := Client{}

	macComputer := &MacComputer{}
	client.InsertLigntningPortIntoComputer(macComputer)

	windowsAdapter := &WindowsAdapter{&WindowsComputer{}}
	client.InsertLigntningPortIntoComputer(windowsAdapter)
}

type Computer interface {
	InsertIntoLightningPort()
}

type Client struct{}

func (*Client) InsertLigntningPortIntoComputer(com Computer) {
	com.InsertIntoLightningPort()
}

type WindowsAdapter struct {
	*WindowsComputer
}

func (w *WindowsAdapter) InsertIntoLightningPort() {
	fmt.Println("Adapter converts Lightning signal to USB signal")
	w.InsertIntoUsbPort()
}

type WindowsComputer struct {
}

func (*WindowsComputer) InsertIntoUsbPort() {
	fmt.Println("Inserting into Usb port")
}

type MacComputer struct {
}

func (*MacComputer) InsertIntoLightningPort() {
	fmt.Println("Inserting into Lightning port")
}

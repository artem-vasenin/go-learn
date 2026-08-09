package gadget

import "fmt"

type Player interface {
	Play(song string)
	Stop()
}

type TypePlayer struct {
	Batteries string
}

func (this *TypePlayer) Play(song string) {
	fmt.Println("Play!", song)
}

func (this *TypePlayer) Stop() {
	fmt.Println("Stop!")
}

type TypeRecorder struct {
	Mic int
}

func (this *TypeRecorder) Play(song string) {
	fmt.Println("Play!", song)
}

func (this *TypeRecorder) Stop() {
	fmt.Println("Stop!")
}

func (this *TypeRecorder) Rec() {
	fmt.Println("Record!")
}

func PlayList(device Player, sounds []string) {
	for _, s := range sounds {
		device.Play(s)
	}
	device.Stop()
}

func OnRec(device Player) {
	recorder, ok := device.(*TypeRecorder)
	if !ok {
		fmt.Println("Device has not Rec method")
		return
	}
	recorder.Rec()
}

// var device, devRec gadget.Player
// 	device = &gadget.TypePlayer{}
// 	gadget.PlayList(device, []string{"Show Must Go On", "Angelica", "Sad"})
// 	gadget.OnRec(device)
// 	devRec = &gadget.TypeRecorder{}
// 	gadget.PlayList(devRec, []string{"Happy Nation", "Buttle with Abys", "Sad"})
// 	gadget.OnRec(devRec)

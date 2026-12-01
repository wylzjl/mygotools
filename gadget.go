package mygotools

import "fmt"

type TapeRecorder struct {
	Name string
}

type TapePlayer struct {
	Name string
}

func (t TapeRecorder) Play(r string) {
	fmt.Println(t.Name, "play ", r)
}

func (t TapeRecorder) Stop() {
	fmt.Println(t.Name, "stoped! ")
}

func (t TapeRecorder) Record(r string) {
	fmt.Println(t.Name, "recording! ")
}

func (t TapePlayer) Play(r string) {
	fmt.Println(t.Name, "play ", r)
}

func (t TapePlayer) Stop() {
	fmt.Println(t.Name, "stoped! ")
}

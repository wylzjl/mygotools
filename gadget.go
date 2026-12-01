package mygotools

import "fmt"

type TapeRecorder struct {
	Name string
}

type TapePlayer struct {
	Name string
}

func (t TapeRecorder) Play(r string) {
	fmt.Println(t.name, "play ", r)
}

func (t TapeRecorder) Stop() {
	fmt.Println(t.name, "stoped! ")
}

func (t TapeRecorder) Record(r string) {
	fmt.Println(t.name, "recording! ")
}

func (t TapePlayer) Play(r string) {
	fmt.Println(t.name, "play ", r)
}

func (t TapePlayer) Stop() {
	fmt.Println(t.name, "stoped! ")
}

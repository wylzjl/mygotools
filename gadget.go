package mygotools

import "fmt"

type TapeRecorder struct {
	name string
}

type TapePlayer struct {
	name string
}

func (t TapeRecorder) Play(r string) {
	fmt.Println(t.name, "play ", r)
}

func (t TapeRecorder) Stop(r string) {
	fmt.Println(t.name, "stoped! ")
}

func (t TapeRecorder) Record(r string) {
	fmt.Println(t.name, "stoped! ")
}

func (t TapePlayer) Play(r string) {
	fmt.Println(t.name, "play ", r)
}

func (t TapePlayer) Stop(r string) {
	fmt.Println(t.name, "stoped! ")
}

package main

import "testing"

func TestMixer(t *testing.T) {
	tracks := []Track{{Name: "Mic", Kind: "wasapi_input_capture"}, {Name: "Discord"}, {Name: "VALORANT"}, {Name: "Desktop"}}
	if mixer(Config{}, tracks) != [3]string{"VALORANT", "Discord", "Mic"} {
		t.Fatal("automatic assignment")
	}
	if mixer(Config{Game: "Discord", Mic: "Missing"}, tracks) != [3]string{"Discord", "", "Missing"} {
		t.Fatal("manual priority")
	}
	if (Config{Mic: "A", Game: "A"}).distinct() {
		t.Fatal("duplicate")
	}
	if mixer(Config{}, append(tracks, Track{Name: "Discord 2"}))[1] != "" {
		t.Fatal("ambiguous")
	}
}

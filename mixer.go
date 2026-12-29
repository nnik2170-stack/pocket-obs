package main

import "strings"

func (c Config) distinct() bool {
	return (c.Game == "" || c.Game != c.Discord && c.Game != c.Mic) && (c.Discord == "" || c.Discord != c.Mic)
}

// Reserve manual selections even when a source is temporarily unavailable.
func mixer(c Config, tracks []Track) [3]string {
	names := [3]string{c.Game, c.Discord, c.Mic}
	used := map[string]bool{}
	for _, n := range names {
		used[n] = true
	}
	for _, i := range []int{2, 1, 0} {
		if names[i] != "" {
			continue
		}
		best := ""
		score := 0
		for _, t := range tracks {
			if used[t.Name] {
				continue
			}
			n := strings.ToLower(strings.TrimSpace(t.Name))
			points := 0
			switch i {
			case 2:
				if strings.Contains(t.Kind, "input_capture") {
					points = 2
				} else if strings.HasPrefix(n, "mic") || strings.Contains(n, "микр") {
					points = 1
				}
			case 1:
				if strings.Contains(n, "discord") || strings.Contains(n, "дискорд") {
					points = 1
				}
			case 0:
				if n == "игра" || n == "game" || n == "звук игры" || n == "game audio" {
					points = 2
				} else if strings.Contains(n, "valorant") || t.Kind == "game_capture" {
					points = 1
				}
			}
			if points > score {
				best = t.Name
				score = points
			} else if points == score {
				best = ""
			}
		}
		names[i] = best
		used[best] = true
	}
	return names
}

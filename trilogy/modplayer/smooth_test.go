package modplayer

import (
	"encoding/binary"
	"math"
	"testing"
)

// TestNoClicks cuts a loud low wave in every way that a module and the games
// have. The wave alone moves by less than 200 from frame to frame.
func TestNoClicks(t *testing.T) {
	wave := make([]int8, 6400)
	for i := range wave {
		wave[i] = int8(math.Round(127 * math.Sin(2*math.Pi*float64(i)/200)))
	}
	m := &Module{Orders: []int{0}, Patterns: make([][64][4]Note, 1), Length: 1}
	m.Samples[0] = Sample{PCM: wave, Volume: 64, LoopLength: len(wave)}
	m.Samples[1] = Sample{PCM: wave[:2050], Volume: 64} // ends in the middle of a wave
	row := func(n int, c Note) { m.Patterns[0][n][3] = c }
	row(0, Note{Sample: 1, Period: 428})
	row(2, Note{Sample: 1, Period: 428})
	row(4, Note{Sample: 2, Period: 285})
	row(8, Note{Sample: 1, Period: 428})
	row(10, Note{Effect: 12})
	row(12, Note{Effect: 12, Param: 64})
	row(14, Note{Effect: 14, Param: 0x93})
	row(18, Note{Sample: 1, Period: 428, Effect: 9, Param: 1})
	for name, do := range map[string]func(*Player){
		"notes":  func(*Player) {},
		"effect": func(p *Player) { p.SoundEffect(Effect{Sample: 2, Note: 12}) },
		"mute":   func(p *Player) { p.MusicOff = !p.MusicOff },
		"order":  func(p *Player) { p.Force(0) },
	} {
		p := New(m)
		var last [2]int
		step, peak := 0, 0
		for i := range 200 {
			if i%23 == 22 {
				do(p)
			}
			for pcm, ch := p.Render(701), 0; len(pcm) > 0; pcm, ch = pcm[2:], 1-ch {
				s := int(int16(binary.LittleEndian.Uint16(pcm)))
				step, peak, last[ch] = max(step, s-last[ch], last[ch]-s), max(peak, s, -s), s
			}
		}
		if step > 300 || peak < 7000 {
			t.Errorf("%s: a step of %d, the loudest value is %d", name, step, peak)
		}
	}
}

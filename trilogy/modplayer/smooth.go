package modplayer

// fade is how many frames a jump of the sound is spread over, 5 ms.
const fade = Rate / 200

// fading goes from 1<<16 to 0, flat at both ends.
var fading = func() (f [fade]int) {
	for i := range f {
		x := float64(fade-i) / fade
		f[i] = int(x * x * (3 - 2*x) * (1 << 16))
	}
	return f
}()

// Smooth takes the clicks out of a sound that is cut off, starts in the middle
// of a wave or changes its volume at once: it goes on from the last value and
// fades the difference out. The new sound itself starts without a delay.
type Smooth struct {
	last, rest int
	at         int // in fading, plus 1; 0 when there is nothing to fade
}

// Quiet tells whether the sound is silent and has nothing left to fade.
func (s *Smooth) Quiet() bool { return s.last == 0 && s.at == 0 }

// Next is the sound's next value; jump tells that v does not follow the last.
func (s *Smooth) Next(v int, jump bool) int {
	if jump {
		s.rest, s.at = s.last-v, 1
	}
	if s.at > 0 {
		v += s.rest * fading[s.at-1] >> 16
		if s.at++; s.at > fade {
			s.at = 0
		}
	}
	s.last = v
	return v
}

// heard is what a voice played last. The voice jumps where it does not go on
// from there.
type heard struct {
	sample, volume   int
	phase            uint64
	centered, sounds bool
}

type output struct {
	heard  [4]heard
	smooth [4][2]Smooth
}

// tone is voice i's next frame, left and right.
func (p *Player) tone(i int) (left, right int) {
	v, was := &p.Voices[i], p.out.heard[i]
	now := heard{sample: v.sample, volume: v.volume, phase: v.phase, centered: v.centered}
	if p.MusicOff && !v.runtime {
		now.volume = 0
	}
	s, sounds := p.wave(v, now.volume)
	now.sounds = sounds
	jump, start := now != was, now.phase == 0
	now.phase = v.phase
	p.out.heard[i] = now
	if v.centered || i == 0 || i == 3 {
		left = s
	}
	if v.centered || i == 1 || i == 2 {
		right = s
	}
	smooth := &p.out.smooth[i]
	if start && smooth[0].Quiet() && smooth[1].Quiet() {
		jump = false // a sample's own attack, after silence
	}
	return smooth[0].Next(left, jump), smooth[1].Next(right, jump)
}

// wave is a voice's next value at volume, and whether it has one.
func (p *Player) wave(v *voice, volume int) (int, bool) {
	if v.sample <= 0 || v.step == 0 {
		return 0, false
	}
	s := &p.Module.Samples[v.sample-1]
	index := int(v.phase >> 32)
	end := len(s.PCM)
	if s.LoopLength > 2 {
		end = s.LoopStart + s.LoopLength
	}
	if index >= end {
		if s.LoopLength <= 2 {
			v.step = 0
			return 0, false
		}
		index = s.LoopStart + (index-s.LoopStart)%s.LoopLength
		v.phase = uint64(index)<<32 | v.phase&0xffffffff
	}
	value, sounds := 0, index < len(s.PCM)
	if sounds {
		// Linear interpolation, as in the DOS drivers' top quality setting:
		// SBLASTER/SBPRO/SB20/SM2.SDR mix with two-point interpolation there,
		// and the GUS interpolates in hardware. SB16/PAS16.SDR stay nearest.
		base := int(s.PCM[index])
		adjacent := base // the last one holds, and then fades
		next := index + 1
		if next >= end && s.LoopLength > 2 {
			next = s.LoopStart
		}
		if next < len(s.PCM) {
			adjacent = int(s.PCM[next])
		}
		value = base*volume + int((int64(adjacent-base)*int64(v.phase&0xffffffff)*int64(volume))>>32)
	}
	v.phase += v.step
	return value, sounds
}

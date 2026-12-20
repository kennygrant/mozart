package main

// From a MIDI file to an MP3:
// FluidSynth plays the MIDI on the GeneralUser GS piano (dry) -> a light tone correction ->
// a concert-hall reverb -> level -> ffmpeg writes the MP3.
// It follows render_audio in scripts/k265/humanize.py. The hall is made from random noise,
// so it is not sample for sample the Python one, but it has the same size and decay.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
)

const sampleRate = 44100

// Hall is a reverb preset: how long low, middle and high sound takes to die away (seconds),
// the gap before the reverb starts, the length of the echo pattern, the window of the first
// reflections, how much reverb is mixed in, and the extra seconds kept for the tail.
type Hall struct {
	RT60     [3]float64
	PreDelay float64
	Length   float64
	Early    [2]float64
	Wet      float64
	Tail     float64
}

var halls = map[string]Hall{
	"hall":        {[3]float64{2.2, 1.8, 1.0}, 0.022, 2.8, [2]float64{0.012, 0.085}, 0.28, 2.5},
	"concert":     {[3]float64{3.0, 2.5, 1.4}, 0.032, 4.0, [2]float64{0.020, 0.120}, 0.40, 3.5},
	"concert_big": {[3]float64{3.6, 3.0, 1.7}, 0.040, 5.0, [2]float64{0.025, 0.150}, 0.50, 4.5},
	"concert_wet": {[3]float64{4.0, 3.4, 1.9}, 0.045, 5.6, [2]float64{0.025, 0.150}, 0.64, 5.0},
}

const defaultHall = "concert_big"

// ---- a small fast Fourier transform (length a power of two) ----

func fft(a []complex128, inverse bool) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		angle := 2 * math.Pi / float64(size)
		if !inverse {
			angle = -angle
		}
		step := cmplx.Rect(1, angle)
		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := 0; k < size/2; k++ {
				u, v := a[start+k], a[start+k+size/2]*w
				a[start+k], a[start+k+size/2] = u+v, u-v
				w *= step
			}
		}
	}
	if inverse {
		for i := range a {
			a[i] /= complex(float64(n), 0)
		}
	}
}

func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p <<= 1
	}
	return p
}

// hallResponse makes the hall: what a single click would sound like in it, left and right.
// First reflections, then a diffuse tail that dies away faster in the highs.
func hallResponse(h Hall) [2][]float64 {
	rng := rand.New(rand.NewSource(3))
	n := int(h.Length * sampleRate)
	size := nextPowerOfTwo(n)
	bands := [3][2]float64{{0, 500}, {500, 4000}, {4000, sampleRate / 2}}
	var out [2][]float64
	peak := 0.0
	for ch := 0; ch < 2; ch++ {
		noise := make([]complex128, size)
		for i := range noise {
			noise[i] = complex(rng.NormFloat64(), 0)
		}
		fft(noise, false)
		tail := make([]float64, n)
		for b, band := range bands {
			part := make([]complex128, size)
			for k := range part {
				f := float64(k) * sampleRate / float64(size)
				if k > size/2 {
					f = float64(size-k) * sampleRate / float64(size)
				}
				if f >= band[0] && (f < band[1] || b == 2) {
					part[k] = noise[k]
				}
			}
			fft(part, true)
			for i := 0; i < n; i++ {
				tail[i] += real(part[i]) * math.Exp(-6.91*float64(i)/sampleRate/h.RT60[b])
			}
		}
		ir := make([]float64, n)
		for i := range ir {
			t := float64(i) / sampleRate
			rise := math.Max(0, math.Min(1, (t-h.PreDelay)/0.06))
			ir[i] = tail[i] * rise * rise * 0.6
		}
		for k := 0; k < 10; k++ { // the first reflections
			d := h.PreDelay*0.5 + h.Early[0] + (h.Early[1]-h.Early[0])*rng.Float64()
			sign := 1.0
			if rng.Intn(2) == 0 {
				sign = -1
			}
			ir[int(d*sampleRate)] += (0.25 + 0.35*rng.Float64()) * (1 - float64(k)/14) * sign
		}
		ir[0] = 0
		for _, v := range ir {
			peak = math.Max(peak, math.Abs(v))
		}
		out[ch] = ir
	}
	for ch := range out {
		for i := range out[ch] {
			out[ch][i] /= peak
		}
	}
	return out
}

// convolve passes a signal through a response (what the hall does to the piano).
// The result has the length of the signal.
func convolve(signal, response []float64) []float64 {
	block := nextPowerOfTwo(len(response))
	size := 2 * block
	h := make([]complex128, size)
	for i, v := range response {
		h[i] = complex(v, 0)
	}
	fft(h, false)
	out := make([]float64, len(signal)+size)
	buf := make([]complex128, size)
	for start := 0; start < len(signal); start += block {
		for i := range buf {
			buf[i] = 0
		}
		for i := 0; i < block && start+i < len(signal); i++ {
			buf[i] = complex(signal[start+i], 0)
		}
		fft(buf, false)
		for i := range buf {
			buf[i] *= h[i]
		}
		fft(buf, true)
		for i := range buf {
			out[start+i] += real(buf[i])
		}
	}
	return out[:len(signal)]
}

// ---- tone filters ----

type biquad struct{ b0, b1, b2, a1, a2 float64 }

func (f biquad) run(x []float64) {
	var x1, x2, y1, y2 float64
	for i, v := range x {
		y := f.b0*v + f.b1*x1 + f.b2*x2 - f.a1*y1 - f.a2*y2
		x2, x1, y2, y1 = x1, v, y1, y
		x[i] = y
	}
}

func highPass(freq float64) biquad { // gentle (first order): removes rumble
	k := math.Tan(math.Pi * freq / sampleRate)
	return biquad{b0: 1 / (1 + k), b1: -1 / (1 + k), a1: (k - 1) / (k + 1)}
}

func shelf(freq, gainDB, q float64, high bool) biquad { // raise or lower everything below (or above) freq
	a := math.Pow(10, gainDB/40)
	w := 2 * math.Pi * freq / sampleRate
	cos, alpha := math.Cos(w), math.Sin(w)/(2*q)
	beta := 2 * math.Sqrt(a) * alpha
	s := 1.0
	if high {
		s = -1
	}
	a0 := (a + 1) + s*(a-1)*cos + beta
	return biquad{
		b0: a * ((a + 1) - s*(a-1)*cos + beta) / a0,
		b1: s * 2 * a * ((a - 1) - s*(a+1)*cos) / a0,
		b2: a * ((a + 1) - s*(a-1)*cos - beta) / a0,
		a1: -s * 2 * ((a - 1) + s*(a+1)*cos) / a0,
		a2: ((a + 1) + s*(a-1)*cos - beta) / a0,
	}
}

// ---- WAV files ----

func readWAV(path string) ([2][]float64, error) {
	var out [2][]float64
	data, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return out, errors.New("not a WAV file")
	}
	channels, bits := 0, 0
	for at := 12; at+8 <= len(data); {
		id := string(data[at : at+4])
		size := int(binary.LittleEndian.Uint32(data[at+4:]))
		body := data[at+8:]
		if size > len(body) || id == "data" && size == 0 {
			size = len(body)
		}
		switch id {
		case "fmt ":
			channels = int(binary.LittleEndian.Uint16(body[2:]))
			bits = int(binary.LittleEndian.Uint16(body[14:]))
		case "data":
			if channels != 2 || bits != 16 {
				return out, fmt.Errorf("expected 16-bit stereo, got %d-bit, %d channels", bits, channels)
			}
			frames := size / 4
			out[0], out[1] = make([]float64, frames), make([]float64, frames)
			for i := 0; i < frames; i++ {
				out[0][i] = float64(int16(binary.LittleEndian.Uint16(body[4*i:]))) / 32768
				out[1][i] = float64(int16(binary.LittleEndian.Uint16(body[4*i+2:]))) / 32768
			}
			return out, nil
		}
		at += 8 + size + size%2
	}
	return out, errors.New("no sound in the WAV file")
}

func writeWAV(path string, audio [2][]float64) error { // 32-bit float, stereo
	frames := len(audio[0])
	buf := make([]byte, 44+8*frames)
	copy(buf, "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+8*frames))
	copy(buf[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 3) // float
	binary.LittleEndian.PutUint16(buf[22:], 2)
	binary.LittleEndian.PutUint32(buf[24:], sampleRate)
	binary.LittleEndian.PutUint32(buf[28:], sampleRate*8)
	binary.LittleEndian.PutUint16(buf[32:], 8)
	binary.LittleEndian.PutUint16(buf[34:], 32)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(8*frames))
	for i := 0; i < frames; i++ {
		binary.LittleEndian.PutUint32(buf[44+8*i:], math.Float32bits(float32(audio[0][i])))
		binary.LittleEndian.PutUint32(buf[48+8*i:], math.Float32bits(float32(audio[1][i])))
	}
	return os.WriteFile(path, buf, 0o644)
}

// run runs another program and, if it fails, reports what it said.
func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s failed: %v\n%s", name, err, out)
	}
	return nil
}

// renderAudio turns a MIDI file into an MP3 with the given piano (a SoundFont file),
// hall and peak level (dB below full scale; -1 is the usual).
func renderAudio(midi, mp3, soundFont, hallName string, peakDB float64) error {
	h, ok := halls[hallName]
	if !ok {
		return fmt.Errorf("unknown reverb %q (there are: hall, concert, concert_big, concert_wet)", hallName)
	}
	tmp, err := os.MkdirTemp("", "mozart")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	dry := filepath.Join(tmp, "dry.wav")
	if err := run("fluidsynth", "-ni", "-R", "0", "-C", "0", "-g", "0.8", "-r", fmt.Sprint(sampleRate), "-F", dry, soundFont, midi); err != nil {
		return err
	}
	audio, err := readWAV(dry)
	if err != nil {
		return fmt.Errorf("reading FluidSynth's output: %w", err)
	}
	response := hallResponse(h)
	energy := 0.0 // the hall is scaled by its louder side, so its level does not depend on its length
	for ch := range response {
		sum := 0.0
		for _, v := range response[ch] {
			sum += v * v
		}
		energy = math.Max(energy, sum)
	}
	hallGain := 0.125 / math.Sqrt(energy)

	peak := 0.0
	for ch := range audio {
		x := audio[ch]
		highPass(30).run(x)
		shelf(220, 1.5, 0.7, false).run(x)                        // a little body
		shelf(9000, -1.0, 0.7, true).run(x)                       // tame the top slightly
		x = append(x, make([]float64, int(h.Tail*sampleRate))...) // room for the tail
		wet := convolve(x, response[ch])
		for i := range x {
			x[i] = (1-h.Wet)*x[i] + h.Wet*hallGain*wet[i]
			peak = math.Max(peak, math.Abs(x[i]))
		}
		audio[ch] = x
	}
	gain := math.Pow(10, peakDB/20) / (peak + 1e-9)
	first, last := -1, 0
	for i := range audio[0] { // trim the silence at both ends
		audio[0][i] *= gain
		audio[1][i] *= gain
		if math.Max(math.Abs(audio[0][i]), math.Abs(audio[1][i])) > 1e-3*math.Pow(10, (peakDB+1)/20) {
			if first < 0 {
				first = i
			}
			last = i + 1
		}
	}
	if first < 0 {
		return errors.New("the performance came out silent")
	}
	from := max(0, first-200)
	to := min(len(audio[0]), last+int(0.3*sampleRate))
	audio[0], audio[1] = audio[0][from:to], audio[1][from:to]

	mix := filepath.Join(tmp, "mix.wav")
	if err := writeWAV(mix, audio); err != nil {
		return err
	}
	return run("ffmpeg", "-loglevel", "error", "-y", "-i", mix, "-b:a", "192k", mp3)
}

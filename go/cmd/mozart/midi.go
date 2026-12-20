package main

// Writing a performance as a standard MIDI file: one track, 1920 ticks to the second.

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
)

const ticksPerQuarter = 960 // at the tempo written below (120), a quarter is half a second

func varLen(n uint32) []byte {
	out := []byte{byte(n & 0x7f)}
	for n >>= 7; n > 0; n >>= 7 {
		out = append([]byte{byte(n&0x7f) | 0x80}, out...)
	}
	return out
}

func writeMIDI(path string, events []Event) error {
	var track bytes.Buffer
	track.Write([]byte{0x00, 0xff, 0x51, 0x03, 0x07, 0xa1, 0x20}) // tempo: 500000 microseconds a quarter
	track.Write([]byte{0x00, 0xc0, 0x00})                         // instrument 0, the grand piano
	track.Write([]byte{0x00, 0xb0, 91, 40})                       // reverb send (the reverb itself is added afterwards)
	last := int64(0)
	for _, e := range events {
		tick := int64(math.RoundToEven(e.Time * 2 * ticksPerQuarter))
		if tick < last {
			tick = last
		}
		track.Write(varLen(uint32(tick - last)))
		last = tick
		switch {
		case e.Pedal:
			track.Write([]byte{0xb0, 64, byte(e.Velocity)})
		case e.Kind == 1:
			track.Write([]byte{0x90, byte(e.Pitch), byte(e.Velocity)})
		default:
			track.Write([]byte{0x80, byte(e.Pitch), 0})
		}
	}
	track.Write([]byte{0x00, 0xff, 0x2f, 0x00}) // end of track

	var file bytes.Buffer
	file.WriteString("MThd")
	binary.Write(&file, binary.BigEndian, uint32(6))
	binary.Write(&file, binary.BigEndian, [3]uint16{1, 1, ticksPerQuarter})
	file.WriteString("MTrk")
	binary.Write(&file, binary.BigEndian, uint32(track.Len()))
	file.Write(track.Bytes())
	return os.WriteFile(path, file.Bytes(), 0o644)
}

/*
 * Mogger Music - waveforms
 * Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.
 *
 * The bars on a card are the real shape of the song: ffmpeg decodes it to a tiny
 * mono stream and every bar is the loudness of its slice.
 */

package thumb

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"io"
	"math"
	"os/exec"
	"strings"
	"time"
)

const (
	waveBars    = 96
	waveRate    = 2000 // Hz: plenty for a loudness envelope, very cheap to decode
	waveMaxSecs = 1200
)

// Waveform reads the loudness envelope (0..1, waveBars values) of a local audio or
// video file. It returns nil for streams, very long files or anything it can't decode
// in time; the card then draws a made-up shape instead.
func Waveform(ctx context.Context, path string, seconds int32) []float64 {
	if path == "" || strings.Contains(path, "://") || seconds <= 0 || seconds > waveMaxSecs {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "quiet", "-threads", "1", "-i", path,
		"-vn", "-ac", "1", "-ar", "2000", "-f", "s16le", "pipe:1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}
	if err = cmd.Start(); err != nil {
		return nil
	}
	bars := envelope(bufio.NewReaderSize(out, 1<<16), int(seconds)*waveRate, waveBars)
	if err = cmd.Wait(); err != nil {
		return nil
	}
	return bars
}

// envelope reduces s16le mono samples to n loudness values scaled to 0..1.
func envelope(r io.Reader, expected, n int) []float64 {
	sum := make([]float64, n)
	count := make([]int, n)
	buf := make([]byte, 4096)
	i := 0
	for {
		k, err := io.ReadFull(r, buf)
		for o := 0; o+1 < k; o += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(buf[o:]))) / 32768
			b := min(i*n/max(expected, 1), n-1)
			sum[b] += v * v
			count[b]++
			i++
		}
		if err != nil {
			break
		}
	}
	if i < waveRate { // under a second of audio: nothing worth drawing
		return nil
	}
	peak := 0.0
	for b := range sum {
		if count[b] > 0 {
			sum[b] = math.Sqrt(sum[b] / float64(count[b]))
		}
		peak = math.Max(peak, sum[b])
	}
	if peak < 0.001 {
		return nil
	}
	for b := range sum { // stretch the quiet end a little so loud masters aren't a flat brick
		sum[b] = math.Pow(sum[b]/peak, 1.35)
	}
	return sum
}

// fakeWave makes a plausible envelope from the title, always the same for one song.
func fakeWave(seed string, n int) []float64 {
	h := sha1.Sum([]byte(seed))
	out := make([]float64, n)
	for i := range out {
		t := float64(i) / float64(n)
		body := 0.55 + 0.25*math.Sin(t*math.Pi*(3+float64(h[0]%4))+float64(h[1]))
		hit := float64(h[(i*7+int(h[2]))%len(h)]^byte(i*37)) / 255
		edge := math.Min(1, math.Min(t, 1-t)*12+0.25)
		out[i] = math.Max(0.08, (body*0.6+hit*0.45)*edge)
	}
	return out
}

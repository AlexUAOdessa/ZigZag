package engine

import (
	"encoding/binary"
	"math"
)

// sampleRate — частота дискретизации: столько чисел описывают секунду звука.
const sampleRate = 48000

// wave — форма волны: по фазе (0…1) возвращает отклонение (−1…1).
type wave func(phase float64) float64

// Форма волны определяет тембр: синус звучит мягко, меандр — как в старых
// игровых приставках, треугольник — что-то среднее.
func sine(p float64) float64     { return math.Sin(2 * math.Pi * p) }
func triangle(p float64) float64 { return 4*math.Abs(p-0.5) - 1 }
func square(p float64) float64 {
	if p < 0.5 {
		return 0.5
	}
	return -0.5
}

// tone добавляет в буфер ноту: начало at и длительность dur в секундах,
// частота плавно меняется от f0 до f1 герц. К концу нота затухает.
func tone(buf []float64, at, dur, f0, f1, vol float64, w wave) {
	start, n := int(at*sampleRate), int(dur*sampleRate)
	phase := 0.0
	for i := 0; i < n && start+i < len(buf); i++ {
		k := float64(i) / float64(n)
		// Очень короткое нарастание (5 мс) убирает щелчок в начале ноты.
		attack := min(float64(i)/(0.005*sampleRate), 1)
		buf[start+i] += w(phase) * vol * attack * (1 - k) * (1 - k)
		phase += (f0 + (f1-f0)*k) / sampleRate
		phase -= math.Floor(phase)
	}
}

// noise добавляет шум (для удара): псевдослучайные отсчёты с затуханием.
func noise(buf []float64, dur, vol float64) {
	n := min(int(dur*sampleRate), len(buf))
	seed, last := uint32(1), 0.0
	for i := range n {
		seed = seed*1664525 + 1013904223
		v := float64(seed>>16)/32768 - 1
		last += (v - last) * 0.15 // простой фильтр: глушим верхние частоты
		k := 1 - float64(i)/float64(n)
		buf[i] += last * vol * k * k
	}
}

// buffer создаёт тишину заданной длительности.
func buffer(sec float64) []float64 { return make([]float64, int(sec*sampleRate)) }

// pcm переводит отсчёты в формат звуковой карты: 16 бит, стерео.
func pcm(buf []float64) []byte {
	out := make([]byte, 0, len(buf)*4)
	for _, v := range buf {
		s := uint16(int16(min(max(v, -1), 1) * 32767))
		out = binary.LittleEndian.AppendUint16(out, s) // левый канал
		out = binary.LittleEndian.AppendUint16(out, s) // правый канал
	}
	return out
}

// note переводит номер ноты MIDI в частоту: 69 — это «ля» 440 Гц,
// каждый полутон меняет частоту в корень двенадцатой степени из двух раз.
func note(n int) float64 { return 440 * math.Pow(2, float64(n-69)/12) }

// song сочиняет фоновую мелодию: четыре аккорда, поверх — арпеджио
// (ноты аккорда по очереди), внизу — бас.
func song() []byte {
	const eighth = 0.21                                                        // длительность восьмой ноты, секунды
	chords := [][3]int{{57, 60, 64}, {53, 57, 60}, {60, 64, 67}, {55, 59, 62}} // Am F C G
	order := [8]int{0, 1, 2, 1, 0, 2, 1, 2}
	buf := buffer(eighth * 8 * float64(len(chords)) * 2)
	at := 0.0
	for pass := range 2 {
		for _, c := range chords {
			for i, o := range order {
				n := c[o] + 12
				if pass == 1 && i%4 == 3 {
					n += 12 // во втором проходе украшаем мелодию октавой выше
				}
				tone(buf, at+float64(i)*eighth, eighth*1.8, note(n), note(n), 0.16, triangle)
				if i%2 == 0 {
					tone(buf, at+float64(i)*eighth, eighth*1.6, note(c[0]-12), note(c[0]-12), 0.22, sine)
				}
			}
			at += 8 * eighth
		}
	}
	return pcm(buf)
}

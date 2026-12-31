package engine

import (
	"bytes"
	"log"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Sound — звуковой эффект.
type Sound int

// Звуковые эффекты.
const (
	SndMove Sound = iota // перемещение по меню
	SndSelect
	SndEat
	SndBonus
	SndPoison
	SndPortal
	SndExit
	SndCrash
	SndWin
	soundCount
)

// Audio проигрывает эффекты и музыку. Громкость задаётся числами 0…10.
type Audio struct {
	ctx    *audio.Context
	sounds [soundCount][]byte // готовые звуки в формате PCM
	music  *audio.Player
	volume float64
}

// NewAudio синтезирует все звуки. В программе может быть только один Audio.
func NewAudio(sound, music int) *Audio {
	a := &Audio{ctx: audio.NewContext(sampleRate)}

	// seq — короткая мелодия из одинаковых по длине нот.
	seq := func(step float64, w wave, notes ...int) []byte {
		buf := buffer(step*float64(len(notes)) + 0.15)
		for i, n := range notes {
			tone(buf, float64(i)*step, step+0.12, note(n), note(n), 0.35, w)
		}
		return pcm(buf)
	}
	slide := func(dur, from, to float64, w wave) []byte {
		buf := buffer(dur)
		tone(buf, 0, dur, from, to, 0.45, w)
		return pcm(buf)
	}
	a.sounds[SndMove] = slide(0.05, 500, 550, triangle)
	a.sounds[SndSelect] = seq(0.05, triangle, 72, 79)
	a.sounds[SndEat] = slide(0.12, 420, 880, square)
	a.sounds[SndBonus] = seq(0.06, square, 76, 79, 84, 88)
	a.sounds[SndPoison] = slide(0.35, 300, 90, square)
	a.sounds[SndPortal] = slide(0.25, 200, 1200, sine)
	a.sounds[SndExit] = seq(0.09, triangle, 72, 76, 79, 84)
	a.sounds[SndWin] = seq(0.12, square, 67, 72, 76, 79, 76, 79, 84)
	crash := buffer(0.6)
	noise(crash, 0.5, 1.8)
	tone(crash, 0, 0.6, 180, 40, 0.5, square)
	a.sounds[SndCrash] = pcm(crash)

	loop := song()
	player, err := a.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(loop), int64(len(loop))))
	if err != nil {
		log.Println("музыка недоступна:", err) // без музыки играть можно
	}
	a.music = player
	a.SetVolume(sound, music)
	return a
}

// SetVolume меняет громкость эффектов и музыки.
func (a *Audio) SetVolume(sound, music int) {
	a.volume = float64(sound) / 10
	if a.music == nil {
		return
	}
	a.music.SetVolume(float64(music) / 10)
	if music > 0 {
		a.music.Play()
	} else {
		a.music.Pause()
	}
}

// Play проигрывает эффект. Несколько эффектов могут звучать одновременно.
func (a *Audio) Play(s Sound) {
	if a.volume == 0 {
		return
	}
	p := a.ctx.NewPlayerFromBytes(a.sounds[s])
	p.SetVolume(a.volume)
	p.Play()
}

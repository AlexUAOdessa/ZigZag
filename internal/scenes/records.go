package scenes

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"

	"zigzag/internal/engine"
	"zigzag/internal/scores"
)

// records — таблица рекордов. Стрелки листают сложности.
type records struct {
	env  *Env
	mark int // строка только что поставленного рекорда; -1 — нет
	time float64
}

func newRecords(env *Env, mark int) engine.Scene { return &records{env: env, mark: mark} }

func (s *records) Update() {
	s.time += engine.DT
	if dx, _ := engine.MenuMove(); dx != 0 {
		changeDifficulty(s.env, dx)
		s.mark = -1
		s.env.Audio.Play(engine.SndMove)
	}
	if engine.Cancel() || engine.Confirm() {
		s.env.App.Go(NewMenu(s.env))
	}
}

func (s *records) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	drawHeader(dst, "Таблица рекордов", "← → — сложность   Esc — в меню")
	diff := s.env.Cfg.Difficulty()
	engine.Title(dst, "◄  "+diff.Name+"  ►", engine.ScreenW/2, 115, 26, colGold, engine.AlignCenter)

	const left, top, row = 240.0, 150.0, 44.0
	panel(dst, left-30, top, engine.ScreenW-2*(left-30), row*(scores.Max+1)+16)
	line := func(i int, col engineColor, cells ...string) {
		y := top + 8 + row*(float64(i)+0.5)
		engine.Text(dst, cells[0], left+30, y, 22, col, engine.AlignRight)
		engine.Text(dst, cells[1], left+60, y, 22, col, engine.AlignLeft)
		engine.Text(dst, cells[2], left+480, y, 22, col, engine.AlignRight)
		engine.Text(dst, cells[3], left+610, y, 22, col, engine.AlignRight)
		engine.Text(dst, cells[4], left+790, y, 22, col, engine.AlignRight)
	}
	line(0, colDim, "№", "Имя", "Очки", "Уровень", "Дата")
	entries := s.env.Scores.List(diff.ID)
	for i := range scores.Max {
		if i >= len(entries) {
			line(i+1, engine.WithAlpha(colDim, 0.4), strconv.Itoa(i+1), "—", "—", "—", "—")
			continue
		}
		e, col := entries[i], colText
		if i == s.mark {
			engine.Rect(dst, left-26, top+8+row*float64(i+1), engine.ScreenW-2*(left-26), row, engine.WithAlpha(colAccent, 0.2))
			col = colAccent
		}
		line(i+1, col, strconv.Itoa(i+1), e.Name, strconv.Itoa(e.Score), strconv.Itoa(e.Level), e.Date.Local().Format("02.01.2006"))
	}
}

// result — экран конца игры: итог и ввод имени, если поставлен рекорд.
type result struct {
	env          *Env
	score, level int
	victory      bool // пройдены все уровни
	record       bool // счёт попадает в таблицу
	name         []rune
	time         float64
	particles    engine.Particles
}

const maxName = 14 // наибольшая длина имени

func newResult(env *Env, score, level int, victory bool) engine.Scene {
	return &result{
		env: env, score: score, level: level, victory: victory,
		record: env.Scores.Qualifies(env.Cfg.DiffID, score),
		name:   []rune(env.Cfg.PlayerName),
	}
}

func (s *result) Update() {
	s.time += engine.DT
	s.particles.Update()
	if s.victory && s.env.Rng.IntN(25) == 0 { // салют в честь победы
		col := []engineColor{colAccent, colGold, colDanger, colIce}[s.env.Rng.IntN(4)]
		s.particles.Burst(s.env.Rng.Float64()*engine.ScreenW, s.env.Rng.Float64()*400, 40, col)
	}
	if !s.record {
		if engine.Confirm() || engine.Cancel() {
			s.env.App.Go(NewMenu(s.env))
		}
		return
	}

	for _, r := range ebiten.AppendInputChars(nil) {
		if unicode.IsPrint(r) && len(s.name) < maxName {
			s.name = append(s.name, r)
		}
	}
	if engine.Repeat(ebiten.KeyBackspace) && len(s.name) > 0 {
		s.name = s.name[:len(s.name)-1]
	}
	if engine.Confirm() || engine.Cancel() {
		s.save()
	}
}

// save заносит рекорд в таблицу и показывает её.
func (s *result) save() {
	name := strings.TrimSpace(string(s.name))
	if name == "" {
		name = "Игрок"
	}
	s.env.Cfg.PlayerName = name
	s.env.SaveConfig()
	pos, err := s.env.Scores.Add(s.env.Cfg.DiffID, scores.Entry{
		Name: name, Score: s.score, Level: s.level, Date: time.Now(),
	})
	if err != nil {
		log.Println("рекорд не сохранён:", err)
	}
	s.env.App.Go(newRecords(s.env, pos))
}

func (s *result) Draw(dst *ebiten.Image) {
	drawBackdrop(dst, s.time)
	const cx = engine.ScreenW / 2
	title, col := "Игра окончена", colDanger
	if s.victory {
		title, col = "Победа! Все уровни пройдены", colGold
	}
	engine.Title(dst, title, cx, 170, 56, col, engine.AlignCenter)
	engine.Text(dst, fmt.Sprintf("Уровень: %d     Сложность: %s", s.level, s.env.Cfg.Difficulty().Name), cx, 250, 24, colDim, engine.AlignCenter)
	engine.Title(dst, fmt.Sprintf("Счёт: %d", s.score), cx, 310, 44, colText, engine.AlignCenter)
	if s.record {
		engine.Text(dst, "Новый результат в таблице! Введите имя:", cx, 400, 24, colAccent, engine.AlignCenter)
		panel(dst, cx-200, 432, 400, 60)
		text := string(s.name)
		if int(s.time*2)%2 == 0 { // мигающий курсор
			text += "|"
		} else {
			text += " "
		}
		engine.Title(dst, text, cx, 462, 30, colText, engine.AlignCenter)
	}
	engine.Text(dst, "Enter — продолжить", cx, engine.ScreenH-26, 18, colDim, engine.AlignCenter)
	s.particles.Draw(dst)
}

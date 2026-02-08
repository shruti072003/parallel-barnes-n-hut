package helpers

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
)

func LoadBodiesCSV(path string) ([]Body, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(bufio.NewReader(f))
	var bodies []Body

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		if len(rec) < 5 {
			continue
		}

		x, _ := strconv.ParseFloat(rec[0], 64)
		y, _ := strconv.ParseFloat(rec[1], 64)
		vx, _ := strconv.ParseFloat(rec[2], 64)
		vy, _ := strconv.ParseFloat(rec[3], 64)
		m, _ := strconv.ParseFloat(rec[4], 64)

		bodies = append(bodies, Body{
			Pos:  Vec2{X: x, Y: y},
			Vel:  Vec2{X: vx, Y: vy},
			Mass: m,
		})
	}
	return bodies, nil
}

func SaveBodiesCSV(path string, bodies []Body) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(bufio.NewWriter(f))
	for _, b := range bodies {
		rec := []string{
			fmt.Sprintf("%g", b.Pos.X),
			fmt.Sprintf("%g", b.Pos.Y),
			fmt.Sprintf("%g", b.Vel.X),
			fmt.Sprintf("%g", b.Vel.Y),
			fmt.Sprintf("%g", b.Mass),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"time"
)

const file = "fastermp-registry.json"

func collect(raw []byte, s signedFaster) ([]byte, error) {
	d, history, e := decodeFaster(raw)
	if e != nil {
		return nil, e
	}
	m, e := s.verify()
	if e != nil {
		return nil, e
	}
	last := history[len(history)-1]
	if m == last {
		return nil, nil
	}
	if m.Build <= last.Build {
		return nil, errors.New("refusing rollback or changed build")
	}
	if len(d.Releases) >= 4096 {
		return nil, errors.New("archive history before adding builds")
	}
	d.Releases = append(d.Releases, s)
	b, e := json.MarshalIndent(d, "", "  ")
	if e != nil {
		return nil, e
	}
	if len(b)+1 > fasterLimit {
		return nil, errors.New("registry exceeds size limit")
	}
	return append(b, '\n'), nil
}
func main() {
	raw, e := os.ReadFile(file)
	if e != nil {
		log.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s, e := getFaster(ctx)
	if e != nil {
		log.Fatal(e)
	}
	b, e := collect(raw, s)
	if e != nil {
		log.Fatal(e)
	}
	m, _ := s.verify()
	fmt.Println("Verified FasterMP build", m.Build)
	if b == nil {
		return
	}
	if e = os.WriteFile(file+".tmp", b, 0644); e != nil {
		log.Fatal(e)
	}
	if e = os.Rename(file+".tmp", file); e != nil {
		log.Fatal(e)
	}
}

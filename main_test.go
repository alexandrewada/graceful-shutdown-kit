package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,_:=Process(""); if !strings.Contains(out,"Shutdown"){t.Fatal(out)} }

package main

import (
	"fmt"
	"io"
	"os"

	// "math"

	// "math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type CmdLineOptions struct {
	debug bool
}

const MAX_BAR_VALUE = 999
const CAVA_FETCH_INTERVAL_MILLISECONDS = 50
const INTERPOLATION_AMOUNT = 0.08

func readCavaValues(reader io.ReadCloser) []int {
	var values []int
	outstring := " "

	p := make([]byte, 1024)
	bytesRead, err := reader.Read(p)
	if err != nil {
		fmt.Println(err)
	} else {
		isDataSection := false

		// start from end of buffer -2, since cava puts frame delimiter at the end and we check for that
		for i := bytesRead - 2; i >= 0; i-- {
			b := p[i]

			// 124 = | is our frame delimiter
			if b == 124 {
				if isDataSection {
					break
				} else {
					isDataSection = true
					continue
				}
			}

			if isDataSection {
				// bar delimiter 59 == ;
				if b == 59 {
					outstring += " "
				} else {
					outstring += string(b)
				}
			}
		}
	}

	strs := strings.Split(outstring, " ")
	for o := range len(strs) {
		currentValue, err := strconv.Atoi(strs[o])
		if err == nil {
			values = append(values, currentValue)
		}
	}

	return values
}

// https://github.com/TheAlgorithms/Go/blob/master/math/lerp.go
// Lerp or Linear interpolation
// This function will return new value in 't' percentage  between 'v0' and 'v1'
func Lerp(v0, v1, t float64) float64 {
	// see: https://en.wikipedia.org/wiki/Linear_interpolation
	return (1-t)*v0 + t*v1
}

// https://easings.net/#easeInOutCubic
func easeInOutCubic(x float64) float64 {
	if x < 0.5 {
		return 4 * x * x * x
	} else {
		return 1 - ((-2*x+2)*(-2*x+2)*(-2*x+2))/2
	}
}

func loop(reader io.ReadCloser, bars []string, opts CmdLineOptions) {

	lastCavaFetch := time.Now()

	var values []float64
	newValues := readCavaValues(reader)

	for {
		if time.Since(lastCavaFetch).Milliseconds() > CAVA_FETCH_INTERVAL_MILLISECONDS {

			newValues = readCavaValues(reader)
			for len(values) < len(newValues) {
				values = append(values, 0)
			}

			lastCavaFetch = time.Now()
		}

		if opts.debug {
			fmt.Print("\033[2J\033[H")
		}
		if len(newValues) > 0 {
			for i := range len(values) {
				valueNorm := (float64(values[i]) / float64(MAX_BAR_VALUE))
				//faster lerping when going up
				if values[i] < float64(newValues[i]) {
					values[i] = Lerp(values[i], float64(newValues[i]), 0.3)
				} else {
					values[i] = Lerp(values[i], float64(newValues[i]), INTERPOLATION_AMOUNT)
				}
				// indexNorm := float64(i) / float64(len(values))
				// heightMod := math.Cos((float64(indexNorm)*3.14*2.0)+3.14)*0.5 + 0.5
				// indexNorm = indexNorm*2.0 - 1.0
				// valueNorm *= 1.0 - math.Abs(indexNorm)
				valueNorm = valueNorm * valueNorm
				// valueNorm *= heightMod
				// valueNorm = easeInOutCubic(float64(valueNorm))
				barArrIndex := int(valueNorm * (float64(len(bars)) - 0.001))
				fmt.Print(bars[barArrIndex])
			}
		}
		fmt.Println()

		duration, err := time.ParseDuration("16.67ms")
		// duration, err := time.ParseDuration("1ms")
		if err != nil {
			fmt.Println(err)
			return
		}
		time.Sleep(duration)
	}
}

// cava -p "/home/mlpx/.config/cava/waybar_raw.conf"
func main() {

	args := os.Args[1:]
	var opts CmdLineOptions

	for _, arg := range args {
		switch arg {
		case "debug":
			opts.debug = true
		}
	}

	bars := []string{
		"   ",
		" ▁ ",
		" ▂ ",
		" ▃ ",
		" ▄ ",
		" ▅ ",
		" ▆ ",
		" ▇ ",
		" █ ",
	}

	confdir, err := os.UserConfigDir()
	if err != nil {
		println(err)
		return
	}
	cmd := exec.Command("cava", "-p", confdir+"/hypr/waybar/cava_waybar.conf")
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println(err)
		return
	}
	err = cmd.Start()
	if err != nil {
		fmt.Println(err)
		return
	}

	loop(pipe, bars, opts)
}

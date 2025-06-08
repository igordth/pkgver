package main

import (
	"flag"
	"fmt"
	"math/rand"
	"time"

	"github.com/jedib0t/go-pretty/v6/progress"
	"github.com/jedib0t/go-pretty/v6/text"
)

var (
	flagRandomDefer  = flag.Bool("rnd-defer", false, "Introduce random deferred starts")
	flagRandomRemove = flag.Bool("rnd-remove", false, "Introduce random remove of trackers on completion")

	messageColors = []text.Color{
		text.FgRed,
		text.FgGreen,
		text.FgYellow,
		text.FgBlue,
		text.FgMagenta,
		text.FgCyan,
		text.FgWhite,
	}
	rng       = rand.New(rand.NewSource(time.Now().UnixNano()))
	timeStart = time.Now()
)

func main() {
	pw := progress.NewWriter()

	pw.SetAutoStop(true)

	pw.SetNumTrackersExpected(13)

	pw.Style().Colors = progress.StyleColorsExample

	// call Render() in async mode; yes we don't have any trackers at the moment
	go pw.Render()

	// add a bunch of trackers with random parameters to demo most of the
	// features available; do this in async too like a client might do (for ex.
	// when downloading a bunch of files in parallel)
	for idx := int64(1); idx <= int64(13); idx++ {
		go trackSomething(pw, idx, idx == 13)
		time.Sleep(time.Millisecond * 100)
	}

	// wait for one or more trackers to become active (just blind-wait for a
	// second) and then keep watching until Rendering is in progress
	time.Sleep(time.Second)
	for pw.IsRenderInProgress() {
		time.Sleep(time.Millisecond * 100)
	}
}

func trackSomething(pw progress.Writer, idx int64, updateMessage bool) {
	total := idx * idx * idx * 250
	incrementPerCycle := idx * int64(13) * 250
	message := fmt.Sprintf("Calculating Total   #%3d", idx)

	tracker := progress.Tracker{
		DeferStart:         *flagRandomDefer && rng.Float64() < 0.5,
		Message:            message,
		RemoveOnCompletion: false,
		Total:              total,
		Units:              progress.UnitsDefault,
	}
	if idx == int64(13) {
		tracker.Total = 0
	}

	pw.AppendTracker(&tracker)

	if tracker.DeferStart {
		time.Sleep(3 * time.Second)
		tracker.Start()
	}

	ticker := time.Tick(time.Millisecond * 500)
	updateTicker := time.Tick(time.Millisecond * 250)
	for !tracker.IsDone() {
		select {
		case <-ticker:
			tracker.Increment(incrementPerCycle)
			if idx == int64(13) && tracker.Value() >= tracker.Total {
				tracker.MarkAsDone()
			} else if rand.Float64() < 0.1 {
				tracker.MarkAsErrored()
			}
			pw.SetPinnedMessages(
				fmt.Sprintf(">> Current Time: %-32s", time.Now().Format(time.RFC3339)),
				fmt.Sprintf(">>   Total Time: %-32s", time.Since(timeStart).Round(time.Millisecond)),
			)
		case <-updateTicker:
			if updateMessage {
				tracker.UpdateMessage(text.FgWhite.Sprint(message))
			}
		}
	}
}

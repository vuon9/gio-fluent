// SPDX-License-Identifier: Unlicense OR MIT

//go:build darwin && !ios

package app

import (
	"testing"
	"time"
)

// failing is create that makes nothing the first n times, as with the screen
// locked.
func failing[T any](create func() T, n int) func() T {
	return func() (none T) {
		if n > 0 {
			n--
			return none
		}
		return create()
	}
}

// A window that opens while no display is on animates once there is one.
func TestDisplayLinkLater(t *testing.T) {
	was := createDisplayLink
	defer func() { createDisplayLink = was }()
	if was() == 0 {
		t.Skip("no display is on")
	}
	for _, fails := range []int{0, 2} {
		createDisplayLink = failing(was, fails)
		frames := make(chan bool, 1)
		d := newDisplayLink(func() {
			select {
			case frames <- true:
			default:
			}
		})
		d.Start()
		select {
		case <-frames:
		case <-time.After(time.Duration(fails)*linkRetry + 2*time.Second):
			t.Errorf("no frame after a link that failed %d times", fails)
		}
		d.Stop()
		d.Close()
	}
}

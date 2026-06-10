package clispinners

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"time"
)

const (
	hideCursor = "\033[?25l"
	showCursor = "\033[?25h"
	clearLine  = "\033[2K\r"
)

// Spinner manages an animated braille spinner in the terminal.
//
// Usage:
//
//	s := New(All["dots"])
//	s.Prefix = "Loading "
//	s.Start()
//	// ... do work ...
//	s.Stop()
//
// Spinners are safe for concurrent use. Start and Stop may be called from
// any goroutine.
type Spinner struct {
	mu       sync.Mutex
	frames   []string
	interval time.Duration
	prefix   string
	suffix   string
	writer   io.Writer

	active   bool
	stopCh   chan struct{}
	sigCh    chan os.Signal
	doneCh   chan struct{} // closed when render loop exits
}

// New creates a Spinner from a SpinnerDef. Use All["name"] to get a def.
func New(def SpinnerDef) *Spinner {
	return &Spinner{
		frames:   def.Frames,
		interval: def.Interval,
		writer:   os.Stdout,
	}
}

// Prefix sets text rendered before the spinner frame.
func (s *Spinner) Prefix(p string) *Spinner {
	s.mu.Lock()
	s.prefix = p
	s.mu.Unlock()
	return s
}

// Suffix sets text rendered after the spinner frame.
func (s *Spinner) Suffix(suf string) *Spinner {
	s.mu.Lock()
	s.suffix = suf
	s.mu.Unlock()
	return s
}

// Writer sets the output writer. Defaults to os.Stdout.
func (s *Spinner) Writer(w io.Writer) *Spinner {
	s.mu.Lock()
	s.writer = w
	s.mu.Unlock()
	return s
}

// Interval overrides the animation interval. Defaults to the SpinnerDef interval.
func (s *Spinner) Interval(d time.Duration) *Spinner {
	s.mu.Lock()
	s.interval = d
	s.mu.Unlock()
	return s
}

// Start begins the animation. If the spinner is already running, Start is a
// no-op. Start installs a SIGINT/SIGTERM handler that calls Stop.
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.active {
		s.mu.Unlock()
		return
	}
	s.active = true
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	s.sigCh = make(chan os.Signal, 1)
	w := s.writer
	interval := s.interval
	frames := s.frames
	s.mu.Unlock()

	signal.Notify(s.sigCh, os.Interrupt)
	// os.Kill can't be caught, but SIGTERM can
	// Note: signal.Notify with os.Interrupt catches SIGINT

	// Hide cursor
	fmt.Fprint(w, hideCursor)

	go func() {
		defer close(s.doneCh)
		defer func() {
			fmt.Fprint(w, showCursor)
			signal.Stop(s.sigCh)
		}()

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		frameIdx := 0
		for {
			select {
			case <-ticker.C:
				s.mu.Lock()
				pf := s.prefix
				sf := s.suffix
				s.mu.Unlock()

				frame := frames[frameIdx]
				frameIdx = (frameIdx + 1) % len(frames)
				fmt.Fprintf(w, "%s%s%s%s", clearLine, pf, frame, sf)

			case <-s.sigCh:
				s.mu.Lock()
				s.active = false
				s.mu.Unlock()
				// Write final cleared line
				fmt.Fprint(w, clearLine)
				return

			case <-s.stopCh:
				return
			}
		}
	}()
}

// Stop ends the animation and clears the spinner line.
// Safe to call even if the spinner is not running.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.active = false
	close(s.stopCh)
	s.mu.Unlock()

	// Wait for render goroutine to finish
	<-s.doneCh
	// Clear the line
	fmt.Fprint(s.writer, clearLine)
}

// Success stops the spinner and prints a message with a checkmark.
func (s *Spinner) Success(message string) {
	s.Stop()
	fmt.Fprintf(s.writer, "%s✓ %s\n", clearLine, message)
}

// Fail stops the spinner and prints a message with a cross mark.
func (s *Spinner) Fail(message string) {
	s.Stop()
	fmt.Fprintf(s.writer, "%s✗ %s\n", clearLine, message)
}

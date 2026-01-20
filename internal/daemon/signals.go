package daemon

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// SignalHandler manages graceful shutdown on OS signals.
type SignalHandler struct {
	signals chan os.Signal
	done    chan struct{}
}

// NewSignalHandler creates a new signal handler.
func NewSignalHandler() *SignalHandler {
	return &SignalHandler{
		signals: make(chan os.Signal, 1),
		done:    make(chan struct{}),
	}
}

// WaitForShutdown blocks until a shutdown signal is received.
// Returns the signal that triggered the shutdown.
func (h *SignalHandler) WaitForShutdown() os.Signal {
	signal.Notify(h.signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(h.signals)

	select {
	case sig := <-h.signals:
		return sig
	case <-h.done:
		return nil
	}
}

// WaitForShutdownContext returns a context that is canceled on shutdown signal.
func (h *SignalHandler) WaitForShutdownContext(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)

	go func() {
		select {
		case <-parent.Done():
		case <-h.signals:
			cancel()
		case <-h.done:
		}
	}()

	signal.Notify(h.signals, syscall.SIGINT, syscall.SIGTERM)

	return ctx, func() {
		signal.Stop(h.signals)
		cancel()
	}
}

// Stop stops the signal handler.
func (h *SignalHandler) Stop() {
	close(h.done)
}

// SendSignal sends a signal to a process by PID.
func SendSignal(pid int, sig syscall.Signal) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Signal(sig)
}

// SendTerm sends SIGTERM to a process.
func SendTerm(pid int) error {
	return SendSignal(pid, syscall.SIGTERM)
}

// SendKill sends SIGKILL to a process.
func SendKill(pid int) error {
	return SendSignal(pid, syscall.SIGKILL)
}

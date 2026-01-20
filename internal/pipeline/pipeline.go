package pipeline

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ceedon/mumble/internal/audio"
	"github.com/ceedon/mumble/internal/config"
	"github.com/ceedon/mumble/internal/whisper"
)

var (
	ErrNotStarted     = errors.New("pipeline not started")
	ErrAlreadyStarted = errors.New("pipeline already started")
)

// ResultHandler is called when transcription results are available.
type ResultHandler func(*whisper.Result)

// AudioBuffer is implemented by both ChunkBuffer and StreamingBuffer.
type AudioBuffer interface {
	Write(samples []float32) []float32
	Flush() []float32
	Clear()
}

// Pipeline orchestrates the audio capture → transcription → output flow.
type Pipeline struct {
	config  *config.Config
	metrics *Metrics

	capturer            audio.Capturer
	audioBuffer         AudioBuffer
	transcriber         whisper.Transcriber
	streamingTranscriber *audio.StreamingTranscriber
	handler             ResultHandler

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// New creates a new transcription pipeline.
func New(cfg *config.Config) *Pipeline {
	return &Pipeline{
		config:  cfg,
		metrics: NewMetrics(),
	}
}

// SetResultHandler sets the callback for transcription results.
func (p *Pipeline) SetResultHandler(h ResultHandler) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handler = h
}

// Initialize sets up all pipeline components.
func (p *Pipeline) Initialize() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Create audio capturer
	backend := audio.Backend(p.config.Audio.Source)
	capturer, err := audio.NewCapturer(backend)
	if err != nil {
		return fmt.Errorf("failed to create audio capturer: %w", err)
	}
	p.capturer = capturer

	// Initialize audio format
	format := audio.Format{
		SampleRate: p.config.Audio.SampleRate,
		Channels:   p.config.Audio.Channels,
		BitDepth:   16,
	}
	if err := p.capturer.Open(p.config.Audio.Device, format); err != nil {
		return fmt.Errorf("failed to open audio device: %w", err)
	}

	// Create audio buffer (streaming or chunking mode)
	if p.config.Transcription.Streaming {
		p.audioBuffer = audio.NewStreamingBuffer(
			p.config.Transcription.WindowMs,
			p.config.Transcription.StepMs,
			p.config.Audio.SampleRate,
		)
		p.streamingTranscriber = audio.NewStreamingTranscriber()
	} else {
		p.audioBuffer = audio.NewChunkBuffer(
			p.config.Transcription.ChunkSize,
			p.config.Transcription.Overlap,
			p.config.Audio.SampleRate,
		)
	}

	// Create transcriber
	p.transcriber = whisper.NewTranscriberFromConfig(&p.config.Whisper)

	// Load model
	if err := p.transcriber.Load(p.config.Whisper.ModelPath); err != nil {
		p.capturer.Close()
		return fmt.Errorf("failed to load whisper model: %w", err)
	}

	return nil
}

// Start begins the transcription pipeline.
func (p *Pipeline) Start(ctx context.Context) error {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return ErrAlreadyStarted
	}
	p.running = true

	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.mu.Unlock()

	// Channels for data flow
	audioSamples := make(chan []float32, 16)
	audioChunks := make(chan []float32, 4)

	// Start audio capture stage
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer close(audioSamples)

		if err := p.capturer.Start(ctx, audioSamples); err != nil {
			if !errors.Is(err, context.Canceled) && !errors.Is(err, audio.ErrCaptureStopped) {
				log.Printf("Audio capture error: %v", err)
				p.metrics.RecordError()
			}
		}
	}()

	// Start buffering stage (handles both streaming and chunking modes)
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		defer close(audioChunks)

		for samples := range audioSamples {
			if chunk := p.audioBuffer.Write(samples); chunk != nil {
				select {
				case audioChunks <- chunk:
				case <-ctx.Done():
					return
				}
			}
		}

		// Flush remaining audio
		if chunk := p.audioBuffer.Flush(); chunk != nil {
			select {
			case audioChunks <- chunk:
			default:
			}
		}
	}()

	// Start transcription stage
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()

		for chunk := range audioChunks {
			start := time.Now()

			result, err := p.transcriber.Transcribe(ctx, chunk)
			if err != nil {
				if !errors.Is(err, context.Canceled) {
					log.Printf("Transcription error: %v", err)
					p.metrics.RecordError()
				}
				continue
			}

			latency := time.Since(start)
			p.metrics.RecordChunk(int64(len(chunk)*4), latency)

			// Skip empty or placeholder results
			if result.Text == "" || result.IsPlaceholder() {
				continue
			}

			// In streaming mode, extract only new text
			if p.streamingTranscriber != nil {
				newText := p.streamingTranscriber.ExtractNewText(result.Text)
				if newText == "" {
					continue
				}
				result.Text = newText
			}

			// Call result handler
			p.mu.Lock()
			handler := p.handler
			p.mu.Unlock()

			if handler != nil {
				handler(result)
			}
		}
	}()

	return nil
}

// Stop gracefully stops the pipeline.
func (p *Pipeline) Stop() error {
	p.mu.Lock()
	if !p.running {
		p.mu.Unlock()
		return ErrNotStarted
	}

	if p.cancel != nil {
		p.cancel()
	}
	p.mu.Unlock()

	// Wait for all stages to complete
	p.wg.Wait()

	p.mu.Lock()
	p.running = false
	p.mu.Unlock()

	return nil
}

// Close releases all resources.
func (p *Pipeline) Close() error {
	p.Stop()

	p.mu.Lock()
	defer p.mu.Unlock()

	var errs []error

	if p.capturer != nil {
		if err := p.capturer.Close(); err != nil {
			errs = append(errs, fmt.Errorf("capturer close: %w", err))
		}
	}

	if p.transcriber != nil {
		if err := p.transcriber.Close(); err != nil {
			errs = append(errs, fmt.Errorf("transcriber close: %w", err))
		}
	}

	return errors.Join(errs...)
}

// Metrics returns the pipeline metrics.
func (p *Pipeline) Metrics() *Metrics {
	return p.metrics
}

// IsRunning returns true if the pipeline is running.
func (p *Pipeline) IsRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

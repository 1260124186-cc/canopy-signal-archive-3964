package export

import (
	"encoding/json"
	"errors"
	"sync"

	"example.com/canopy-signal-archive/internal/domain"
)

type Builder struct {
	mu       sync.Mutex
	closed   bool
	uses     uint64
	lastKind string
}

var ErrBuilderClosed = errors.New("summary builder resource is closed")

func NewBuilder() *Builder { return &Builder{} }

func (b *Builder) begin(kind string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrBuilderClosed
	}
	b.uses++
	b.lastKind = kind
	return nil
}

func (b *Builder) Build(survey domain.Survey, samples []domain.Sample) domain.Summary {
	if err := b.begin("summary"); err != nil {
		return domain.Summary{}
	}
	return domain.NewSummary(survey, samples)
}

func (b *Builder) Err() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return ErrBuilderClosed
	}
	return nil
}

func (b *Builder) Release() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
}

func (b *Builder) Reopen() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = false
}

func (b *Builder) Closed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

func (b *Builder) Uses() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.uses
}

func (b *Builder) LastKind() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastKind
}
func (b *Builder) JSON(summary domain.Summary) (string, error) {
	if err := b.begin("json"); err != nil {
		return "", err
	}
	data, err := json.Marshal(summary)
	return string(data), err
}
func (b *Builder) Pretty(summary domain.Summary) (string, error) {
	data, err := json.MarshalIndent(summary, "", "  ")
	return string(data), err
}
func (b *Builder) CSV(summary domain.Summary) string {
	return summary.Survey.ID + "," + string(summary.Survey.Status) + "," + itoa(summary.SampleCount) + "," + itoa(summary.HighRiskCount)
}
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	buf := make([]byte, 0, 16)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	if negative {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}

package ids

import (
	"fmt"
	"sync/atomic"
)

type Generator struct{ sequence uint64 }

func NewGenerator() *Generator { return &Generator{} }
func (g *Generator) SurveyID() string {
	n := atomic.AddUint64(&g.sequence, 1)
	return fmt.Sprintf("survey-%04d", n%10000)
}
func (g *Generator) SampleID() string {
	n := atomic.AddUint64(&g.sequence, 1)
	return fmt.Sprintf("sample-%04d", n%10000)
}
func (g *Generator) ReviewID() string {
	n := atomic.AddUint64(&g.sequence, 1)
	return fmt.Sprintf("review-%04d", n%10000)
}
func (g *Generator) Prefix(kind string, n uint64) string {
	return fmt.Sprintf("%s-%04d", kind, n%10000)
}

package register

import (
	"fmt"
	"io"
)

type batchProgress struct {
	file             batchFile
	output           io.Writer
	processed, total int
}

func (p *batchProgress) advance() {
	p.processed++
	if p.processed%100 == 0 || p.processed == p.total {
		p.report("validated", nil)
	}
}

func (p *batchProgress) report(phase string, err error) {
	fmt.Fprintf(p.output, "%s %s %d/%d", p.file.id(), phase, p.processed, p.total)

	if err != nil {
		fmt.Fprintf(p.output, " (%v)", err)
	}

	fmt.Fprintln(p.output)
}

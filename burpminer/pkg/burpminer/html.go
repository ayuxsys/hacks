package burpminer

import "github.com/ayuxsys/hacks/burpminer/internal/html"

func (b *BurpMiner) WriteHTML(folder string) {
	html.New(b.Items).Write(folder)
}

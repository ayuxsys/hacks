package burpminer

import "github.com/ayuxsys/hacks/burpminer/internal/javascript"

func (b *BurpMiner) WriteJavaScriptFiles(folder string, webrack bool) error {
	return javascript.New(b.Items).Write(folder, webrack)
}

func (b *BurpMiner) PrintJavaScriptURLs() {
	javascript.New(b.Items).PrintRawURLs()
}

func (b *BurpMiner) WriteJavaScriptMapFiles(folder string) error {
	return javascript.New(b.Items).WriteMap(folder)
}

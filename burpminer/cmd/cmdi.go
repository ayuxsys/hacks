package cmd

type cmdi struct {
	xmlFilePath string
	root        rootCmdi
	js          jsCmdi
	html        htmlCmdi
	json        jsonCmdi
	write       writeCmdi
}

type rootCmdi struct {
	printURLs   bool
	jsonlOutput bool
}

type writeCmdi struct {
	request  bool
	response bool
	folder   string
}

type jsCmdi struct {
	writePath string
	webcrack  bool
	findURLs  bool
	sourceMap bool
}

type htmlCmdi struct {
	writePath string
}

type jsonCmdi struct {
	keys bool
	urls bool
}

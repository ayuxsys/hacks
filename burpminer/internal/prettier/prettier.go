package prettier

import (
	"bytes"
	"fmt"
	"os/exec"
)

func PfJS(data []byte, deobfuscate bool) ([]byte, error) {
	if deobfuscate {
		cracked, err := webcrack(data)
		if err != nil {
			return nil, err
		}
		return prettify(cracked, "babel")
	}
	return prettify(data, "babel")
}

func PfHTML(data []byte) ([]byte, error) {
	return prettify(data, "html")
}

func webcrack(jsData []byte) ([]byte, error) {
	return shellExecute("webcrack", jsData)
}

func prettify(data []byte, parser string) ([]byte, error) {
	return shellExecute("prettier", data, "--parser", parser)
}

func shellExecute(exe string, stdin []byte, args ...string) ([]byte, error) {
	path, err := exec.LookPath(exe)
	if err != nil {
		return nil, fmt.Errorf("not found %q: %v", path, err)
	}
	cmd := exec.Command(path, args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdin = bytes.NewReader(stdin)

	stdout, err := cmd.Output()

	if err != nil {
		return nil, fmt.Errorf("'cmd.Output()' cmd=%q stderr=%q, err=%w",
			cmd.String(), stderr.String(), err)
	}

	return stdout, nil
}

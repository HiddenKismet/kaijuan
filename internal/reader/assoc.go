package reader

func RegisterExplorer() error {
	exe, err := executablePath()
	if err != nil {
		return err
	}
	return registerExplorer(exe, markdownExts)
}

func executablePath() (string, error) {
	exe, err := osExecutable()
	if err != nil {
		return "", err
	}
	return cleanPath(exe), nil
}

var markdownExts = []string{"md", "markdown", "mdown"}

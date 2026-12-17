// Package contexts manages named connections, independently of server access.
package contexts

type Profile struct {
	Name        string `json:"name"`
	Host        string `json:"host"`
	Description string `json:"description,omitempty"`
}

func Default() Profile { return Profile{"default", "unix:///run/yafd/yafd.sock", "Local daemon"} }

type Settings struct {
	Version int    `json:"version"`
	Current string `json:"currentContext"`
	Output  string `json:"output"`
	Color   string `json:"color"`
}

func Defaults() Settings { return Settings{1, "default", "table", "auto"} }
